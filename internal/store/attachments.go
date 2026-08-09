package store

import (
	"database/sql"
	"errors"

	"tasknest/internal/models"
)

type AttachmentStore struct {
	DB *sql.DB
}

func (s *AttachmentStore) Create(taskID, userID int64, filename, storedName string, size int64) (*models.Attachment, error) {
	res, err := s.DB.Exec(
		`INSERT INTO attachments (task_id, user_id, filename, stored_name, size) VALUES (?, ?, ?, ?, ?)`,
		taskID, userID, filename, storedName, size,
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

func (s *AttachmentStore) GetByID(id int64) (*models.Attachment, error) {
	row := s.DB.QueryRow(
		`SELECT id, task_id, user_id, filename, stored_name, size, created_at FROM attachments WHERE id = ?`,
		id,
	)
	var a models.Attachment
	err := row.Scan(&a.ID, &a.TaskID, &a.UserID, &a.Filename, &a.StoredName, &a.Size, &a.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}
