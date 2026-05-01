package hub

import (
	"sync"

	"gorm.io/gorm"
)

// GormRoomModel represents the room entity in the database.
type GormRoomModel struct {
	ID string `gorm:"primaryKey"`
}

// TableName sets the custom table name for GORM.
func (GormRoomModel) TableName() string {
	return "rooms"
}

// GormStore implements RoomStore using a SQL database via GORM.
// It maintains an in-memory cache of active Room objects to track live Peer connections.
type GormStore struct {
	db    *gorm.DB
	cache map[string]*Room
	mu    sync.RWMutex
}

// NewGormStore creates a new GormStore and performs auto-migration.
func NewGormStore(db *gorm.DB) *GormStore {
	db.AutoMigrate(&GormRoomModel{})
	return &GormStore{
		db:    db,
		cache: make(map[string]*Room),
	}
}

func (s *GormStore) GetRoom(id string) (*Room, error) {
	s.mu.RLock()
	if r, ok := s.cache[id]; ok {
		s.mu.RUnlock()
		return r, nil
	}
	s.mu.RUnlock()

	var gRoom GormRoomModel
	if err := s.db.First(&gRoom, "id = ?", id).Error; err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	// Double check cache after acquiring lock
	if r, ok := s.cache[id]; ok {
		return r, nil
	}
	room := NewRoom(id)
	s.cache[id] = room
	return room, nil
}

func (s *GormStore) CreateRoom(id string) (*Room, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	var gRoom GormRoomModel
	if err := s.db.FirstOrCreate(&gRoom, GormRoomModel{ID: id}).Error; err != nil {
		return nil, err
	}

	if room, ok := s.cache[id]; ok {
		return room, nil
	}

	room := NewRoom(id)
	s.cache[id] = room
	return room, nil
}

func (s *GormStore) RemoveRoom(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.db.Delete(&GormRoomModel{}, "id = ?", id).Error; err != nil {
		return err
	}
	delete(s.cache, id)
	return nil
}

func (s *GormStore) ListRooms() ([]*Room, error) {
	var gRooms []GormRoomModel
	if err := s.db.Find(&gRooms).Error; err != nil {
		return nil, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	rooms := make([]*Room, 0, len(gRooms))
	for _, gr := range gRooms {
		if r, ok := s.cache[gr.ID]; ok {
			rooms = append(rooms, r)
		} else {
			// Room exists in DB but not in cache (no active connections)
			room := NewRoom(gr.ID)
			s.cache[gr.ID] = room
			rooms = append(rooms, room)
		}
	}
	return rooms, nil
}
