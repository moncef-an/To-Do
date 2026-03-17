package service

import (
	"errors"
	"fmt"

	"github.com/moncef-an/to-do/internal/models"
	"github.com/moncef-an/to-do/internal/repository"
)
type TodoService struct {
    repo *repository.TodoRepository
}
func NewTodoService(r *repository.TodoRepository) *TodoService {
    return &TodoService{
        repo: r,
    }
}
func (s *TodoService) GetUserTodos(userID string) ([]models.Todo, error) {
	if userID ==""{
		return nil ,errors.New("There is no user ID ")
	}
	todos, err := s.repo.GetAllbyUser(userID)
    if err != nil {
        return nil, err
    }
	if todos == nil {
        return []models.Todo{}, nil
    }
	return todos ,nil
}
func (s *TodoService)CreateTodo(todo *models.Todo)error{
	if todo.Title==""{
		return errors.New("your to-do must have a title")
	}
	if todo.UserID==""{
		return errors.New("the user is not found")
	}
	err:=s.repo.Create(todo)
	if err!=nil {
		return fmt.Errorf("error %v in save data ",err)
	}
	return nil
}
func (s *TodoService)DeleteTodo(todoId uint,UserID string)error{
	todo, err := s.repo.GetByID(todoId)
    if err != nil {
        return errors.New("task not found")
    }
	if todo.UserID != UserID {
        return errors.New("you are not allowed to modify this task")
    }
	err = s.repo.Delete(todoId)
    if err != nil {
        return fmt.Errorf("problem while deleting %v", err)
    }

    return nil
}

func (s *TodoService) UpdateTask(todoID uint, userID string, updatedData *models.Todo) error {
	existingTodo, err := s.repo.GetByID(todoID)
    if err != nil {
        return errors.New("task not found")
    } 
		if existingTodo.UserID != userID {
        return errors.New("you are not allowed to update this task")
    }
	if updatedData.Title == "" {
        return errors.New("your to-do must have a title")
    }
	existingTodo.Title = updatedData.Title
    existingTodo.Description = updatedData.Description
    existingTodo.IsCompleted = updatedData.IsCompleted
	err = s.repo.Update(existingTodo)
    if err != nil {
		return fmt.Errorf("error while updating data !")
    }

    return nil
}