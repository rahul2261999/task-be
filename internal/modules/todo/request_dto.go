package todo

import (
	"errors"
	"time"
)

type CreateTodoDTO struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	DueDate     time.Time `json:"due_date"`
}

func (r *CreateTodoDTO) Validate() error {
	now := time.Now().UTC().Truncate(time.Minute)
	due := r.DueDate.UTC().Truncate(time.Minute)

	switch {
	case r.Title == "":
		return errors.New("title is required")
	case r.Description == "":
		return errors.New("description is required")
	case r.DueDate.IsZero():
		return errors.New("due date is required")
	case due.Before(now):
		return errors.New("due date can not be in the past")

	default:
		return nil
	}
}

type UpdateTodoDTO struct {
	Title       *string     `json:"title"`
	Description *string     `json:"description"`
	Status      *TodoStatus `json:"status"`
	DueDate     *time.Time  `json:"due_date"`
}

func (r *UpdateTodoDTO) Validate() error {
	now := time.Now().UTC().Truncate(time.Minute)

	if r.Title != nil && *r.Title == "" {
		return errors.New("title is required")
	}

	if r.Description != nil && *r.Description == "" {
		return errors.New("description is required")
	}

	if r.Status != nil && *r.Status != TodoStatusPending && *r.Status != TodoStatusInProgress && *r.Status != TodoStatusCompleted && *r.Status != TodoStatusCancelled {
		return errors.New("status is invalid")
	}

	if r.DueDate != nil {
		due := r.DueDate.UTC().Truncate(time.Minute)
		if due.Before(now) {
			return errors.New("due date can not be in the past")
		}
	}

	return nil
}

type ListTodoDTO struct {
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

func (r *ListTodoDTO) Validate() error {
	switch {
	case r.Page <= 0:
		return errors.New("page is required")
	case r.Limit <= 0:
		return errors.New("limit is required")
	default:
		return nil
	}
}
