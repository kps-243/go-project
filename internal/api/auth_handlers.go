package api

import (
	"crypto/subtle"
	"database/sql"
	"log"
	"net/http"
	"regexp"
	"time"

	"go-project/internal/auth"
)

var emailRegexp = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

const (
	confirmationCodeTTL = 24 * time.Hour
	resetTokenTTL       = 1 * time.Hour
	sessionTTL          = 7 * 24 * time.Hour
)

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// handleRegister crée un compte non confirmé et "envoie" (log serveur) un
// code de confirmation unique.
func (a *API) handleRegister(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}
	if !emailRegexp.MatchString(req.Email) {
		writeError(w, http.StatusBadRequest, "email invalide")
		return
	}
	if len(req.Password) < 8 {
		writeError(w, http.StatusBadRequest, "le mot de passe doit faire au moins 8 caractères")
		return
	}

	if _, err := a.Users.GetByEmail(r.Context(), req.Email); err == nil {
		writeError(w, http.StatusConflict, "un compte existe déjà avec cet email")
		return
	} else if err != sql.ErrNoRows {
		writeError(w, http.StatusInternalServerError, "erreur serveur")
		return
	}

	passwordHash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erreur serveur")
		return
	}

	code, err := auth.GenerateConfirmationCode()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erreur serveur")
		return
	}

	user, err := a.Users.Create(r.Context(), req.Email, passwordHash, code, time.Now().Add(confirmationCodeTTL))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erreur serveur")
		return
	}

	log.Printf("[email simulé] code de confirmation pour %s : %s", user.Email, code)

	writeJSON(w, http.StatusCreated, map[string]string{
		"message": "compte créé, vérifiez vos emails pour le code de confirmation",
	})
}

type confirmRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

// handleConfirm valide le code de confirmation d'un compte.
func (a *API) handleConfirm(w http.ResponseWriter, r *http.Request) {
	var req confirmRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}

	user, err := a.Users.GetByEmail(r.Context(), req.Email)
	if err != nil {
		writeError(w, http.StatusBadRequest, "code invalide ou expiré")
		return
	}
	if user.IsConfirmed {
		writeJSON(w, http.StatusOK, map[string]string{"message": "compte déjà confirmé"})
		return
	}

	validCode := user.ConfirmationCode != "" &&
		subtle.ConstantTimeCompare([]byte(user.ConfirmationCode), []byte(req.Code)) == 1
	notExpired := user.ConfirmationExpiresAt != nil && time.Now().Before(*user.ConfirmationExpiresAt)

	if !validCode || !notExpired {
		writeError(w, http.StatusBadRequest, "code invalide ou expiré")
		return
	}

	if err := a.Users.Confirm(r.Context(), user.ID); err != nil {
		writeError(w, http.StatusInternalServerError, "erreur serveur")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "compte confirmé"})
}

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

// handleLogin authentifie un utilisateur et renvoie un token de session.
func (a *API) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}

	user, err := a.Users.GetByEmail(r.Context(), req.Email)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "identifiants invalides")
		return
	}
	if !auth.CheckPassword(user.PasswordHash, req.Password) {
		writeError(w, http.StatusUnauthorized, "identifiants invalides")
		return
	}
	if !user.IsConfirmed {
		writeError(w, http.StatusForbidden, "compte non confirmé")
		return
	}

	token, err := auth.GenerateToken()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erreur serveur")
		return
	}
	expiresAt := time.Now().Add(sessionTTL)

	if err := a.Sessions.Create(r.Context(), token, user.ID, expiresAt); err != nil {
		writeError(w, http.StatusInternalServerError, "erreur serveur")
		return
	}

	writeJSON(w, http.StatusOK, loginResponse{Token: token, ExpiresAt: expiresAt})
}

type forgotPasswordRequest struct {
	Email string `json:"email"`
}

// handleForgotPassword génère un token de réinitialisation si le compte
// existe. La réponse est volontairement identique dans tous les cas pour
// ne pas révéler si un email est enregistré.
func (a *API) handleForgotPassword(w http.ResponseWriter, r *http.Request) {
	var req forgotPasswordRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}

	user, err := a.Users.GetByEmail(r.Context(), req.Email)
	if err == nil {
		token, genErr := auth.GenerateToken()
		if genErr == nil {
			if setErr := a.Users.SetResetToken(r.Context(), user.ID, token, time.Now().Add(resetTokenTTL)); setErr == nil {
				log.Printf("[email simulé] token de réinitialisation pour %s : %s", user.Email, token)
			}
		}
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"message": "si un compte existe avec cet email, un lien de réinitialisation a été envoyé",
	})
}

type resetPasswordRequest struct {
	Email       string `json:"email"`
	Token       string `json:"token"`
	NewPassword string `json:"new_password"`
}

// handleResetPassword applique un nouveau mot de passe à partir d'un
// token de réinitialisation valide.
func (a *API) handleResetPassword(w http.ResponseWriter, r *http.Request) {
	var req resetPasswordRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "requête invalide")
		return
	}
	if len(req.NewPassword) < 8 {
		writeError(w, http.StatusBadRequest, "le mot de passe doit faire au moins 8 caractères")
		return
	}

	user, err := a.Users.GetByEmail(r.Context(), req.Email)
	if err != nil {
		writeError(w, http.StatusBadRequest, "token invalide ou expiré")
		return
	}

	validToken := user.ResetToken != "" &&
		subtle.ConstantTimeCompare([]byte(user.ResetToken), []byte(req.Token)) == 1
	notExpired := user.ResetTokenExpiresAt != nil && time.Now().Before(*user.ResetTokenExpiresAt)

	if !validToken || !notExpired {
		writeError(w, http.StatusBadRequest, "token invalide ou expiré")
		return
	}

	passwordHash, err := auth.HashPassword(req.NewPassword)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "erreur serveur")
		return
	}

	if err := a.Users.UpdatePassword(r.Context(), user.ID, passwordHash); err != nil {
		writeError(w, http.StatusInternalServerError, "erreur serveur")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"message": "mot de passe mis à jour"})
}

type userResponse struct {
	Email       string `json:"email"`
	IsAdmin     bool   `json:"is_admin"`
	IsConfirmed bool   `json:"is_confirmed"`
}

// handleMe renvoie le profil de l'utilisateur authentifié (vérifie que le
// middleware requireAuth fonctionne correctement).
func (a *API) handleMe(w http.ResponseWriter, r *http.Request) {
	user, _ := userFromContext(r)
	writeJSON(w, http.StatusOK, userResponse{
		Email:       user.Email,
		IsAdmin:     user.IsAdmin,
		IsConfirmed: user.IsConfirmed,
	})
}
