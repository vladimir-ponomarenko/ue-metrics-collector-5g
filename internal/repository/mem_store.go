package repository

import (
	"sync"
	"ue-metrics-collector-5g/internal/domain"
)

// InMemoryStore implements an in-memory ring buffer for storing processed metrics.
type InMemoryStore struct {
	mu       sync.RWMutex
	data     []domain.ProcessedMetric
	capacity int
	head     int
	full     bool
}

// NewInMemoryStore creates a new in-memory store with the specified capacity.
func NewInMemoryStore(capacity int) *InMemoryStore {
	return &InMemoryStore{
		data:     make([]domain.ProcessedMetric, capacity),
		capacity: capacity,
	}
}

// Add stores a processed metric in the in-memory ring buffer.
func (s *InMemoryStore) Add(m domain.ProcessedMetric) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.data[s.head] = m
	s.head = (s.head + 1) % s.capacity
	if s.head == 0 {
		s.full = true
	}
}

// GetAll retrieves all stored metrics in chronological order.
func (s *InMemoryStore) GetAll() []domain.ProcessedMetric {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if !s.full {
		res := make([]domain.ProcessedMetric, s.head)
		copy(res, s.data[:s.head])
		return res
	}

	res := make([]domain.ProcessedMetric, s.capacity)
	copy(res, s.data[s.head:])
	copy(res[s.capacity-s.head:], s.data[:s.head])
	return res
}
