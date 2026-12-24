package main

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Shiva9361/GameServer/games/battleship"
	"github.com/Shiva9361/GameServer/games/checkers"
	"github.com/Shiva9361/GameServer/games/chess"
	"github.com/Shiva9361/GameServer/games/connect4"
	"github.com/Shiva9361/GameServer/games/dotsboxes"
	"github.com/Shiva9361/GameServer/games/gems"
	"github.com/Shiva9361/GameServer/games/lucky"
	"github.com/Shiva9361/GameServer/games/ludo"
	"github.com/Shiva9361/GameServer/games/realms"
	"github.com/Shiva9361/GameServer/games/reversi"
	"github.com/Shiva9361/GameServer/games/snakes"
	"github.com/Shiva9361/GameServer/games/temple"
	"github.com/Shiva9361/GameServer/games/tilework"
	"github.com/Shiva9361/GameServer/games/uno"
	"github.com/Shiva9361/GameServer/gameserver"
)

// Only what the browser needs goes into the binary. A font has to be listed here before the css can use it
//
//go:embed web/*.html web/*.js web/*.css web/*.svg web/*.png web/*.webmanifest
//go:embed web/fonts/Baloo2-Medium.ttf web/fonts/Baloo2-SemiBold.ttf
//go:embed web/fonts/Inter_18pt-Regular.ttf web/fonts/Inter_18pt-Medium.ttf web/fonts/Inter_18pt-SemiBold.ttf
//go:embed games/*/web
var WebFS embed.FS

func registerGames(server *gameserver.Server) {
	server.RegisterGame(ludo.Metadata, func() gameserver.Game { return ludo.NewGame() })
	server.RegisterGame(uno.Metadata, func() gameserver.Game { return uno.NewGame() })
	server.RegisterGame(chess.Metadata, func() gameserver.Game { return chess.NewGame() })
	server.RegisterGame(snakes.Metadata, func() gameserver.Game { return snakes.NewGame() })
	server.RegisterGame(battleship.Metadata, func() gameserver.Game { return battleship.NewGame() })
	server.RegisterGame(lucky.Metadata, func() gameserver.Game { return lucky.NewGame() })
	server.RegisterGame(tilework.Metadata, func() gameserver.Game { return tilework.NewGame() })
	server.RegisterGame(realms.Metadata, func() gameserver.Game { return realms.NewGame() })
	server.RegisterGame(connect4.Metadata, func() gameserver.Game { return connect4.NewGame() })
	server.RegisterGame(checkers.Metadata, func() gameserver.Game { return checkers.NewGame() })
	server.RegisterGame(reversi.Metadata, func() gameserver.Game { return reversi.NewGame() })
	server.RegisterGame(gems.Metadata, func() gameserver.Game { return gems.NewGame() })
	server.RegisterGame(temple.Metadata, func() gameserver.Game { return temple.NewGame() })
	server.RegisterGame(dotsboxes.Metadata, func() gameserver.Game { return dotsboxes.NewGame() })
}

// newHandler puts the api, the sockets and the web files on one mux
func newHandler(server *gameserver.Server) (http.Handler, error) {
	mux := http.NewServeMux()

	server.RegisterRoutes(mux)

	web, err := fs.Sub(WebFS, "web")
	if err != nil {
		return nil, err
	}
	games, err := fs.Sub(WebFS, "games")
	if err != nil {
		return nil, err
	}

	webFiles, err := staticFiles(web)
	if err != nil {
		return nil, err
	}
	gameFiles, err := staticFiles(games)
	if err != nil {
		return nil, err
	}

	mux.Handle("/", webFiles)
	mux.Handle("/games/", http.StripPrefix("/games", gameFiles))

	return mux, nil
}

// staticFiles serves embedded files. Those have no modification time, so without an etag a browser
// would download everything again on every visit, or worse keep an old version after a deploy
func staticFiles(files fs.FS) (http.Handler, error) {
	etags := map[string]string{}
	err := fs.WalkDir(files, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		data, err := fs.ReadFile(files, path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		etags["/"+path] = `"` + hex.EncodeToString(sum[:8]) + `"`
		return nil
	})
	if err != nil {
		return nil, err
	}

	server := http.FileServer(http.FS(files))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if path == "/" {
			path = "/index.html"
		}
		etag, exists := etags[path]
		if !exists {
			http.NotFound(w, r) // also keeps directory listings private
			return
		}
		w.Header().Set("ETag", etag)
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if strings.HasSuffix(path, ".webmanifest") {
			w.Header().Set("Content-Type", "application/manifest+json") // not known to every system
		}
		if strings.HasPrefix(path, "/fonts/") {
			w.Header().Set("Cache-Control", "public, max-age=604800")
		} else {
			w.Header().Set("Cache-Control", "no-cache") // always ask, the answer is usually a 304
		}
		server.ServeHTTP(w, r)
	}), nil
}

func main() {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	// the image has no curl, so the binary checks itself
	if len(os.Args) > 1 && os.Args[1] == "healthcheck" {
		client := http.Client{Timeout: 3 * time.Second}
		response, err := client.Get("http://127.0.0.1:" + port + "/healthz")
		if err != nil || response.StatusCode != http.StatusOK {
			os.Exit(1)
		}
		return
	}

	server := gameserver.NewServer()
	registerGames(server)

	handler, err := newHandler(server)
	if err != nil {
		log.Fatal(err)
	}

	httpServer := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second, // websockets set their own deadlines once upgraded
		IdleTimeout:       2 * time.Minute,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	stopped := make(chan struct{})
	go func() {
		defer close(stopped)
		<-ctx.Done()
		log.Println("Shutting down")

		timeout, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		httpServer.Shutdown(timeout)
		server.Shutdown()
	}()

	log.Println("Listening on :" + port)
	if err := httpServer.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	<-stopped
}
