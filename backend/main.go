package main

import (
	"log"
	"net/http"
	"os"

	"github.com/driegor/whoami/backend/internal/game"
	gamehttp "github.com/driegor/whoami/backend/internal/platform/http"
	"github.com/driegor/whoami/backend/internal/platform/memory"
	gamews "github.com/driegor/whoami/backend/internal/platform/ws"
)

func main() {
	addr := os.Getenv("PORT")
	if addr == "" {
		addr = ":8080"
	} else {
		addr = ":" + addr
	}

	roomStore := memory.NewRoomStore()
	gameSvc := game.NewService(roomStore)
	httpHandler := gamehttp.NewHandler(gameSvc)
	wsHandler := gamews.NewHandler(gameSvc)

	mux := http.NewServeMux()
	httpHandler.Register(mux)
	wsHandler.Register(mux)

	log.Printf("backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
