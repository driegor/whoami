package game

import "time"

type RoomRepository interface {
	Save(room *Room) error
	FindByCode(code string) (*Room, error)
	Delete(code string) error
	FindInactiveSince(t time.Time) []*Room
}
