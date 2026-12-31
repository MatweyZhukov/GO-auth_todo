// Package service содержит бизнес-логику приложения.
package service

import (
	todo "auth_todo"
	"auth_todo/pkg/repository"
)

type Authorization interface {
	CreateUser(user todo.SignUpInput) (int, error)
	GenerateToken(username, password string) (string, error)
	ParseToken(token string) (int, error)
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

type Service struct {
	Authorization
	TodoList
	TodoItem
}

func NewService(rep *repository.Repository) *Service {
	return &Service{
		Authorization: NewAuthService(rep.Authorization),
		TodoList:      NewTodoListService(rep.TodoList),
		TodoItem:      NewTodoItemService(rep.TodoItem),
	}
}
