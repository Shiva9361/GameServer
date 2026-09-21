package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

	"github.com/Shiva9361/GameServer/games/chess"
	"github.com/Shiva9361/GameServer/games/connect4"
	"github.com/Shiva9361/GameServer/games/ludo"
	"github.com/Shiva9361/GameServer/games/uno"
	"github.com/Shiva9361/GameServer/gameserver"
)

//go:embed web/* games/*
var WebFS embed.FS

func main() {
	server := gameserver.NewServer()
	server.Games = make(map[string]gameserver.GameDetails)

	server.RegisterGame(
		ludo.Metadata,
		func() gameserver.Game {
			return ludo.NewGame()
		})

	server.RegisterGame(
		connect4.Metadata,
		func() gameserver.Game {
			return connect4.NewGame()
		})

	server.RegisterGame(
		uno.Metadata,
		func() gameserver.Game {
			return uno.NewGame()
		})

	server.RegisterGame(
		chess.Metadata,
		func() gameserver.Game {
			return chess.NewGame()
		})

	mux := http.NewServeMux()

	server.RegisterRoutes(mux)

	// Static frontend
	web, err := fs.Sub(WebFS, "web")
	if err != nil {
		log.Fatal(err)
	}

	games, err := fs.Sub(WebFS, "games")
	if err != nil {
		log.Fatal(err)
	}

	mux.Handle("/", http.FileServer(http.FS(web)))
	mux.Handle("/games/", http.StripPrefix("/games/", http.FileServer(http.FS(games)))) // Games is relative so strip is needed

	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080" // have other stuff running on 8080 so 8070 it is
	}

	log.Println("Listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}
