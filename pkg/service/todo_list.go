package service

import (
	todo "auth_todo"
	"auth_todo/pkg/repository"
)

type TodoListService struct {
	rep repository.TodoList
}

func NewTodoListService(rep repository.TodoList) *TodoListService {
	return &TodoListService{rep: rep}
}

func (s *TodoListService) CreateList(userID int, newList todo.TodoList) (int, error) {
	return s.rep.CreateList(userID, newList)
}

func (s *TodoListService) GetAllLists(userID int) ([]todo.TodoList, error) {
	return s.rep.GetAllLists(userID)
}

func (s *TodoListService) GetListByID(userID, listID int) (todo.TodoList, error) {
	return s.rep.GetListByID(userID, listID)
}

func (s *TodoListService) UpdateListByID(userID, listID int, updatedList todo.UpdateListBody) error {
	if err := updatedList.Validate(); err != nil {
		return err
	}

	return s.rep.UpdateListByID(userID, listID, updatedList)
}

func (s *TodoListService) DeleteListByID(userID, listID int) error {
	return s.rep.DeleteListByID(userID, listID)
}
