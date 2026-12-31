package service

import (
	todo "auth_todo"
	"auth_todo/pkg/repository"
)

type TodoItemService struct {
	rep repository.TodoItem
}

func NewTodoItemService(rep repository.TodoItem) *TodoItemService {
	return &TodoItemService{rep: rep}
}

func (s *TodoItemService) CreateItem(userID, listID int, newItem todo.TodoItem) (int, error) {
	return s.rep.CreateItem(userID, listID, newItem)
}

func (s *TodoItemService) GetAllItems(userID, listID int) ([]todo.TodoItem, error) {
	return s.rep.GetAllItems(userID, listID)
}

func (s *TodoItemService) GetItemByID(userID, itemID int) (todo.TodoItem, error) {
	return s.rep.GetItemByID(userID, itemID)
}

func (s *TodoItemService) UpdateItemByID(userID, itemID int, updatedItem todo.UpdateItemBody) error {
	if err := updatedItem.Validate(); err != nil {
		return err
	}

	return s.rep.UpdateItemByID(userID, itemID, updatedItem)
}

func (s *TodoItemService) DeleteItemByID(userID, itemID int) error {
	return s.rep.DeleteItemByID(userID, itemID)
}
