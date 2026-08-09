package store

import (
	"database/sql"
	"errors"
	"time"
)

type PasswordResetStore struct {
	DB *sql.DB
}

func (s *PasswordResetStore) Create(token string, userID int64, ttl time.Duration) error {
	_, err := s.DB.Exec(
		`INSERT INTO password_reset_tokens (token, user_id, expires_at) VALUES (?, ?, ?)`,
		token, userID, time.Now().Add(ttl),
	)
	return err
}

func (s *PasswordResetStore) GetUserID(token string) (int64, error) {
	var userID int64
	var expiresAt time.Time
	var used bool
	err := s.DB.QueryRow(
		`SELECT user_id, expires_at, used FROM password_reset_tokens WHERE token = ?`, token,
	).Scan(&userID, &expiresAt, &used)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	if used || time.Now().After(expiresAt) {
		return 0, ErrNotFound
	}
	return userID, nil
}

func (s *PasswordResetStore) MarkUsed(token string) error {
	_, err := s.DB.Exec(`UPDATE password_reset_tokens SET used = 1 WHERE token = ?`, token)
	return err
}
