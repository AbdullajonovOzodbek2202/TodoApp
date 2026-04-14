package handlers

import "todo/src/service"

type Handler struct {
	todoService service.TodoService
	userService service.UserService
}
