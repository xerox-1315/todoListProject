package todo

import "errors"

/*
Описание ошибок, которые могут возникнуть при работе со списком задач и в целом с задачами
*/

// Задача не найдена
var ErrTaskNotFound = errors.New("Task not found")

// Задача уже существует в списке
var ErrTaskAlreadyExist = errors.New("Task already exist")
