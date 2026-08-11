package storage

import (
	"sync"

	"desafio-fullstack-veritas/backend/models"

	"github.com/google/uuid"
)

type MemoryStore struct {
	mu    sync.RWMutex
	tasks map[string]models.Task
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		tasks: make(map[string]models.Task),
	}
}

func (s *MemoryStore) GetAll() []models.Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]models.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		result = append(result, t)
	}
	return result
}

func (s *MemoryStore) Create(task models.Task) models.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	task.ID = uuid.NewString()
	s.tasks[task.ID] = task
	return task
}

func (s *MemoryStore) Update(id string, updated models.Task) (models.Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	existing, ok := s.tasks[id]
	if !ok {
		return models.Task{}, false
	}
	updated.ID = existing.ID
	updated.CreatedAt = existing.CreatedAt
	s.tasks[id] = updated
	return updated, true
}

func (s *MemoryStore) UpdateStatus(id string, status models.Status) (models.Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[id]
	if !ok {
		return models.Task{}, false
	}
	task.Status = status
	s.tasks[id] = task
	return task, true
}

func (s *MemoryStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return false
	}
	delete(s.tasks, id)
	return true
}