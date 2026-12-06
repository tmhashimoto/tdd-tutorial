package main

import "sync"

type todo struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
}

// store はメモリ上に TODO を持つ。サーバーを止めると消える。
type store struct {
	mu     sync.Mutex
	todos  map[int]todo
	nextID int
}

func newStore() *store {
	return &store{todos: map[int]todo{}, nextID: 1}
}

func (s *store) create(title string) todo {
	s.mu.Lock()
	defer s.mu.Unlock()

	t := todo{ID: s.nextID, Title: title}
	s.todos[t.ID] = t
	s.nextID++
	return t
}

func (s *store) get(id int) (todo, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	t, ok := s.todos[id]
	return t, ok
}
