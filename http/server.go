package http

import (
	"net/http"

	mux "github.com/gorilla/mux"
)

// структура сервера
type HTTPServer struct {
	// хранит указалель на хэндлеры
	httpHandlers *HTTPHandlers
}

// конструктор нового сервера
func NewHTTPServer(httpHandlers *HTTPHandlers) *HTTPServer {
	return &HTTPServer{
		httpHandlers: httpHandlers,
	}
}

// основной метод запуска сервера
func (s *HTTPServer) RunServer() error {
	router := mux.NewRouter()
	// после создания роутера через mux определяем ручки и методы, которые перенапрявляются на свои хэндлеры
	router.Path("/tasks").Methods("POST").HandlerFunc(s.httpHandlers.CreateTaskHandler)
	router.Path("/tasks/{title}").Methods("GET").HandlerFunc(s.httpHandlers.GetTaskHandler)
	router.Path("/tasks").Methods("GET").Queries("done", "true").HandlerFunc(s.httpHandlers.GetNotDoneTasksHandler)
	router.Path("/tasks").Methods("GET").HandlerFunc(s.httpHandlers.GetAllTasksHandler)
	router.Path("/tasks/{title}").Methods("PATCH").HandlerFunc(s.httpHandlers.SetDoneTaskHandler)
	router.Path("/tasks/{title}").Methods("DELETE").HandlerFunc(s.httpHandlers.DeleteTaskHandler)

	// возвращает запущенный сервак на определенном порту
	return http.ListenAndServe(":4096", router)
}
