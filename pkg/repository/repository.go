// Package repository содержит методы взаимодействия с базой данных.
package repository

import (
	todo "auth_todo"

	"github.com/jmoiron/sqlx"
)

type Authorization interface {
	CreateUser(newUser todo.SignUpInput) (int, error)
	GetUser(username string) (todo.User, error)
}

type TodoList interface {
	CreateList(userID int, newList todo.TodoList) (int, error)
	GetAllLists(userID int) ([]todo.TodoList, error)
	GetListByID(userID, listID int) (todo.TodoList, error)
	UpdateListByID(userID, listID int, updatedList todo.UpdateListBody) error
	DeleteListByID(userID, listID int) error
}

type TodoItem interface {
	CreateItem(userID, listID int, newItem todo.TodoItem) (int, error)
	GetAllItems(userID, listID int) ([]todo.TodoItem, error)
	GetItemByID(userID, itemID int) (todo.TodoItem, error)
	UpdateItemByID(userID, itemID int, updatedItem todo.UpdateItemBody) error
	DeleteItemByID(userID, itemID int) error
}

type Repository struct {
	Authorization
	TodoList
	TodoItem
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Authorization: NewAuthPostgres(db),
		TodoList:      NewTodoListPostgres(db),
		TodoItem:      NewTodoItemPostgres(db),
	}
}
