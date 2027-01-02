package game

import "testing"

func TestGenerateCode(t *testing.T) {
	code := GenerateCode()
	if len(code) != codeLength {
		t.Errorf("code length = %d, want %d", len(code), codeLength)
	}

	codes := make(map[string]bool)
	for range 100 {
		c := GenerateCode()
		if codes[c] {
			t.Errorf("duplicate code generated: %s", c)
		}
		codes[c] = true
	}
}

func newLobbyRoom() *Room {
	return &Room{
		Code:    "TEST01",
		Host:    "Host",
		State:   StateLobby,
		Players: []Player{},
	}
}

func newLobbyRoomWithPlayer() *Room {
	r := newLobbyRoom()
	r.Players = []Player{{Name: "Host", MarkerID: 1}}
	return r
}

func TestAddPlayer(t *testing.T) {
	tests := []struct {
		name     string
		room     func() *Room
		player   string
		marker   int
		wantErr  error
	}{
		{
			name:   "valid join empty room",
			room:   newLobbyRoom,
			player: "Alice",
			marker: 1,
		},
		{
			name:   "valid join with existing player",
			room:   newLobbyRoomWithPlayer,
			player: "Alice",
			marker: 2,
		},
		{
			name:    "room not in lobby",
			room:    func() *Room { r := newLobbyRoom(); r.State = StatePlaying; return r },
			player:  "Alice",
			marker:  2,
			wantErr: ErrRoomNotInLobby,
		},
		{
			name:    "empty name",
			room:    newLobbyRoom,
			player:  "",
			marker:  2,
			wantErr: ErrEmptyName,
		},
		{
			name:    "marker too low",
			room:    newLobbyRoom,
			player:  "Alice",
			marker:  0,
			wantErr: ErrInvalidMarker,
		},
		{
			name:    "marker too high",
			room:    newLobbyRoom,
			player:  "Alice",
			marker:  9,
			wantErr: ErrInvalidMarker,
		},
		{
			name:    "marker taken",
			room:    newLobbyRoomWithPlayer,
			player:  "Alice",
			marker:  1,
			wantErr: ErrMarkerTaken,
		},
		{
			name:    "name taken",
			room:    newLobbyRoomWithPlayer,
			player:  "Host",
			marker:  2,
			wantErr: ErrPlayerNameTaken,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			room := tt.room()
			err := room.AddPlayer(tt.player, tt.marker)
			if err != tt.wantErr {
				t.Errorf("AddPlayer() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil {
				found := false
				for _, p := range room.Players {
					if p.Name == tt.player && p.MarkerID == tt.marker {
						found = true
					}
				}
				if !found {
					t.Errorf("player %q with marker %d not found in %v", tt.player, tt.marker, room.Players)
				}
			}
		})
	}
}

func TestValidCategory(t *testing.T) {
	tests := []struct {
		cat  Category
		want bool
	}{
		{CategoryDemo, true},
		{"invalid", false},
		{"", false},
	}

	for _, tt := range tests {
		t.Run(string(tt.cat), func(t *testing.T) {
			if got := ValidCategory(tt.cat); got != tt.want {
				t.Errorf("ValidCategory(%q) = %v, want %v", tt.cat, got, tt.want)
			}
		})
	}
}
