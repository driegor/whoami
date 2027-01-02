package game

import (
	"errors"
	"time"
)

var (
	ErrInvalidCategory = errors.New("invalid category")
	ErrRoomNotFound    = errors.New("room not found")
	ErrRoomNotInLobby  = errors.New("room is not in lobby state")
	ErrEmptyName       = errors.New("player name is required")
	ErrPlayerNameTaken = errors.New("player name already taken")
	ErrRoomFull        = errors.New("room is full")
	ErrNotHost         = errors.New("only the host can do this")
	ErrNotEnoughPlayers = errors.New("need at least 2 players")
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

func (s *Service) JoinRoom(code string, playerName string) (*Room, error) {
	room, err := s.rooms.FindByCode(code)
	if err != nil {
		return nil, err
	}

	if err := room.AddPlayer(playerName); err != nil {
		return nil, err
	}

	if err := s.rooms.Save(room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s *Service) StartGame(code string, hostName string) (*Room, error) {
	room, err := s.rooms.FindByCode(code)
	if err != nil {
		return nil, err
	}

	if err := room.StartGame(hostName); err != nil {
		return nil, err
	}

	if err := s.rooms.Save(room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s *Service) RemovePlayer(code string, playerName string) (*Room, error) {
	room, err := s.rooms.FindByCode(code)
	if err != nil {
		return nil, err
	}

	room.RemovePlayer(playerName)

	if err := s.rooms.Save(room); err != nil {
		return nil, err
	}

	return room, nil
}

func (s *Service) CleanupInactive(maxAge time.Duration) int {
	cutoff := time.Now().Add(-maxAge)
	rooms := s.rooms.FindInactiveSince(cutoff)
	for _, room := range rooms {
		s.rooms.Delete(room.Code)
	}
	return len(rooms)
}

func (s *Service) GetRoom(code string) (*Room, error) {
	return s.rooms.FindByCode(code)
}
