package http

import (
	"TODO-List/todo"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	mux "github.com/gorilla/mux"
)

// структура хэндлеров
type HTTPHandlers struct {
	todoList *todo.List // указатель на список задач
}

// конструктор структуры хэндлеров
func NewHTTPHandlers(todoList *todo.List) *HTTPHandlers {
	return &HTTPHandlers{
		todoList: todoList,
	}
}

// создание новой задачи
func (h *HTTPHandlers) CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	// в данную переменную будет происходить запись задачи, которую отправил клиент в JSON
	var taskDto TaskDTO
	// если при записи произошла ошибка
	if err := json.NewDecoder(r.Body).Decode(&taskDto); err != nil {
		// создаем новый экземпляр ошибки для передачи, куда запишем сообщение и тепкущее время
		errorDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		// возвращаем ошибку с преобразованной в строку ошибку и статус 400 (Bad Request)
		http.Error(w, errorDTO.ToString(), http.StatusBadRequest)
		return
	}
	// валидируем данные, проверяем, была ли ошибка на валидации
	if err := taskDto.ValidateForCreate(); err != nil {
		// если да, создаем новый экземпляр ошибки
		errorDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		// передаем ошибку и статус 400 (bad Request)
		http.Error(w, errorDTO.ToString(), http.StatusBadRequest)
		return
	}
	// если с переданными данными все хорошо, создаем новую задачу
	task := todo.NewTask(taskDto.Title, taskDto.Description)
	// если на этапе добавления задачи в список произошла ошибка
	if err := h.todoList.AddTask(task); err != nil {
		errorDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		// если эта ошибка является "Задача с таким названием уже существует"
		if errors.Is(err, todo.ErrTaskAlreadyExist) {
			// статус 400 (Bad Request)
			http.Error(w, errorDTO.ToString(), http.StatusBadRequest)
		} else {
			// иначе 409 (Conflict)
			http.Error(w, errorDTO.ToString(), http.StatusConflict)
		}
		return
	}
	b, err := json.MarshalIndent(task, "", "	")
	if err != nil {
		errorDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errorDTO.ToString(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Ошибка при отправке ответа")
		return
	}
}

// получение одной задачи
func (h *HTTPHandlers) GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	// достаем из url название задачи
	title, _ := mux.Vars(r)["title"]
	// пытаемся получить задачу по названию
	task, err := h.todoList.GetTask(title)
	// если возникла ошибка
	if err != nil {
		errorDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		// если эта ошибка яваляется "Задача не найдена"
		if errors.Is(err, todo.ErrTaskNotFound) {
			// оишбка 404 такая задача не найдена
			http.Error(w, errorDTO.ToString(), http.StatusNotFound)
		} else {
			// иначе 500 внутренняя ошибка (на нашей стороне что-то не так)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	// упаковываем задачу в json
	b, err := json.MarshalIndent(task, "", "	")
	// если произошла ошибка, возвращаем внутреннюю ошибку 500
	if err != nil {
		errorDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errorDTO.ToString(), http.StatusInternalServerError)
		return
	}
	// иначе записываем статус ОК
	w.WriteHeader(http.StatusOK)
	// отравляем упакованные в json данные о задаче, если на это этапе ошибка
	if _, err := w.Write(b); err != nil {
		// данные никак отправить не получится, выводим сообщение об ошибке в консоль
		fmt.Println("Ошибка при отправке ответа:", err)
		return
	}
}

// получить все задачи
func (h *HTTPHandlers) GetAllTasksHandler(w http.ResponseWriter, r *http.Request) {
	// обращаемся к листу к методу получения всех задач
	allTasks := h.todoList.ListTasks()
	// упаковываем в json получившуюся мапу
	b, err := json.MarshalIndent(allTasks, "", "	")
	// если возникал ошибка, обрабатываем ее
	if err != nil {
		errorDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		// возвращаем сообщение и статус 500 внутренняя ошибка
		http.Error(w, errorDTO.ToString(), http.StatusInternalServerError)
		return
	}
	// иначе записываем статус ОК
	w.WriteHeader(http.StatusOK)
	// передаем данные клиенту, если на этом этапе ошибка
	if _, err := w.Write(b); err != nil {
		// вывод в консоль и выход
		fmt.Println("Ошибка при отправке ответа:", err.Error())
		return
	}
}

// получить все невыполненные задачи
func (h *HTTPHandlers) GetNotDoneTasksHandler(w http.ResponseWriter, r *http.Request) {
	// обращаемся к листу к методу получения всех невыполненных задач
	notDonetasks := h.todoList.ListNotDoneTasks()
	// упаковываем в json получившуюся мапу
	b, err := json.MarshalIndent(notDonetasks, "", "	")
	if err != nil {
		errorDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		http.Error(w, errorDTO.ToString(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write(b); err != nil {
		fmt.Println("Ошибка при отправке ответа:", err.Error())
		return
	}
}

// установить задачу как выполненную
func (h *HTTPHandlers) SetDoneTaskHandler(w http.ResponseWriter, r *http.Request) {
	// достаем название задачи из url
	title, _ := mux.Vars(r)["title"]
	// выполняем метод по установке задачи как выполненной
	if err := h.todoList.DoneTask(title); err != nil {
		errorDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		// если эта ошибка является "Задача не найдена"
		if errors.Is(err, todo.ErrTaskNotFound) {
			// оишбка 404 такая задача не найдена
			http.Error(w, errorDTO.ToString(), http.StatusNotFound)
		} else {
			// иначе 500 внутренняя ошибка (на нашей стороне что-то не так)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusOK)
}

// удалить задачу
func (h *HTTPHandlers) DeleteTaskHandler(w http.ResponseWriter, r *http.Request) {
	// достаем название задачи из url
	title, _ := mux.Vars(r)["title"]
	// выполняем метод по установке задачи как выполненной
	if err := h.todoList.DeleteTask(title); err != nil {
		errorDTO := ErrorDTO{
			Message: err.Error(),
			Time:    time.Now(),
		}
		// если эта ошибка является "Задача не найдена"
		if errors.Is(err, todo.ErrTaskNotFound) {
			// оишбка 404 такая задача не найдена
			http.Error(w, errorDTO.ToString(), http.StatusNotFound)
		} else {
			// иначе 500 внутренняя ошибка (на нашей стороне что-то не так)
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}
	w.WriteHeader(http.StatusOK)
}
