// Package todo содержит модели данных и ошибки приложения.
package todo

import (
	"errors"
)

type TodoList struct {
	ID          int    `json:"id" db:"id"`
	Title       string `json:"title" db:"title" binding:"required"`
	Description string `json:"description" db:"description"`
}

type UsersList struct {
	ID     int
	userID int
	listID int
}

type TodoItem struct {
	ID          int    `json:"id" db:"id"`
	Title       string `json:"title" db:"title" binding:"required"`
	Description string `json:"description" db:"description"`
	Done        bool   `json:"done" db:"done"`
}

type ListsItem struct {
	ID     int
	listID int
	itemID int
}

type UpdateListBody struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
}

type UpdateItemBody struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Done        *bool   `json:"done"`
}

var (
	ErrItemNotFound   = errors.New("todo item not found")
	ErrListNotFound   = errors.New("todo list not found")
	ErrNoUpdateFields = errors.New("no fields to update")
)

func (u UpdateListBody) Validate() error {
	if u.Title == nil && u.Description == nil {
		return ErrNoUpdateFields
	}

	return nil
}

func (u UpdateItemBody) Validate() error {
	if u.Title == nil && u.Description == nil && u.Done == nil {
		return ErrNoUpdateFields
	}

	return nil
}
