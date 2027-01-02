package memory

import (
	"sync"
	"time"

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

func (s *RoomStore) Delete(code string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.rooms, code)
	return nil
}

func (s *RoomStore) FindInactiveSince(t time.Time) []*game.Room {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var result []*game.Room
	for _, room := range s.rooms {
		if room.CreatedAt.Before(t) {
			result = append(result, room)
		}
	}
	return result
}
