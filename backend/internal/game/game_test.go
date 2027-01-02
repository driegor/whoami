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

func TestStartGame(t *testing.T) {
	room := newLobbyRoom()
	room.Host = "Alice"
	room.AddPlayer("Alice")
	room.AddPlayer("Bob")

	if err := room.StartGame("Bob"); err != ErrNotHost {
		t.Errorf("non-host start: err = %v, want %v", err, ErrNotHost)
	}

	if err := room.StartGame("Alice"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if room.State != StatePlaying {
		t.Errorf("state = %q, want %q", room.State, StatePlaying)
	}

	if err := room.StartGame("Alice"); err != ErrRoomNotInLobby {
		t.Errorf("double start: err = %v, want %v", err, ErrRoomNotInLobby)
	}
}

func TestStartGameNotEnoughPlayers(t *testing.T) {
	room := newLobbyRoom()
	room.Host = "Alice"
	room.AddPlayer("Alice")

	if err := room.StartGame("Alice"); err != ErrNotEnoughPlayers {
		t.Errorf("err = %v, want %v", err, ErrNotEnoughPlayers)
	}
}

func TestRemovePlayer(t *testing.T) {
	room := newLobbyRoom()
	room.AddPlayer("Alice")
	room.AddPlayer("Bob")
	room.AddPlayer("Charlie")

	room.RemovePlayer("Bob")
	if len(room.Players) != 2 {
		t.Fatalf("player count = %d, want 2", len(room.Players))
	}
	for _, p := range room.Players {
		if p.Name == "Bob" {
			t.Error("Bob should have been removed")
		}
	}

	room.RemovePlayer("Nobody")
	if len(room.Players) != 2 {
		t.Error("removing non-existent player should be no-op")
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
