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
		name       string
		room       func() *Room
		player     string
		wantErr    error
		wantMarker int
	}{
		{
			name:       "first player gets marker 1",
			room:       newLobbyRoom,
			player:     "Alice",
			wantMarker: 1,
		},
		{
			name:       "second player gets marker 2",
			room:       newLobbyRoomWithPlayer,
			player:     "Alice",
			wantMarker: 2,
		},
		{
			name:    "room not in lobby",
			room:    func() *Room { r := newLobbyRoom(); r.State = StatePlaying; return r },
			player:  "Alice",
			wantErr: ErrRoomNotInLobby,
		},
		{
			name:    "empty name",
			room:    newLobbyRoom,
			player:  "",
			wantErr: ErrEmptyName,
		},
		{
			name:    "name taken",
			room:    newLobbyRoomWithPlayer,
			player:  "Host",
			wantErr: ErrPlayerNameTaken,
		},
		{
			name: "room full",
			room: func() *Room {
				r := newLobbyRoom()
				for i := range MaxMarkerID {
					r.Players = append(r.Players, Player{Name: string(rune('A' + i)), MarkerID: i + 1})
				}
				return r
			},
			player:  "Overflow",
			wantErr: ErrRoomFull,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			room := tt.room()
			err := room.AddPlayer(tt.player)
			if err != tt.wantErr {
				t.Errorf("AddPlayer() error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr == nil {
				last := room.Players[len(room.Players)-1]
				if last.Name != tt.player {
					t.Errorf("last player name = %q, want %q", last.Name, tt.player)
				}
				if last.MarkerID != tt.wantMarker {
					t.Errorf("assigned marker = %d, want %d", last.MarkerID, tt.wantMarker)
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
