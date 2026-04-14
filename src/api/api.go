package api

import (
	"fmt"
	"todo/helpers"
	handlers "todo/src/api/handler"
)

func printAuthorizedUserEndpoints() {
	fmt.Print(`
		/logout
		/users
		/create-todo
		/my-account
		/my-todos
	
		
		/`)
	
}

func printUnAuthorizedUserEndpoints() {
	fmt.Print(`
		/sign-up
		/login
	
		
		/`)
}


func Api() {

	var h = handlers.Handler{}

	fmt.Println("App is running on console")

	for {
		if helpers.Token == nil {
			printUnAuthorizedUserEndpoints()
		} else {
			printAuthorizedUserEndpoints()
		}

		var endpoint string

		fmt.Scanln(&endpoint)

		switch endpoint {
		case "sign-up":
			h.SignUp()
		case "login":
			h.Login()
		case "logout":
			h.LogOut()
		case "users":
			h.Users()
		case "create-todo":
			if helpers.Token == nil {
				fmt.Println("401 | Unauthorized user!")
				continue
			}
			h.CreateTodo()
		case "my-account":
			if helpers.Token == nil {
				fmt.Println("401 | UnAuthorized user!")
				continue
			}
			h.Account()
		case "my-todos":
			if helpers.Token == nil {
				fmt.Println("401 | Unauthorized user!")
				continue
			}

			h.MyTodos()
		}
	}
}
