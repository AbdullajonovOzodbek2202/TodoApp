package repo

import (
	"errors"
	"todo/db"
	"todo/helpers"
)

type TodoRepo struct{}

func (t TodoRepo) Create(newTodo db.TodoTable) error {

	for _, todo := range db.Todos {
		if todo.UserId == newTodo.UserId && todo.TaskTitle == newTodo.TaskTitle {
			err := errors.New("ERROR: Dublicate todo!")
			return  err
		}
	}

	db.Todos = append(db.Todos, newTodo)

	return nil
}

func (t TodoRepo) GetTodos(userId uint64) ([]db.TodoTable, error) {

	var todos []db.TodoTable

	for _, v := range db.Todos {
		if userId == helpers.Token.Id {
			todos = append(todos, v)
		}
	}

	return todos, nil 
}