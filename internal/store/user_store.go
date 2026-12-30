package store

import (
	"context"
	"database/sql"
	"time"

	"go-project/internal/models"
)

// UserStore donne accès aux comptes utilisateurs en base.
type UserStore struct {
	db *sql.DB
}

func NewUserStore(db *sql.DB) *UserStore {
	return &UserStore{db: db}
}

// Create insère un nouvel utilisateur non confirmé, avec son code de
// confirmation initial.
func (s *UserStore) Create(ctx context.Context, email, passwordHash, confirmationCode string, confirmationExpiresAt time.Time) (models.User, error) {
	var u models.User
	err := s.db.QueryRowContext(ctx, `
		INSERT INTO users (email, password_hash, confirmation_code, confirmation_expires_at)
		VALUES ($1, $2, $3, $4)
		RETURNING id, email, password_hash, is_admin, is_confirmed, created_at
	`, email, passwordHash, confirmationCode, confirmationExpiresAt).Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.IsAdmin, &u.IsConfirmed, &u.CreatedAt,
	)
	return u, err
}

// GetByEmail récupère un utilisateur par son email. Retourne sql.ErrNoRows
// si aucun compte ne correspond.
func (s *UserStore) GetByEmail(ctx context.Context, email string) (models.User, error) {
	return s.scanOne(s.db.QueryRowContext(ctx, `
		SELECT id, email, password_hash, is_admin, is_confirmed,
		       confirmation_code, confirmation_expires_at,
		       reset_token, reset_token_expires_at, created_at
		FROM users WHERE email = $1
	`, email))
}

// GetByID récupère un utilisateur par son identifiant technique.
func (s *UserStore) GetByID(ctx context.Context, id int64) (models.User, error) {
	return s.scanOne(s.db.QueryRowContext(ctx, `
		SELECT id, email, password_hash, is_admin, is_confirmed,
		       confirmation_code, confirmation_expires_at,
		       reset_token, reset_token_expires_at, created_at
		FROM users WHERE id = $1
	`, id))
}

func (s *UserStore) scanOne(row *sql.Row) (models.User, error) {
	var (
		u                     models.User
		confirmationCode      sql.NullString
		confirmationExpiresAt sql.NullTime
		resetToken            sql.NullString
		resetTokenExpiresAt   sql.NullTime
	)
	err := row.Scan(
		&u.ID, &u.Email, &u.PasswordHash, &u.IsAdmin, &u.IsConfirmed,
		&confirmationCode, &confirmationExpiresAt,
		&resetToken, &resetTokenExpiresAt, &u.CreatedAt,
	)
	if err != nil {
		return u, err
	}
	u.ConfirmationCode = confirmationCode.String
	if confirmationExpiresAt.Valid {
		u.ConfirmationExpiresAt = &confirmationExpiresAt.Time
	}
	u.ResetToken = resetToken.String
	if resetTokenExpiresAt.Valid {
		u.ResetTokenExpiresAt = &resetTokenExpiresAt.Time
	}
	return u, nil
}

// Confirm marque le compte comme confirmé et efface le code de confirmation.
func (s *UserStore) Confirm(ctx context.Context, userID int64) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE users
		SET is_confirmed = TRUE, confirmation_code = NULL, confirmation_expires_at = NULL
		WHERE id = $1
	`, userID)
	return err
}

// SetResetToken enregistre un token de réinitialisation de mot de passe.
func (s *UserStore) SetResetToken(ctx context.Context, userID int64, token string, expiresAt time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE users SET reset_token = $1, reset_token_expires_at = $2 WHERE id = $3
	`, token, expiresAt, userID)
	return err
}

// UpdatePassword remplace le hash de mot de passe et invalide tout token
// de réinitialisation en cours.
func (s *UserStore) UpdatePassword(ctx context.Context, userID int64, passwordHash string) error {
	_, err := s.db.ExecContext(ctx, `
		UPDATE users
		SET password_hash = $1, reset_token = NULL, reset_token_expires_at = NULL
		WHERE id = $2
	`, passwordHash, userID)
	return err
}
