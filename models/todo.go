package models

import (
	"fmt"
	"sync"
	"time"
)

type Todo struct {
	ID        string `json: "id"`
	Text      string `json: "text"`
	Done      bool   `json: "done"`
	CreatedAt string `json:"createdAt"`
}

type TodoStore struct {
	mu     sync.RWMutex
	todos  map[string]*Todo
	nextID int
}

func NewTodoStore() *TodoStore {
	return &TodoStore{
		todos:  make(map[string]*Todo),
		nextID: 1,
	}
}

// GetAll returns all todos
func (s *TodoStore) GetAll() []*Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	todos := make([]*Todo, 0, len(s.todos))
	for _, todo := range s.todos {
		todos = append(todos, todo)
	}
	return todos
}

// GetByID returns a todo by an ID
func (s *TodoStore) GetByID(id string) *Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.todos[id]
}

// GetByStatus returns a todo based on their done status
func (s *TodoStore) GetByStatus(done bool) []*Todo {
	s.mu.RLock()
	defer s.mu.RUnlock()

	todos := make([]*Todo, 0, len(s.todos))
	for _, todo := range s.todos {
		if todo.Done == done {
			todos = append(todos, todo)
		}
	}
	return todos
}

// Create adds new todo
func (s *TodoStore) Create(text string) *Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := s.nextID
	s.nextID++

	todo := &Todo{
		ID:        fmt.Sprintf("%d", id),
		Text:      text,
		Done:      false,
		CreatedAt: time.Now().Format(time.RFC3339),
	}

	s.todos[todo.ID] = todo
	return todo
}

// Update modifies an existing todo
func (s *TodoStore) Update(id string, text *string, done *bool) *Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, ok := s.todos[id]
	if !ok {
		return nil
	}

	if text != nil {
		todo.Text = *text
	}

	if done != nil {
		todo.Done = *done
	}

	return todo
}

// Delete removes a todo by its ID
func (s *TodoStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, ok := s.todos[id]
	if !ok {
		return false
	}

	delete(s.todos, id)
	return true
}

// Toggle changes the done status of a todo
func (s *TodoStore) Toggle(id string) *Todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	todo, ok := s.todos[id]
	if !ok {
		return nil
	}

	todo.Done = !todo.Done
	return todo
}
