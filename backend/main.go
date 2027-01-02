package main

import (
	"log"
	"net/http"
	"os"
	"time"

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

	go func() {
		for {
			time.Sleep(5 * time.Minute)
			if n := gameSvc.CleanupInactive(30 * time.Minute); n > 0 {
				log.Printf("cleaned up %d inactive rooms", n)
			}
		}
	}()

	log.Printf("backend listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
