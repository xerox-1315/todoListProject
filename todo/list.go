package todo

import (
	"sync"
)

// структура списка задач
type List struct {
	tasks map[string]Task // мапа с задачами (название -> экземпляр задачи)
	mtx   sync.RWMutex    // мьютекс для избежания гонки данных
}

// конструктор нового списка задач
func NewList() *List {
	return &List{
		tasks: make(map[string]Task),
	}
}

// метод получения одной задачи по названию
func (l *List) GetTask(title string) (Task, error) {
	task, ok := l.tasks[title]
	// если такого элемента нет в мапе, возвращаем ошибку
	if !ok {
		return Task{}, ErrTaskNotFound
	}
	return task, nil
}

// метод добавления новой задачи в мапу
func (l *List) AddTask(task Task) error {
	// необходимо взять блокировку на чтение и запись другим горутинам
	l.mtx.Lock()
	// разблокируем, перед завершением функции
	defer l.mtx.Unlock()

	// проверяем, есть ли элемент с таким названием
	// если элемент с таким названием уже есть, возвращаем ошибку
	if _, ok := l.tasks[task.Title]; ok {
		return ErrTaskAlreadyExist
	}
	// в противном случае добавляем task в мапу
	l.tasks[task.Title] = task
	return nil
}

// метод получения всех задач
func (l *List) ListTasks() map[string]Task {
	// необходимо взять блокировку на чтение другим горутинам
	l.mtx.RLock()
	// разблокируем, перед завершением функции
	defer l.mtx.RUnlock()

	// создаем новую мапу, в которую сложим все ключи и значения из поля tasks,
	// дабы избежать ненужного изменения данных
	tmp := make(map[string]Task)
	for k, v := range l.tasks {
		tmp[k] = v
	}
	return tmp
}

// метод получения всех невыполненных задач
func (l *List) ListNotDoneTasks() map[string]Task {
	// необходимо взять блокировку на чтение другим горутинам
	l.mtx.RLock()
	// разблокируем, перед завершением функции
	defer l.mtx.RUnlock()

	// создаем новую мапу
	tmp := make(map[string]Task)
	// итерируемся по всем задачам
	for title, task := range l.tasks {
		// если задача еще не выполнена
		if task.IsDone == false {
			// добавляем ее в новую мапу
			tmp[title] = task
		}
	}
	return tmp
}

// метод отметки выполненного задания из списка
func (l *List) DoneTask(title string) error {
	// необходимо взять блокировку на чтение и запись другим горутинам
	l.mtx.Lock()
	// разблокируем, перед завершением функции
	defer l.mtx.Unlock()

	task, ok := l.tasks[title]
	// если такой задачи нет
	if !ok {
		return ErrTaskNotFound
	}
	// иначе отмечаем, как выполненное, обращаясь к методу структуры Task
	task.Done()
	// обновляем в мапе данную задачу, так как в значениях она не изменилась
	l.tasks[title] = task
	return nil
}

// метод удаления задачи из списка
func (l *List) DeleteTask(title string) error {
	// необходимо взять блокировку на чтение другим горутинам
	l.mtx.Lock()
	// разблокируем, перед завершением функции
	defer l.mtx.Unlock()

	_, ok := l.tasks[title]
	// проверяем, есть ли задача с таким названием в мапе вообще
	if !ok {
		// если нет, возвращаем ошибку
		return ErrTaskNotFound
	}
	// иначе удаляем
	delete(l.tasks, title)
	return nil
}
