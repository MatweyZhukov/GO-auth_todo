package repository

import (
	todo "auth_todo"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

type TodoListPostgres struct {
	db *sqlx.DB
}

func NewTodoListPostgres(db *sqlx.DB) *TodoListPostgres {
	return &TodoListPostgres{db: db}
}

func (r *TodoListPostgres) CreateList(userID int, newList todo.TodoList) (int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var id int
	createListQuery := fmt.Sprintf(
		`
		INSERT INTO %s (title, description)
		VALUES ($1, $2)
		RETURNING id
		`,
		todoListsTable,
	)

	row := tx.QueryRow(createListQuery, newList.Title, newList.Description)
	if err := row.Scan(&id); err != nil {
		return 0, err
	}

	createUserListQuery := fmt.Sprintf(
		`
		INSERT INTO %s (user_id, list_id)
		VALUES ($1, $2)
		`,
		userListsTable,
	)

	_, err = tx.Exec(createUserListQuery, userID, id)
	if err != nil {
		return 0, err
	}

	return id, tx.Commit()
}

func (r *TodoListPostgres) GetAllLists(userID int) ([]todo.TodoList, error) {
	lists := make([]todo.TodoList, 0)

	query := fmt.Sprintf(
		`
		SELECT t.id, t.title, t.description
		FROM %s t
		JOIN %s u ON u.user_id = $1 AND u.list_id = t.id
		`,
		todoListsTable,
		userListsTable,
	)

	err := r.db.Select(&lists, query, userID)
	if err != nil {
		return nil, err
	}

	return lists, nil
}

func (r *TodoListPostgres) GetListByID(userID, listID int) (todo.TodoList, error) {
	var list todo.TodoList

	query := fmt.Sprintf(
		`
		SELECT t.id, t.title, t.description
		FROM %s t
		JOIN %s u ON u.user_id = $1
			AND u.list_id = $2
			AND u.list_id = t.id
		`,
		todoListsTable,
		userListsTable,
	)

	err := r.db.Get(&list, query, userID, listID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return todo.TodoList{}, todo.ErrListNotFound
		}

		return todo.TodoList{}, err
	}

	return list, nil
}

func (r *TodoListPostgres) UpdateListByID(userID, listID int, updatedList todo.UpdateListBody) error {
	updatingValues := make([]string, 0)
	args := make([]any, 0)
	argID := 1

	if updatedList.Title != nil {
		updatingValues = append(updatingValues, fmt.Sprintf("title = $%d", argID))
		args = append(args, *updatedList.Title)
		argID++
	}

	if updatedList.Description != nil {
		updatingValues = append(updatingValues, fmt.Sprintf("description = $%d", argID))
		args = append(args, *updatedList.Description)
		argID++
	}

	queryValues := strings.Join(updatingValues, ", ")

	query := fmt.Sprintf(
		`
		UPDATE %s t
		SET %s
		FROM %s u
		WHERE t.id = u.list_id
			AND u.user_id = $%d
			AND u.list_id = $%d
		`,
		todoListsTable,
		queryValues,
		userListsTable,
		argID,
		argID+1,
	)

	args = append(args, userID, listID)

	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return todo.ErrListNotFound
	}

	return nil
}

func (r *TodoListPostgres) DeleteListByID(userID, listID int) error {
	query := fmt.Sprintf(
		`
		DELETE FROM %s t
		USING %s u
		WHERE u.user_id = $1
			AND u.list_id = $2
			AND u.list_id = t.id
		`,
		todoListsTable,
		userListsTable,
	)

	res, err := r.db.Exec(query, userID, listID)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return todo.ErrListNotFound
	}

	return nil
}
