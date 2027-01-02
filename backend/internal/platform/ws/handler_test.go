package ws

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/driegor/whoami/backend/internal/game"
	"github.com/driegor/whoami/backend/internal/platform/memory"
	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

func setupServer(t *testing.T) (*httptest.Server, *game.Service) {
	t.Helper()
	store := memory.NewRoomStore()
	svc := game.NewService(store)
	h := NewHandler(svc)
	mux := http.NewServeMux()
	h.Register(mux)
	return httptest.NewServer(mux), svc
}

func dial(t *testing.T, srv *httptest.Server) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(ctx, srv.URL+"/ws", nil)
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	return conn
}

func TestJoinRoom(t *testing.T) {
	srv, svc := setupServer(t)
	defer srv.Close()

	room, err := svc.CreateRoom("Alice", game.CategoryDemo)
	if err != nil {
		t.Fatalf("create room: %v", err)
	}

	conn := dial(t, srv)
	defer conn.Close(websocket.StatusNormalClosure, "")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wsjson.Write(ctx, conn, incomingMessage{
		Type:       "join_room",
		RoomCode:   room.Code,
		PlayerName: "Alice",
		MarkerID:   1,
	})

	var resp outgoingMessage
	if err := wsjson.Read(ctx, conn, &resp); err != nil {
		t.Fatalf("read: %v", err)
	}

	if resp.Type != "player_list" {
		t.Errorf("type = %q, want player_list", resp.Type)
	}
	if len(resp.Players) != 1 {
		t.Fatalf("players = %d, want 1", len(resp.Players))
	}
	if resp.Players[0].Name != "Alice" || resp.Players[0].MarkerID != 1 {
		t.Errorf("player = %+v, want Alice/1", resp.Players[0])
	}
}

func TestJoinRoomBroadcast(t *testing.T) {
	srv, svc := setupServer(t)
	defer srv.Close()

	room, _ := svc.CreateRoom("Alice", game.CategoryDemo)

	conn1 := dial(t, srv)
	defer conn1.Close(websocket.StatusNormalClosure, "")
	conn2 := dial(t, srv)
	defer conn2.Close(websocket.StatusNormalClosure, "")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wsjson.Write(ctx, conn1, incomingMessage{
		Type:       "join_room",
		RoomCode:   room.Code,
		PlayerName: "Alice",
		MarkerID:   1,
	})

	var resp1 outgoingMessage
	wsjson.Read(ctx, conn1, &resp1)

	wsjson.Write(ctx, conn2, incomingMessage{
		Type:       "join_room",
		RoomCode:   room.Code,
		PlayerName: "Bob",
		MarkerID:   2,
	})

	// conn1 should receive broadcast with 2 players
	var broadcast outgoingMessage
	if err := wsjson.Read(ctx, conn1, &broadcast); err != nil {
		t.Fatalf("read broadcast: %v", err)
	}
	if len(broadcast.Players) != 2 {
		t.Errorf("broadcast players = %d, want 2", len(broadcast.Players))
	}

	// conn2 should also receive the player list
	var resp2 outgoingMessage
	if err := wsjson.Read(ctx, conn2, &resp2); err != nil {
		t.Fatalf("read conn2: %v", err)
	}
	if len(resp2.Players) != 2 {
		t.Errorf("conn2 players = %d, want 2", len(resp2.Players))
	}
}

func TestJoinRoomError(t *testing.T) {
	srv, _ := setupServer(t)
	defer srv.Close()

	conn := dial(t, srv)
	defer conn.Close(websocket.StatusNormalClosure, "")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	wsjson.Write(ctx, conn, incomingMessage{
		Type:       "join_room",
		RoomCode:   "NOCODE",
		PlayerName: "Alice",
		MarkerID:   1,
	})

	var resp outgoingMessage
	if err := wsjson.Read(ctx, conn, &resp); err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.Type != "error" {
		t.Errorf("type = %q, want error", resp.Type)
	}
	if resp.Message == "" {
		t.Error("expected error message")
	}
}
