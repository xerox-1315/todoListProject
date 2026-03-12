package main

import (
	"TODO-List/http"
	"TODO-List/todo"
)

func main() {
	todoList := todo.NewList()
	httpHandlers := http.NewHTTPHandlers(todoList)
	httpServer := http.NewHTTPServer(httpHandlers)

	httpServer.RunServer()
}
