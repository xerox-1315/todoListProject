package http

import (
	"encoding/json"
	"errors"
	"time"
)

/*
Описание структур данных для передачи между клиентом и сервером (Data Transfer Object)
*/

// Возвращаемая ошибка
type ErrorDTO struct {
	Message string    // сообщение с ошибкой
	Time    time.Time // время, когда она произошла
}

// преобразование ошибки в строку
func (e ErrorDTO) ToString() string {
	// преобразуем в json
	b, err := json.MarshalIndent(e, "", "	")
	if err != nil {
		panic(err)
	}
	// возвращаем строку
	return string(b)
}

// Принимаемая задача
type TaskDTO struct {
	Title       string // название
	Description string // описание
}

// валидация принимаемой задачи при создании новой
func (t TaskDTO) ValidateForCreate() error {
	// если название пустое
	if t.Title == "" {
		return errors.New("Пустое название задачи")
	}
	// если описание пустое
	if t.Description == "" {
		return errors.New("Пустое описание задачи")
	}
	return nil
}
