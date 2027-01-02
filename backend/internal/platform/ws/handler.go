package ws

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/driegor/whoami/backend/internal/game"
	"nhooyr.io/websocket"
	"nhooyr.io/websocket/wsjson"
)

type Handler struct {
	game *game.Service
	hub  *Hub
}

func NewHandler(game *game.Service) *Handler {
	return &Handler{
		game: game,
		hub:  newHub(),
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /ws", h.HandleWS)
}

type incomingMessage struct {
	Type       string `json:"type"`
	RoomCode   string `json:"room_code"`
	PlayerName string `json:"player_name"`
}

type outgoingMessage struct {
	Type     string        `json:"type"`
	RoomCode string        `json:"room_code,omitempty"`
	Players  []game.Player `json:"players,omitempty"`
	State    game.State    `json:"state,omitempty"`
	Message  string        `json:"message,omitempty"`
}

func (h *Handler) HandleWS(w http.ResponseWriter, r *http.Request) {
	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{
		InsecureSkipVerify: true,
	})
	if err != nil {
		log.Printf("ws accept error: %v", err)
		return
	}

	client := &client{conn: conn}
	defer func() {
		if client.roomCode != "" {
			h.hub.remove(client.roomCode, conn)
			room, err := h.game.RemovePlayer(client.roomCode, client.playerName)
			if err == nil {
				h.hub.broadcast(client.roomCode, outgoingMessage{
					Type:     "player_list",
					RoomCode: client.roomCode,
					Players:  room.Players,
				})
			}
		}
		conn.Close(websocket.StatusNormalClosure, "")
	}()

	ctx := r.Context()

	for {
		var msg incomingMessage
		if err := wsjson.Read(ctx, conn, &msg); err != nil {
			return
		}

		switch msg.Type {
		case "join_room":
			h.handleJoin(ctx, client, msg)
		case "start_game":
			h.handleStartGame(ctx, client, msg)
		default:
			writeWSError(ctx, conn, "unknown message type")
		}
	}
}

func (h *Handler) handleJoin(ctx context.Context, c *client, msg incomingMessage) {
	room, err := h.game.JoinRoom(msg.RoomCode, msg.PlayerName)
	if err != nil {
		writeWSError(ctx, c.conn, err.Error())
		return
	}

	c.roomCode = msg.RoomCode
	c.playerName = msg.PlayerName
	h.hub.add(msg.RoomCode, c.conn)

	h.hub.broadcast(msg.RoomCode, outgoingMessage{
		Type:     "player_list",
		RoomCode: msg.RoomCode,
		Players:  room.Players,
	})
}

func (h *Handler) handleStartGame(ctx context.Context, c *client, msg incomingMessage) {
	room, err := h.game.StartGame(c.roomCode, c.playerName)
	if err != nil {
		writeWSError(ctx, c.conn, err.Error())
		return
	}

	h.hub.broadcast(c.roomCode, outgoingMessage{
		Type:     "game_started",
		RoomCode: c.roomCode,
		State:    room.State,
		Players:  room.Players,
	})
}

func writeWSError(ctx context.Context, conn *websocket.Conn, msg string) {
	resp := outgoingMessage{Type: "error", Message: msg}
	wsjson.Write(ctx, conn, resp)
}

type client struct {
	conn       *websocket.Conn
	roomCode   string
	playerName string
}

type Hub struct {
	mu    sync.RWMutex
	rooms map[string]map[*websocket.Conn]struct{}
}

func newHub() *Hub {
	return &Hub{rooms: make(map[string]map[*websocket.Conn]struct{})}
}

func (h *Hub) add(roomCode string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.rooms[roomCode] == nil {
		h.rooms[roomCode] = make(map[*websocket.Conn]struct{})
	}
	h.rooms[roomCode][conn] = struct{}{}
}

func (h *Hub) remove(roomCode string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.rooms[roomCode], conn)
	if len(h.rooms[roomCode]) == 0 {
		delete(h.rooms, roomCode)
	}
}

func (h *Hub) broadcast(roomCode string, msg outgoingMessage) {
	h.mu.RLock()
	conns := make([]*websocket.Conn, 0, len(h.rooms[roomCode]))
	for c := range h.rooms[roomCode] {
		conns = append(conns, c)
	}
	h.mu.RUnlock()

	data, err := json.Marshal(msg)
	if err != nil {
		return
	}

	for _, c := range conns {
		c.Write(context.Background(), websocket.MessageText, data)
	}
}
