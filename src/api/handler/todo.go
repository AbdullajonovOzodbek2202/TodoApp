package handlers

import (
	"fmt"
	"todo/db"
	"todo/helpers"
	"todo/src/models"
)

func (h Handler) CreateTodo() {

	helpers.ClearTerminal()

	var todo models.CreateTodo

	fmt.Print("Create Todo: ")
	fmt.Scanln(&todo.Task)

	var newTask db.TodoTable

	newTask.UserId = helpers.Token.Id

	err := h.todoService.Create(todo)

	if err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("201 | Created")
	}

	


}

func (h Handler) MyTodos() {

	helpers.ClearTerminal()

	userId := helpers.Token.Id

	todos, err := h.todoService.GetTodos(userId)

	if err != nil {
		return
	}

	fmt.Println(todos)
	
}