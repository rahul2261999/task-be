package todo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

type todoRepositorySQL struct {
	db *sql.DB
}

func NewTodoRepositorySQL(db *sql.DB) TodoRepository {
	return &todoRepositorySQL{db: db}
}

func (r *todoRepositorySQL) Create(ctx context.Context, todo *Todo) (*Todo, error) {
	createTodoQuery := `
	INSERT INTO todos (title, description, status, user_id, due_date, created_by, updated_by)
	VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	result, err := r.db.ExecContext(ctx, createTodoQuery, todo.Title, todo.Description, todo.Status, todo.UserId, todo.DueDate, todo.CreatedBy, todo.UpdatedBy)

	if err != nil {
		return nil, fmt.Errorf("todoRepositorySQL: create todo: %w",
			errors.Join(ErrTodoInternal, err))
	}

	inserted_id, err := result.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("todoRepositorySQL: fetch last insert id: %w",
			errors.Join(ErrTodoInternal, err))
	}

	todo.Id = int(inserted_id)

	return todo, nil
}

func (r *todoRepositorySQL) GetByID(ctx context.Context, todo_id int) (*Todo, error) {
	getTodoQuery := `
	SELECT id, title, description, status, user_id, due_date
	FROM todos
	WHERE id = ?
	`

	row := r.db.QueryRowContext(ctx, getTodoQuery, todo_id)

	var todo Todo

	err := row.Scan(&todo.Id, &todo.Title, &todo.Description, &todo.Status, &todo.UserId, &todo.DueDate)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("todoRepositorySQL: get todo by id: %w",
				errors.Join(ErrTodoNotFound, err))
		}

		return nil, fmt.Errorf("todoRepositorySQL: get todo by id: %w",
			errors.Join(ErrTodoInternal, err))
	}

	return &todo, nil
}

func (r *todoRepositorySQL) GetByUserID(ctx context.Context, user_id int) ([]Todo, error) {
	getTodosQuery := `
	SELECT id, title, description, status, user_id, due_date
	FROM todos
	WHERE user_id = ?
	`

	rows, err := r.db.QueryContext(ctx, getTodosQuery, user_id)

	if err != nil {
		return nil, fmt.Errorf("todoRepositorySQL: get todos by user id: %w",
			errors.Join(ErrTodoInternal, err))
	}

	defer rows.Close()

	var todos []Todo

	for rows.Next() {
		var todo Todo

		err := rows.Scan(&todo.Id, &todo.Title, &todo.Description, &todo.Status, &todo.UserId, &todo.DueDate)

		if err != nil {
			return nil, fmt.Errorf("todoRepositorySQL: get todos by user id: %w",
				errors.Join(ErrTodoInternal, err))
		}

		todos = append(todos, todo)
	}

	return todos, nil
}

func (r *todoRepositorySQL) Update(ctx context.Context, todo_id int, todo *Todo) (*Todo, error) {
	updateTodoQuery := `
	UPDATE todos
	SET title = ?, description = ?, status = ?, due_date = ?
	WHERE id = ?
	`

	result, err := r.db.ExecContext(ctx, updateTodoQuery, todo.Title, todo.Description, todo.Status, todo.DueDate, todo_id)

	if err != nil {
		return nil, fmt.Errorf("todoRepositorySQL: update todo: %w",
			errors.Join(ErrTodoInternal, err))
	}

	affected_rows, err := result.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("todoRepositorySQL: fetch affected rows: %w",
			errors.Join(ErrTodoInternal, err))
	}

	if affected_rows == 0 {
		return nil, fmt.Errorf("todoRepositorySQL: update todo: %w",
			errors.Join(ErrTodoNotFound, errors.New("todo not found")))
	}

	return todo, nil
}

func (r *todoRepositorySQL) Delete(ctx context.Context, todo_id int) error {
	deleteTodoQuery := `
	DELETE FROM todos
	WHERE id = ?
	`

	result, err := r.db.ExecContext(ctx, deleteTodoQuery, todo_id)

	if err != nil {
		return fmt.Errorf("todoRepositorySQL: delete todo: %w",
			errors.Join(ErrTodoInternal, err))
	}

	affected_rows, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("todoRepositorySQL: fetch affected rows: %w",
			errors.Join(ErrTodoInternal, err))
	}

	if affected_rows == 0 {
		return fmt.Errorf("todoRepositorySQL: delete todo: %w",
			errors.Join(ErrTodoNotFound, errors.New("todo not found")))
	}

	return nil
}
