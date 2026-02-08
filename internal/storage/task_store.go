package storage

import (
	"awesomeProject/internal/models"
	"sync"
)

type TaskStore struct {
	mu     sync.RWMutex
	tasks  map[int]*models.Task
	nextID int
}

func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks:  make(map[int]*models.Task),
		nextID: 1,
	}
}

func (s *TaskStore) Create(task models.Task) models.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	task.ID = s.nextID
	s.nextID++
	taskCopy := task
	s.tasks[task.ID] = &taskCopy
	return task
}

func (s *TaskStore) GetById(id int) (*models.Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil, nil
	}
	return task, nil
}

func (s *TaskStore) GetAll() []models.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	tasks := make([]models.Task, 0, len(s.tasks))
	for _, task := range s.tasks {
		tasks = append(tasks, *task)
	}
	return tasks
}

func (s *TaskStore) Update(id int, done bool) (*models.Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, exists := s.tasks[id]
	if !exists {
		return nil, nil
	}
	task.Done = done

	return task, nil
}
