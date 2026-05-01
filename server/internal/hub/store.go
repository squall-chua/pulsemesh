package hub

import (
	"sync"
)

// RoomStore defines the interface for managing rooms and their metadata.
type RoomStore interface {
	GetRoom(id string) (*Room, error)
	CreateRoom(id string) (*Room, error)
	RemoveRoom(id string) error
	ListRooms() ([]*Room, error)
}

// MemoryStore implements RoomStore using in-memory maps.
type MemoryStore struct {
	rooms map[string]*Room
	mu    sync.RWMutex
}

func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		rooms: make(map[string]*Room),
	}
}

func (s *MemoryStore) GetRoom(id string) (*Room, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.rooms[id], nil
}

func (s *MemoryStore) CreateRoom(id string) (*Room, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if room, ok := s.rooms[id]; ok {
		return room, nil
	}
	room := NewRoom(id)
	s.rooms[id] = room
	return room, nil
}

func (s *MemoryStore) RemoveRoom(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.rooms, id)
	return nil
}

func (s *MemoryStore) ListRooms() ([]*Room, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rooms := make([]*Room, 0, len(s.rooms))
	for _, r := range s.rooms {
		rooms = append(rooms, r)
	}
	return rooms, nil
}
