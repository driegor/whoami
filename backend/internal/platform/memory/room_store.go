package memory

import (
	"sync"

	"github.com/driegor/whoami/backend/internal/game"
)

type RoomStore struct {
	mu    sync.RWMutex
	rooms map[string]*game.Room
}

func NewRoomStore() *RoomStore {
	return &RoomStore{rooms: make(map[string]*game.Room)}
}

func (s *RoomStore) Save(room *game.Room) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rooms[room.Code] = room
	return nil
}

func (s *RoomStore) FindByCode(code string) (*game.Room, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	room, ok := s.rooms[code]
	if !ok {
		return nil, game.ErrRoomNotFound
	}
	return room, nil
}
