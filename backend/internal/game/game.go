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
	CategoryEasy   Category = "easy"
	CategoryMedium Category = "medium"
	CategoryHard   Category = "hard"
)

type Player struct {
	Name     string `json:"name"`
	MarkerID int    `json:"marker_id"`
}

type Room struct {
	Code      string   `json:"code"`
	Host      string   `json:"host"`
	Category  Category `json:"category"`
	State     State    `json:"state"`
	Players   []Player `json:"players"`
	CreatedAt time.Time `json:"created_at"`
}

const codeLength = 6
const codeChars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

func GenerateCode() string {
	b := make([]byte, codeLength)
	for i := range b {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(codeChars))))
		b[i] = codeChars[n.Int64()]
	}
	return string(b)
}

func ValidCategory(c Category) bool {
	return c == CategoryEasy || c == CategoryMedium || c == CategoryHard
}
