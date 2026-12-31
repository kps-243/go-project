package api

import (
	"context"
	"database/sql"
	"net/http"
	"strings"
	"time"

	"go-project/internal/models"
)

type ctxKey string

const ctxKeyUser ctxKey = "user"

// requireAuth vérifie le header "Authorization: Bearer <token>", résout
// la session correspondante et place l'utilisateur authentifié dans le
// contexte de la requête avant d'appeler le handler suivant.
func (a *API) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, ok := bearerToken(r)
		if !ok {
			writeError(w, http.StatusUnauthorized, "authentification requise")
			return
		}

		session, err := a.Sessions.Get(r.Context(), token)
		if err != nil {
			if err == sql.ErrNoRows {
				writeError(w, http.StatusUnauthorized, "session invalide")
				return
			}
			writeInternalError(w, err)
			return
		}
		if time.Now().After(session.ExpiresAt) {
			writeError(w, http.StatusUnauthorized, "session expirée")
			return
		}

		user, err := a.Users.GetByID(r.Context(), session.UserID)
		if err != nil {
			writeInternalError(w, err)
			return
		}

		ctx := context.WithValue(r.Context(), ctxKeyUser, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// requireAdmin vérifie l'authentification (comme requireAuth) puis que
// l'utilisateur authentifié est administrateur.
func (a *API) requireAdmin(next http.Handler) http.Handler {
	return a.requireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, _ := userFromContext(r)
		if !user.IsAdmin {
			writeError(w, http.StatusForbidden, "accès réservé aux administrateurs")
			return
		}
		next.ServeHTTP(w, r)
	}))
}

func bearerToken(r *http.Request) (string, bool) {
	header := r.Header.Get("Authorization")
	token, found := strings.CutPrefix(header, "Bearer ")
	if !found || token == "" {
		return "", false
	}
	return token, true
}

// userFromContext récupère l'utilisateur authentifié placé par requireAuth.
func userFromContext(r *http.Request) (models.User, bool) {
	u, ok := r.Context().Value(ctxKeyUser).(models.User)
	return u, ok
}
