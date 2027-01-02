package main

import (
	"log"
	"net/http"
	"os"

	gamehttp "github.com/driegor/whoami/backend/internal/platform/http"
	"github.com/driegor/whoami/backend/internal/platform/memory"
	"github.com/driegor/whoami/backend/internal/game"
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
	handler := gamehttp.NewHandler(gameSvc)

	mux := http.NewServeMux()
	handler.Register(mux)

	log.Printf("backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
