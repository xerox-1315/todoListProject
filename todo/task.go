package todo

import "time"

type Task struct {
	Title       string     // название задачи
	Description string     // описание задачи
	IsDone      bool       // выполнена/не выполнена
	TimeCreate  time.Time  // время создания
	TimeDone    *time.Time // время выполнения
}

// конструктор новой задачи
func NewTask(title string, description string) Task {
	return Task{
		Title:       title,
		Description: description,
		IsDone:      false,
		TimeCreate:  time.Now(),
		TimeDone:    nil,
	}
}

// метод выполнения задачи (изменяем поле IsDone)
func (t *Task) Done() {
	timeNow := time.Now()
	t.IsDone = true
	t.TimeDone = &timeNow
}
