package store

import (
	"context"
	"database/sql"
	"time"

	"go-project/internal/models"
)

// SessionStore donne accès aux sessions d'authentification en base.
type SessionStore struct {
	db *sql.DB
}

func NewSessionStore(db *sql.DB) *SessionStore {
	return &SessionStore{db: db}
}

// Create enregistre une nouvelle session pour un utilisateur.
func (s *SessionStore) Create(ctx context.Context, token string, userID int64, expiresAt time.Time) error {
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO sessions (token, user_id, expires_at) VALUES ($1, $2, $3)
	`, token, userID, expiresAt)
	return err
}

// Get récupère une session par son token. Retourne sql.ErrNoRows si le
// token est inconnu.
func (s *SessionStore) Get(ctx context.Context, token string) (models.Session, error) {
	var sess models.Session
	err := s.db.QueryRowContext(ctx, `
		SELECT token, user_id, created_at, expires_at FROM sessions WHERE token = $1
	`, token).Scan(&sess.Token, &sess.UserID, &sess.CreatedAt, &sess.ExpiresAt)
	return sess, err
}
