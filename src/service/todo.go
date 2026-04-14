package service

import (
	"todo/db"
	"todo/src/models"
	"todo/src/repo"
)

type TodoService struct{
	todoRepo repo.TodoRepo
}

func (t TodoService) Create(newTodo models.CreateTodo) error {
	var todo db.TodoTable

	todo.Id = uint64(len(db.Todos) + 1)
	todo.TaskTitle = newTodo.Task
	todo.UserId = newTodo.UserId

	err := t.todoRepo.Create(todo)

	if err != nil {
		return err
	}

	return nil 

}


func (t TodoService) GetTodos(userId uint64) ([]db.TodoTable, error) {

	todos, err := t.todoRepo.GetTodos(userId)

	if err != nil {
		return nil, err
	}

	return todos, nil
}
