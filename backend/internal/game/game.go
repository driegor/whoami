package game

import (
	"crypto/rand"
	"math/big"
	"time"
)

type State string

const (
	StateLobby    State = "lobby"
	StatePlaying  State = "playing"
	StateFinished State = "finished"
)

type Category string

const (
	CategoryDemo Category = "demo"
)

type Player struct {
	Name     string `json:"name"`
	MarkerID int    `json:"marker_id"`
}

type Room struct {
	Code      string    `json:"code"`
	Host      string    `json:"host"`
	Category  Category  `json:"category"`
	State     State     `json:"state"`
	Players   []Player  `json:"players"`
	CreatedAt time.Time `json:"created_at"`
}

const codeLength = 6
const codeChars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func GenerateCode() string {
	b := make([]byte, codeLength)
	for i := range codeLength {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(codeChars))))
		b[i] = codeChars[n.Int64()]
	}
	return string(b)
}

const (
	MinMarkerID = 1
	MaxMarkerID = 8
)

func ValidCategory(c Category) bool {
	return c == CategoryDemo
}

func (r *Room) AddPlayer(name string, markerID int) error {
	if r.State != StateLobby {
		return ErrRoomNotInLobby
	}
	if name == "" {
		return ErrEmptyName
	}
	if markerID < MinMarkerID || markerID > MaxMarkerID {
		return ErrInvalidMarker
	}
	for _, p := range r.Players {
		if p.MarkerID == markerID {
			return ErrMarkerTaken
		}
		if p.Name == name {
			return ErrPlayerNameTaken
		}
	}
	r.Players = append(r.Players, Player{Name: name, MarkerID: markerID})
	return nil
}
