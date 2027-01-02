package game

import "testing"

type mockRepo struct {
	rooms map[string]*Room
}

func newMockRepo() *mockRepo {
	return &mockRepo{rooms: make(map[string]*Room)}
}

func (m *mockRepo) Save(room *Room) error {
	m.rooms[room.Code] = room
	return nil
}

func (m *mockRepo) FindByCode(code string) (*Room, error) {
	room, ok := m.rooms[code]
	if !ok {
		return nil, ErrRoomNotFound
	}
	return room, nil
}

func TestCreateRoom(t *testing.T) {
	tests := []struct {
		name     string
		host     string
		category Category
		wantErr  error
	}{
		{
			name:     "valid room",
			host:     "Alice",
			category: CategoryDemo,
			wantErr:  nil,
		},
		{
			name:     "invalid category",
			host:     "Alice",
			category: "invalid",
			wantErr:  ErrInvalidCategory,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(newMockRepo())
			room, err := svc.CreateRoom(tt.host, tt.category)

			if err != tt.wantErr {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}

			if tt.wantErr != nil {
				return
			}

			if room.Host != tt.host {
				t.Errorf("host = %q, want %q", room.Host, tt.host)
			}
			if room.Category != tt.category {
				t.Errorf("category = %q, want %q", room.Category, tt.category)
			}
			if room.State != StateLobby {
				t.Errorf("state = %q, want %q", room.State, StateLobby)
			}
			if len(room.Code) != codeLength {
				t.Errorf("code length = %d, want %d", len(room.Code), codeLength)
			}
			if len(room.Players) != 0 {
				t.Errorf("players = %v, want empty (host joins via WebSocket)", room.Players)
			}
		})
	}
}

func TestGetRoom(t *testing.T) {
	svc := NewService(newMockRepo())
	room, _ := svc.CreateRoom("Alice", CategoryDemo)

	found, err := svc.GetRoom(room.Code)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if found.Code != room.Code {
		t.Errorf("code = %q, want %q", found.Code, room.Code)
	}

	_, err = svc.GetRoom("NOCODE")
	if err != ErrRoomNotFound {
		t.Errorf("err = %v, want %v", err, ErrRoomNotFound)
	}
}

func TestJoinRoom(t *testing.T) {
	tests := []struct {
		name    string
		player  string
		marker  int
		wantErr error
	}{
		{
			name:   "host joins",
			player: "Alice",
			marker: 1,
		},
		{
			name:   "second player joins",
			player: "Bob",
			marker: 2,
		},
		{
			name:    "invalid marker",
			player:  "Bob",
			marker:  0,
			wantErr: ErrInvalidMarker,
		},
		{
			name:    "room not found",
			player:  "Bob",
			marker:  2,
			wantErr: ErrRoomNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := NewService(newMockRepo())
			room, _ := svc.CreateRoom("Alice", CategoryDemo)

			code := room.Code
			if tt.wantErr == ErrRoomNotFound {
				code = "NOCODE"
			}

			joined, err := svc.JoinRoom(code, tt.player, tt.marker)
			if err != tt.wantErr {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if len(joined.Players) != 1 {
				t.Errorf("player count = %d, want 1", len(joined.Players))
			}
		})
	}
}
