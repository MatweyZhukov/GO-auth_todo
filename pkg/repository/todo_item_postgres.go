package repository

import (
	todo "auth_todo"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jmoiron/sqlx"
)

type TodoItemPostgres struct {
	db *sqlx.DB
}

func NewTodoItemPostgres(db *sqlx.DB) *TodoItemPostgres {
	return &TodoItemPostgres{db: db}
}

func (r *TodoItemPostgres) CreateItem(userID, listID int, newItem todo.TodoItem) (int, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	var id int
	createItemQuery := fmt.Sprintf(
		`
		INSERT INTO %s (title, description)
		VALUES ($1, $2)
		RETURNING id
		`,
		todoItemsTable,
	)

	row := tx.QueryRow(createItemQuery, newItem.Title, newItem.Description)
	if err := row.Scan(&id); err != nil {
		return 0, err
	}

	createListItemQuery := fmt.Sprintf(
		`
		INSERT INTO %s (item_id, list_id)
		SELECT $1, list_id
		FROM %s
		WHERE user_id = $2 AND list_id = $3
		`,
		listsItemsTable,
		userListsTable,
	)

	result, err := tx.Exec(createListItemQuery, id, userID, listID)
	if err != nil {
		return 0, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return 0, err
	}

	if rows == 0 {
		return 0, todo.ErrListNotFound
	}

	if err := tx.Commit(); err != nil {
		return 0, err
	}

	return id, nil
}

func (r *TodoItemPostgres) GetAllItems(userID, listID int) ([]todo.TodoItem, error) {
	var exists bool

	checkListQuery := fmt.Sprintf(
		`
		SELECT EXISTS (
			SELECT 1
			FROM %s
			WHERE user_id = $1 AND list_id = $2
		)
		`,
		userListsTable,
	)

	if err := r.db.Get(&exists, checkListQuery, userID, listID); err != nil {
		return nil, err
	}

	if !exists {
		return nil, todo.ErrListNotFound
	}

	items := make([]todo.TodoItem, 0)

	query := fmt.Sprintf(
		`
		SELECT t.id, t.title, t.description, t.done
		FROM %s t
		JOIN %s l ON l.item_id = t.id
		JOIN %s u ON u.list_id = l.list_id
		WHERE l.list_id = $1 AND u.user_id = $2
		`,
		todoItemsTable,
		listsItemsTable,
		userListsTable,
	)

	if err := r.db.Select(&items, query, listID, userID); err != nil {
		return nil, err
	}

	return items, nil
}

func (r *TodoItemPostgres) GetItemByID(userID, itemID int) (todo.TodoItem, error) {
	var item todo.TodoItem

	query := fmt.Sprintf(
		`
		SELECT t.id, t.title, t.description, t.done
		FROM %s t
		JOIN %s l ON l.item_id = t.id
		JOIN %s u ON u.list_id = l.list_id
		WHERE u.user_id = $1 AND l.item_id = $2
		`,
		todoItemsTable,
		listsItemsTable,
		userListsTable,
	)

	err := r.db.Get(&item, query, userID, itemID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return todo.TodoItem{}, todo.ErrItemNotFound
		}

		return todo.TodoItem{}, err
	}

	return item, nil
}

func (r *TodoItemPostgres) UpdateItemByID(userID, itemID int, updatedItem todo.UpdateItemBody) error {
	updatingValues := make([]string, 0)
	args := make([]any, 0)
	argID := 1

	if updatedItem.Title != nil {
		updatingValues = append(updatingValues, fmt.Sprintf("title = $%d", argID))
		args = append(args, *updatedItem.Title)
		argID++
	}

	if updatedItem.Description != nil {
		updatingValues = append(updatingValues, fmt.Sprintf("description = $%d", argID))
		args = append(args, *updatedItem.Description)
		argID++
	}

	if updatedItem.Done != nil {
		updatingValues = append(updatingValues, fmt.Sprintf("done = $%d", argID))
		args = append(args, *updatedItem.Done)
		argID++
	}

	queryValues := strings.Join(updatingValues, ", ")

	query := fmt.Sprintf(
		`
		UPDATE %s t
		SET %s
		FROM %s l, %s u
		WHERE t.id = l.item_id
			AND u.user_id = $%d
			AND l.item_id = $%d
			AND u.list_id = l.list_id
		`,
		todoItemsTable,
		queryValues,
		listsItemsTable,
		userListsTable,
		argID,
		argID+1,
	)

	args = append(args, userID, itemID)

	res, err := r.db.Exec(query, args...)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return todo.ErrItemNotFound
	}

	return nil
}

func (r *TodoItemPostgres) DeleteItemByID(userID, itemID int) error {
	query := fmt.Sprintf(
		`
		DELETE FROM %s t
		USING %s l, %s u
		WHERE u.user_id = $1
			AND l.item_id = $2
			AND l.item_id = t.id
			AND u.list_id = l.list_id
		`,
		todoItemsTable,
		listsItemsTable,
		userListsTable,
	)

	res, err := r.db.Exec(query, userID, itemID)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return todo.ErrItemNotFound
	}

	return nil
}
