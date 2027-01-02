package game

import (
	"errors"
	"time"
)

var (
	ErrInvalidCategory = errors.New("invalid category")
	ErrRoomNotFound    = errors.New("room not found")
)

type Service struct {
	rooms RoomRepository
}

func NewService(rooms RoomRepository) *Service {
	return &Service{rooms: rooms}
}

func (s *Service) CreateRoom(hostName string, category Category) (*Room, error) {
	if !ValidCategory(category) {
		return nil, ErrInvalidCategory
	}

	room := &Room{
		Code:      GenerateCode(),
		Host:      hostName,
		Category:  category,
		State:     StateLobby,
		Players:   []Player{{Name: hostName, MarkerID: 0}},
		CreatedAt: time.Now(),
	}

	if err := s.rooms.Save(room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s *Service) GetRoom(code string) (*Room, error) {
	return s.rooms.FindByCode(code)
}
