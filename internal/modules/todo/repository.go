package todo

import "context"

type TodoRepository interface {
	Create(ctx context.Context, todo *Todo) (*Todo, error)
	GetByID(ctx context.Context, todo_id int) (*Todo, error)
	GetByUserID(ctx context.Context, user_id int) ([]Todo, error)
	Update(ctx context.Context, todo_id int, todo *Todo) (*Todo, error)
	Delete(ctx context.Context, todo_id int) error
}
