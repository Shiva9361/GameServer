package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/Shiva9361/GameServer/gameserver"
	"github.com/Shiva9361/GameServer/internal/gametest"
)

var soak = flag.Duration("soak", 0, "how long TestSoak keeps playing, it is skipped without this")

func startServer(t *testing.T, change func(*gameserver.Config)) (*gameserver.Server, string) {
	t.Helper()
	server := gameserver.NewServer()
	registerGames(server)
	if change != nil {
		change(&server.Config)
	}
	handler, err := newHandler(server)
	if err != nil {
		t.Fatal(err)
	}
	web := httptest.NewServer(handler)
	t.Cleanup(func() {
		server.Shutdown()
		web.Close()
	})
	return server, web.URL
}

func post(url, body string, into any) error {
	response, err := http.Post(url, "application/json", strings.NewReader(body))
	if err != nil {
		return err
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(response.Body)
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("%d %s", response.StatusCode, data)
	}
	return json.Unmarshal(data, into)
}

type message struct {
	Type    string          `json:"type"`
	View    json.RawMessage `json:"view"`
	Players []struct {
		Nickname  string `json:"nickname"`
		Ready     bool   `json:"ready"`
		Connected bool   `json:"connected"`
		Left      bool   `json:"left"`
	} `json:"players"`
}

// bot plays one seat over a real connection until the game is over and returns the winner
type bot struct {
	base, game, nickname string
	room                 gameserver.RoomID
	id                   gameserver.PlayerID
	host                 bool
	seats                int
	rng                  *rand.Rand
	dropChance           float64 // to lose the connection after a message
	quitChance           float64 // to leave for good
}

var errQuit = errors.New("the bot left")

func (b *bot) dial(ctx context.Context) (*websocket.Conn, error) {
	address := fmt.Sprintf("ws%s/ws?room=%s&player=%s", strings.TrimPrefix(b.base, "http"), b.room, b.id)
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, address, nil)
	if err == nil {
		context.AfterFunc(ctx, func() { conn.Close() }) // do not wait for a bot that failed
	}
	return conn, err
}

func (b *bot) play(ctx context.Context) (string, error) {
	conn, err := b.dial(ctx)
	if err != nil {
		return "", err
	}
	defer func() { conn.Close() }()

	started, placed := false, false
	var presence []byte
	for {
		conn.SetReadDeadline(time.Now().Add(20 * time.Second))
		var m message
		if err := conn.ReadJSON(&m); err != nil {
			return "", fmt.Errorf("%s in %s: %w, last seen: %s", b.nickname, b.game, err, presence)
		}

		switch m.Type {
		case "presence":
			presence, _ = json.Marshal(m.Players)
		case "lobby":
			ready := 0
			for _, player := range m.Players {
				if player.Ready {
					ready++
				}
			}
			if b.host && !started && ready == b.seats {
				started = true
				if err := conn.WriteJSON(gameserver.Command{Type: "start"}); err != nil {
					return "", err
				}
			}
		case "error":
			// after a reconnect a move can be sent twice, once for each view. Nothing else may be refused
			if b.dropChance == 0 {
				return "", fmt.Errorf("%s in %s: refused: %s", b.nickname, b.game, m.View)
			}
		case "start", "game", "game-over":
			var state struct {
				GameOver bool   `json:"gameOver"`
				Winner   string `json:"winner"`
			}
			if err := json.Unmarshal(m.View, &state); err != nil {
				return "", err
			}
			if state.GameOver != (m.Type == "game-over") {
				return "", fmt.Errorf("%s: message %s with gameOver=%v", b.game, m.Type, state.GameOver)
			}
			if state.GameOver {
				return state.Winner, nil
			}

			if b.rng.Float64() < b.quitChance {
				conn.WriteJSON(gameserver.Command{Type: "leave"})
				// closing with unread messages resets the connection, which can lose the command. A browser does not do that
				for err == nil {
					_, _, err = conn.ReadMessage()
				}
				if !websocket.IsCloseError(err, gameserver.CloseRoomGone) {
					return "", fmt.Errorf("%s in %s: left, but the server said %w", b.nickname, b.game, err)
				}
				return "", errQuit
			}
			if b.rng.Float64() < b.dropChance {
				conn.Close()
				if conn, err = b.dial(ctx); err != nil {
					return "", err
				}
				placed = false
				continue
			}
			if command := gametest.Next(b.game, m.View, b.nickname, b.rng); command != nil {
				// both fleets are placed at the same time, so a view from before our own can still arrive
				if command.Type == "place" && b.game == "battleship" {
					if placed {
						continue
					}
					placed = true
				}
				if err := conn.WriteJSON(command); err != nil {
					return "", err
				}
			}
		}
	}
}

// match plays a whole game and checks that everybody saw the same winner
func match(base, game string, seats int, seed int64, dropChance, quitChance float64) error {
	bots := make([]*bot, seats)
	for i := range bots {
		b := &bot{
			base: base, game: game, nickname: fmt.Sprint("bot ", i), host: i == 0, seats: seats,
			rng: rand.New(rand.NewSource(seed*100 + int64(i))), dropChance: dropChance, quitChance: quitChance,
		}
		var entry struct {
			RoomID   gameserver.RoomID   `json:"roomID"`
			PlayerID gameserver.PlayerID `json:"playerID"`
		}
		path, body := "/api/rooms", fmt.Sprintf(`{"game":%q}`, game)
		if i > 0 {
			path, body = "/api/rooms/"+string(bots[0].room), ""
		}
		if err := post(fmt.Sprintf("%s%s?nickname=bot%%20%d", base, path, i), body, &entry); err != nil {
			return err
		}
		b.room, b.id = entry.RoomID, entry.PlayerID
		bots[i] = b
	}

	winners := make([]string, seats)
	failures := make([]error, seats)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	var failure atomic.Pointer[error]
	var wg sync.WaitGroup
	for i, b := range bots {
		wg.Go(func() {
			winners[i], failures[i] = b.play(ctx)
			if err := failures[i]; err != nil && !errors.Is(err, errQuit) {
				failure.CompareAndSwap(nil, &err)
				stop()
			}
		})
	}
	wg.Wait()
	if err := failure.Load(); err != nil {
		return *err
	}

	var winner *string
	for i := range bots {
		if errors.Is(failures[i], errQuit) {
			continue
		}
		if winner != nil && *winner != winners[i] {
			return fmt.Errorf("%s: two winners, %q and %q", game, *winner, winners[i])
		}
		winner = &winners[i]
	}
	return nil
}

func gameList(t *testing.T, base string) []gameserver.GameMetadata {
	t.Helper()
	response, err := http.Get(base + "/api/games")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var games []gameserver.GameMetadata
	if err := json.NewDecoder(response.Body).Decode(&games); err != nil {
		t.Fatal(err)
	}
	return games
}

func TestEveryGameOverTheNetwork(t *testing.T) {
	_, base := startServer(t, nil)
	games := gameList(t, base)
	if len(games) != 14 {
		t.Fatalf("expected 14 games, got %d", len(games))
	}
	for _, game := range games {
		for _, seats := range []int{game.MinPlayers, game.MaxPlayers} {
			for name, chances := range map[string][2]float64{"steady": {}, "flaky": {0.05, 0}, "quitters": {0.02, 0.01}} {
				t.Run(fmt.Sprintf("%s/%d/%s", game.ID, seats, name), func(t *testing.T) {
					t.Parallel()
					if err := match(base, game.ID, seats, int64(seats), chances[0], chances[1]); err != nil {
						t.Error(err)
					}
				})
			}
		}
	}
}

// TestSoak keeps many rooms busy at once, run it with -race and -soak 45s
func TestSoak(t *testing.T) {
	if *soak == 0 {
		t.Skip("no -soak given")
	}
	server, base := startServer(t, func(c *gameserver.Config) {
		c.FinishedRoomTTL = 300 * time.Millisecond
		c.ReconnectGrace = 2 * time.Second
	})
	games := gameList(t, base)
	end := time.Now().Add(*soak)

	var played, seed atomic.Int64
	var wg sync.WaitGroup
	for range 24 {
		wg.Go(func() {
			for time.Now().Before(end) && !t.Failed() {
				n := seed.Add(1)
				game := games[n%int64(len(games))]
				seats := game.MinPlayers + int(n/9)%(game.MaxPlayers-game.MinPlayers+1)
				if err := match(base, game.ID, seats, n, 0.03, 0.003); err != nil {
					t.Errorf("match %d: %v", n, err)
				}
				played.Add(1)
			}
		})
	}
	wg.Wait()
	t.Logf("%d games played", played.Load())

	deadline := time.Now().Add(10 * time.Second)
	for server.Manager.Count() > 0 {
		if time.Now().After(deadline) {
			t.Fatalf("%d rooms were never removed", server.Manager.Count())
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestStaticFiles(t *testing.T) {
	_, base := startServer(t, nil)
	get := func(path, etag string) *http.Response {
		request, _ := http.NewRequest("GET", base+path, nil)
		request.Header.Set("If-None-Match", etag)
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		return response
	}

	paths := map[string]int{
		"/": 200, "/main.js": 200, "/main.css": 200, "/icon.svg": 200, "/app.webmanifest": 200, "/icon-192.png": 200, "/icon-512.png": 200, "/icon-maskable.png": 200, "/healthz": 200, "/fonts/Inter_18pt-Regular.ttf": 200,
		// neither the source nor a listing is for visitors
		"/games/chess/game.go": 404, "/games/": 404, "/games/chess/web/": 404, "/fonts/": 404, "/nope": 404, "/main.go": 404, "/.env": 404,
	}
	for _, game := range gameList(t, base) {
		for _, file := range []string{"game.js", "styles.css", "cover.svg"} {
			paths["/games/"+game.ID+"/web/"+file] = 200
		}
	}
	for path, status := range paths {
		if got := get(path, "").StatusCode; got != status {
			t.Errorf("%s: expected %d, got %d", path, status, got)
		}
	}

	etag := get("/main.js", "").Header.Get("ETag")
	if etag == "" || get("/main.js", etag).StatusCode != http.StatusNotModified {
		t.Error("an unchanged file should not be sent again")
	}
}
