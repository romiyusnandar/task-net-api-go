package store

import (
	"database/sql"
	"errors"

	"tasknest/internal/models"
)

type TaskStore struct {
	DB *sql.DB
}

func (s *TaskStore) Create(userID int64, title, description string) (*models.Task, error) {
	res, err := s.DB.Exec(
		`INSERT INTO tasks (user_id, title, description, status) VALUES (?, ?, ?, 'open')`,
		userID, title, description,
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

func (s *TaskStore) GetByID(id int64) (*models.Task, error) {
	row := s.DB.QueryRow(
		`SELECT id, user_id, title, description, status, created_at FROM tasks WHERE id = ?`,
		id,
	)
	var t models.Task
	err := row.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (s *TaskStore) ListByUser(userID int64) ([]models.Task, error) {
	rows, err := s.DB.Query(
		`SELECT id, user_id, title, description, status, created_at FROM tasks WHERE user_id = ? ORDER BY id DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var t models.Task
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Description, &t.Status, &t.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, t)
	}
	return tasks, rows.Err()
}

func (s *TaskStore) Update(id int64, title, description, status string) error {
	_, err := s.DB.Exec(
		`UPDATE tasks SET title = ?, description = ?, status = ? WHERE id = ?`,
		title, description, status, id,
	)
	return err
}

func (s *TaskStore) Delete(id int64) error {
	_, err := s.DB.Exec(`DELETE FROM tasks WHERE id = ?`, id)
	return err
}
