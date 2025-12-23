package todo

import "context"

type TodoService interface {
	CreateTodo(ctx context.Context, user_id int, todo *CreateTodoDTO) (*Todo, error)
	GetTodoByID(ctx context.Context, todo_id int) (*Todo, error)
	GetTodosByUserID(ctx context.Context, user_id int) ([]Todo, error)
	UpdateTodo(ctx context.Context, todo_id int, todo *UpdateTodoDTO) (*Todo, error)
	DeleteTodo(ctx context.Context, todo_id int) error
}

type todoService struct {
	todoRepo TodoRepository
}

func NewTodoService(todoRepo TodoRepository) TodoService {
	return &todoService{todoRepo: todoRepo}
}

func (s *todoService) CreateTodo(ctx context.Context, user_id int, todo *CreateTodoDTO) (*Todo, error) {
	new_todo := &Todo{
		Title:       todo.Title,
		Description: todo.Description,
		UserId:      user_id,
		Status:      TodoStatusPending,
		DueDate:     todo.DueDate,
		CreatedBy:   user_id,
		UpdatedBy:   user_id,
	}

	new_todo, err := s.todoRepo.Create(ctx, new_todo)

	if err != nil {
		return nil, err
	}

	return new_todo, nil
}

func (s *todoService) GetTodoByID(ctx context.Context, todo_id int) (*Todo, error) {
	todo, err := s.todoRepo.GetByID(ctx, todo_id)

	if err != nil {
		return nil, err
	}

	return todo, nil
}

func (s *todoService) GetTodosByUserID(ctx context.Context, user_id int) ([]Todo, error) {
	todos, err := s.todoRepo.GetByUserID(ctx, user_id)

	if err != nil {
		return nil, err
	}

	return todos, nil
}

func (s *todoService) UpdateTodo(ctx context.Context, todo_id int, todo *UpdateTodoDTO) (*Todo, error) {
	existing_todo, err := s.GetTodoByID(ctx, todo_id)

	if err != nil {
		return nil, err
	}

	if todo.Title != nil {
		existing_todo.Title = *todo.Title
	}
	if todo.Description != nil {
		existing_todo.Description = *todo.Description
	}
	if todo.Status != nil {
		existing_todo.Status = *todo.Status
	}

	if todo.DueDate != nil {
		existing_todo.DueDate = *todo.DueDate
	}

	updated_todo, err := s.todoRepo.Update(ctx, todo_id, existing_todo)

	if err != nil {
		return nil, err
	}

	return updated_todo, nil
}

func (s *todoService) DeleteTodo(ctx context.Context, todo_id int) error {
	_, err := s.GetTodoByID(ctx, todo_id)

	if err != nil {
		return err
	}

	err = s.todoRepo.Delete(ctx, todo_id)

	if err != nil {
		return err
	}

	return nil
}
