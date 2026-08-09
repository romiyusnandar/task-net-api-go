package store

import (
	"database/sql"
	"errors"
	"time"

	"tasknest/internal/models"
)

var ErrNotFound = errors.New("not found")

type UserStore struct {
	DB *sql.DB
}

func (s *UserStore) Create(username, passwordHash string) (*models.User, error) {
	res, err := s.DB.Exec(
		`INSERT INTO users (username, password_hash, role) VALUES (?, ?, 'user')`,
		username, passwordHash,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return s.GetByID(id)
}

func (s *UserStore) GetByUsername(username string) (*models.User, error) {
	row := s.DB.QueryRow(
		`SELECT id, username, password_hash, role, created_at FROM users WHERE username = ?`,
		username,
	)
	return scanUser(row)
}

func (s *UserStore) UpdatePassword(id int64, passwordHash string) error {
	_, err := s.DB.Exec(`UPDATE users SET password_hash = ? WHERE id = ?`, passwordHash, id)
	return err
}

func (s *UserStore) GetByID(id int64) (*models.User, error) {
	row := s.DB.QueryRow(
		`SELECT id, username, password_hash, role, created_at FROM users WHERE id = ?`,
		id,
	)
	return scanUser(row)
}

func scanUser(row *sql.Row) (*models.User, error) {
	var u models.User
	err := row.Scan(&u.ID, &u.Username, &u.PasswordHash, &u.Role, &u.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

type SessionStore struct {
	DB *sql.DB
}

func (s *SessionStore) Create(token string, userID int64, ttl time.Duration) error {
	_, err := s.DB.Exec(
		`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		token, userID, time.Now().Add(ttl),
	)
	return err
}

func (s *SessionStore) GetUserID(token string) (int64, error) {
	var userID int64
	var expiresAt time.Time
	err := s.DB.QueryRow(
		`SELECT user_id, expires_at FROM sessions WHERE token = ?`, token,
	).Scan(&userID, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotFound
	}
	if err != nil {
		return 0, err
	}
	if time.Now().After(expiresAt) {
		_ = s.Delete(token)
		return 0, ErrNotFound
	}
	return userID, nil
}

func (s *SessionStore) Delete(token string) error {
	_, err := s.DB.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}
