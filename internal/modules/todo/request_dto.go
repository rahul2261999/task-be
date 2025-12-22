package todo

import (
	"errors"
	"time"
)

type CreateTodoDTO struct {
	Title       string     `json:"title"`
	Description string     `json:"description"`
	DueDate     *time.Time `json:"due_date"`
}

func (r *CreateTodoDTO) Validate() error {
	switch {
	case r.Title == "":
		return errors.New("title is required")
	case r.Description == "":
		return errors.New("description is required")
	case r.DueDate != nil && r.DueDate.Before(time.Now()):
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
	switch {
	case r.Title != nil && *r.Title == "":
		return errors.New("title is required")
	case r.Description != nil && *r.Description == "":
		return errors.New("description is required")
	case r.Status != nil && *r.Status != TodoStatusPending && *r.Status != TodoStatusInProgress && *r.Status != TodoStatusCompleted && *r.Status != TodoStatusCancelled:
		return errors.New("status is invalid")
	case r.DueDate != nil && r.DueDate.Before(time.Now()):
		return errors.New("due date can not be in the past")
	default:
		return nil
	}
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
