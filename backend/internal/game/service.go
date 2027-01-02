package game

import (
	"errors"
	"time"
)

var (
	ErrInvalidCategory = errors.New("invalid category")
	ErrRoomNotFound    = errors.New("room not found")
	ErrRoomNotInLobby  = errors.New("room is not in lobby state")
	ErrMarkerTaken     = errors.New("marker already taken")
	ErrInvalidMarker   = errors.New("invalid marker id")
	ErrEmptyName       = errors.New("player name is required")
	ErrPlayerNameTaken = errors.New("player name already taken")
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
		Players:   []Player{},
		CreatedAt: time.Now(),
	}

	if err := s.rooms.Save(room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s *Service) JoinRoom(code string, playerName string, markerID int) (*Room, error) {
	room, err := s.rooms.FindByCode(code)
	if err != nil {
		return nil, err
	}

	if err := room.AddPlayer(playerName, markerID); err != nil {
		return nil, err
	}

	if err := s.rooms.Save(room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s *Service) GetRoom(code string) (*Room, error) {
	return s.rooms.FindByCode(code)
}
