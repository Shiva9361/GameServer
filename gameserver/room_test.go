package gameserver

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// countGame lets anybody count up at any time, it ends at the target. It has no locks, so the race detector
// notices when a room ever calls a game from two goroutines
type countGame struct {
	players []PlayerInfo
	left    map[PlayerID]bool
	count   int
	target  int
	max     int
	over    bool
}

type countView struct {
	Count    int      `json:"count"`
	Me       PlayerID `json:"me"`
	GameOver bool     `json:"gameOver"`
	Padding  string   `json:"padding,omitempty"`
}

func (g *countGame) Init(players []PlayerInfo, rng *rand.Rand) {
	g.players = players
	g.left = map[PlayerID]bool{}
}

func (g *countGame) Handle(id PlayerID, cmd Command) (bool, error) {
	switch cmd.Type {
	case "add":
		g.count++
		g.over = g.count >= g.target
		return g.over, nil
	case "crash":
		panic("a bug in the game")
	}
	return false, errors.New("unknown command")
}

func (g *countGame) Leave(id PlayerID) bool {
	g.left[id] = true
	g.over = len(g.players)-len(g.left) <= 1
	return g.over
}

func (g *countGame) View(id PlayerID) any {
	view := countView{Count: g.count, Me: id, GameOver: g.over}
	if g.target == bigTarget {
		view.Padding = strings.Repeat("x", 64*1024)
	}
	return view
}

func (g *countGame) MinPlayers() int { return 2 }
func (g *countGame) MaxPlayers() int { return g.max }

const bigTarget = 1 << 30

type testServer struct {
	*Server
	t   *testing.T
	url string
}

func newTestServer(t *testing.T, change func(*Config)) *testServer {
	t.Helper()
	s := NewServer()
	s.Config.ReconnectGrace = 5 * time.Second
	if change != nil {
		change(&s.Config)
	}
	register := func(id string, target, max int) {
		s.RegisterGame(GameMetadata{ID: id, Name: strings.ToUpper(id), MinPlayers: 2, MaxPlayers: max}, func() Game {
			return &countGame{target: target, max: max}
		})
	}
	register("count", 1000, 4)
	register("short", 3, 2)
	register("big", bigTarget, 4)

	mux := http.NewServeMux()
	s.RegisterRoutes(mux)
	web := httptest.NewServer(mux)
	t.Cleanup(func() {
		s.Shutdown()
		web.Close()
	})
	return &testServer{Server: s, t: t, url: web.URL}
}

func (s *testServer) request(path string, body string) (int, string) {
	response, err := http.Post(s.url+path, "application/json", bytes.NewBufferString(body))
	if err != nil {
		s.t.Error(err)
		return 0, ""
	}
	defer response.Body.Close()
	data, _ := io.ReadAll(response.Body)
	return response.StatusCode, string(data)
}

func (s *testServer) create(game, nickname string) CreateRoomResponse {
	s.t.Helper()
	status, body := s.request("/api/rooms?nickname="+url.QueryEscape(nickname), fmt.Sprintf(`{"game":%q}`, game))
	if status != http.StatusOK {
		s.t.Fatalf("create: %d %s", status, body)
	}
	var created CreateRoomResponse
	json.Unmarshal([]byte(body), &created)
	return created
}

func (s *testServer) tryJoin(room RoomID, nickname string) (int, JoinRoomResponse, string) {
	status, body := s.request(fmt.Sprintf("/api/rooms/%s?nickname=%s", room, url.QueryEscape(nickname)), "")
	var joined JoinRoomResponse
	json.Unmarshal([]byte(body), &joined)
	return status, joined, body
}

func (s *testServer) join(room RoomID, nickname string) PlayerID {
	s.t.Helper()
	status, joined, body := s.tryJoin(room, nickname)
	if status != http.StatusOK {
		s.t.Fatalf("join: %d %s", status, body)
	}
	return joined.PlayerID
}

// peer is a browser: it reads everything into a channel that is closed when the connection ends
type peer struct {
	t        *testing.T
	conn     *websocket.Conn
	messages chan map[string]any
	code     int // close code, valid once messages is closed
}

func (s *testServer) dial(room RoomID, player PlayerID) *peer {
	s.t.Helper()
	address := fmt.Sprintf("ws%s/ws?room=%s&player=%s", strings.TrimPrefix(s.url, "http"), room, player)
	conn, _, err := websocket.DefaultDialer.Dial(address, nil)
	if err != nil {
		s.t.Fatal(err)
	}
	p := &peer{t: s.t, conn: conn, messages: make(chan map[string]any, 10000)}
	go func() {
		defer close(p.messages)
		for {
			var message map[string]any
			if err := conn.ReadJSON(&message); err != nil {
				var closed *websocket.CloseError
				if errors.As(err, &closed) {
					p.code = closed.Code
				}
				return
			}
			p.messages <- message
		}
	}()
	s.t.Cleanup(func() { conn.Close() })
	return p
}

func (p *peer) send(kind string) {
	p.conn.WriteJSON(map[string]any{"type": kind})
}

const patience = 5 * time.Second

// until skips messages until one matches
func (p *peer) until(what string, match func(map[string]any) bool) map[string]any {
	p.t.Helper()
	timeout := time.After(patience)
	for {
		select {
		case message, open := <-p.messages:
			if !open {
				p.t.Fatalf("connection closed (%d) while waiting for %s", p.code, what)
			}
			if match(message) {
				return message
			}
		case <-timeout:
			p.t.Fatalf("timeout while waiting for %s", what)
		}
	}
}

func (p *peer) untilType(kind string) map[string]any {
	p.t.Helper()
	return p.until(kind, func(m map[string]any) bool { return m["type"] == kind })
}

func (p *peer) untilClosed() int {
	p.t.Helper()
	timeout := time.After(patience)
	for {
		select {
		case _, open := <-p.messages:
			if !open {
				return p.code
			}
		case <-timeout:
			p.t.Fatal("the connection was not closed")
		}
	}
}

// lobby waits for a lobby with these players, "-" in front of a name means not connected
func (p *peer) lobby(host string, players ...string) {
	p.t.Helper()
	want := fmt.Sprint(host, players)
	p.until("lobby "+want, func(m map[string]any) bool {
		if m["type"] != "lobby" {
			return false
		}
		var names []string
		for _, entry := range m["players"].([]any) {
			player := entry.(map[string]any)
			name := player["nickname"].(string)
			if !player["ready"].(bool) {
				name = "-" + name
			}
			names = append(names, name)
		}
		return fmt.Sprint(m["host"], names) == want
	})
}

// presence waits until the named player is in the given state
func (p *peer) presence(nickname string, connected, left bool) map[string]any {
	p.t.Helper()
	var found map[string]any
	p.until(fmt.Sprintf("presence of %s", nickname), func(m map[string]any) bool {
		if m["type"] != "presence" {
			return false
		}
		for _, entry := range m["players"].([]any) {
			player := entry.(map[string]any)
			if player["nickname"] == nickname && player["connected"] == connected && player["left"] == left {
				found = player
				return true
			}
		}
		return false
	})
	return found
}

func view(message map[string]any) map[string]any {
	return message["view"].(map[string]any)
}

// started opens a room, connects everybody and starts the game
func (s *testServer) started(game string, nicknames ...string) (RoomID, []PlayerID, []*peer) {
	s.t.Helper()
	created := s.create(game, nicknames[0])
	ids := []PlayerID{created.PlayerID}
	peers := []*peer{s.dial(created.RoomID, created.PlayerID)}
	for _, nickname := range nicknames[1:] {
		id := s.join(created.RoomID, nickname)
		ids = append(ids, id)
		peers = append(peers, s.dial(created.RoomID, id))
	}
	peers[0].lobby(nicknames[0], nicknames...)
	peers[0].send("start")
	for _, p := range peers {
		p.untilType("start")
	}
	return created.RoomID, ids, peers
}

func eventually(t *testing.T, what string, check func() bool) {
	t.Helper()
	deadline := time.Now().Add(patience)
	for !check() {
		if time.Now().After(deadline) {
			t.Fatalf("never happened: %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestLifecycle(t *testing.T) {
	s := newTestServer(t, func(c *Config) { c.FinishedRoomTTL = 200 * time.Millisecond })
	_, ids, peers := s.started("short", "alice", "bob")

	peers[0].send("nonsense")
	if got := peers[0].untilType("error")["view"]; got != "unknown command" {
		t.Errorf("unexpected error %q", got)
	}

	peers[0].send("add")
	peers[1].send("add")
	peers[0].until("count 2", func(m map[string]any) bool { return m["type"] == "game" && view(m)["count"] == 2.0 })
	peers[0].send("add")

	for i, p := range peers {
		message := p.untilType("game-over")
		if view(message)["me"] != string(ids[i]) {
			t.Error("a player got the view of somebody else")
		}
	}
	peers[1].send("add")
	peers[1].untilType("error")

	for _, p := range peers {
		if code := p.untilClosed(); code != CloseRoomGone {
			t.Errorf("expected the finished room to close with %d, got %d", CloseRoomGone, code)
		}
	}
	eventually(t, "the finished room is removed", func() bool { return s.Manager.Count() == 0 })
}

func TestRefusals(t *testing.T) {
	s := newTestServer(t, nil)
	created := s.create("short", " alice ")
	if created.Nickname != "alice" {
		t.Errorf("the nickname should be trimmed, got %q", created.Nickname)
	}
	if created.Game != "short" {
		t.Errorf("the answer should name the game, got %q", created.Game)
	}
	room := string(created.RoomID)

	tests := []struct {
		name, path, body string
		status           int
	}{
		{"unknown game", "/api/rooms?nickname=x", `{"game":"nope"}`, 400},
		{"bad body", "/api/rooms?nickname=x", `{`, 400},
		{"no nickname", "/api/rooms", `{"game":"short"}`, 400},
		{"blank nickname", "/api/rooms/" + room + "?nickname=%20%20", ``, 400},
		{"long nickname", "/api/rooms/" + room + "?nickname=" + strings.Repeat("x", 19), ``, 400},
		{"control characters", "/api/rooms/" + room + "?nickname=a%00b", ``, 400},
		{"invalid utf-8", "/api/rooms/" + room + "?nickname=%ff", ``, 400},
		{"unknown room", "/api/rooms/NOPE42?nickname=bob", ``, 404},
		{"other game", "/api/rooms/" + room + "?nickname=bob&game=count", ``, 409},
		{"taken nickname", "/api/rooms/" + room + "?nickname=ALICE", ``, 409},
		{"lower case room", "/api/rooms/" + strings.ToLower(room) + "?nickname=" + strings.Repeat("%C3%A9", 18), ``, 200},
		{"full", "/api/rooms/" + room + "?nickname=carol", ``, 409},
	}
	for _, tt := range tests {
		if status, body := s.request(tt.path, tt.body); status != tt.status {
			t.Errorf("%s: expected %d, got %d %s", tt.name, tt.status, status, body)
		}
	}

	other := s.create("count", "alice")
	if status, joined, body := s.tryJoin(other.RoomID, "bob"); status != 200 || joined.Game != "count" {
		t.Errorf("a code alone should be enough to find the game: %d %s", status, body)
	}

	started, _, _ := s.started("count", "alice", "bob")
	if status, _, body := s.tryJoin(started, "carol"); status != 409 || !strings.Contains(body, "started") {
		t.Errorf("joined a running game: %d %s", status, body)
	}
}

func TestStartRules(t *testing.T) {
	s := newTestServer(t, nil)
	created := s.create("count", "alice")
	alice := s.dial(created.RoomID, created.PlayerID)
	alice.lobby("alice", "alice")

	refused := func(p *peer, why string) {
		t.Helper()
		p.send("start")
		if got := p.untilType("error")["view"].(string); !strings.Contains(got, why) {
			t.Errorf("expected %q, got %q", why, got)
		}
	}
	refused(alice, "not enough")
	alice.send("add")
	alice.untilType("error")

	id := s.join(created.RoomID, "bob")
	alice.lobby("alice", "alice", "-bob")
	refused(alice, "connected")

	bob := s.dial(created.RoomID, id)
	alice.lobby("alice", "alice", "bob")
	refused(bob, "host")

	alice.send("start")
	bob.untilType("start")
	refused(alice, "already")
}

func TestBadMessagesDoNotEndTheConnection(t *testing.T) {
	s := newTestServer(t, nil)
	_, _, peers := s.started("count", "alice", "bob")
	for _, text := range []string{"", "{", "[]", `"add"`, `{"type":5}`} {
		peers[0].conn.WriteMessage(websocket.TextMessage, []byte(text))
		peers[0].untilType("error")
	}
	peers[0].send("add")
	peers[1].untilType("game")

	peers[0].conn.WriteMessage(websocket.TextMessage, bytes.Repeat([]byte("x"), maxMessageSize+1))
	peers[0].untilClosed()
	peers[1].presence("alice", false, false)
}

func TestUnknownRoomOrPlayer(t *testing.T) {
	s := newTestServer(t, nil)
	created := s.create("count", "alice")
	if code := s.dial("NOPE42", created.PlayerID).untilClosed(); code != CloseNoRoom {
		t.Errorf("unknown room: %d", code)
	}
	if code := s.dial(created.RoomID, "nobody").untilClosed(); code != CloseNoRoom {
		t.Errorf("unknown player: %d", code)
	}
	response, err := http.Get(s.url + "/ws?room=x&player=y") // not a websocket, used to crash the handler
	if err != nil || response.StatusCode != http.StatusBadRequest {
		t.Errorf("plain request: %v %v", response, err)
	}
}

// The old connection of a player who reconnects ends after the new one is there. That used to close the new one too
func TestReconnectSurvivesTheOldConnection(t *testing.T) {
	s := newTestServer(t, nil)
	room, ids, peers := s.started("count", "alice", "bob")

	current := peers[0]
	for range 25 {
		next := s.dial(room, ids[0])
		next.untilType("game")
		if code := current.untilClosed(); code != CloseReplaced {
			t.Fatalf("the old connection closed with %d", code)
		}
		current.conn.Close()
		current = next
	}
	current.send("add")
	current.until("an answer on the new connection", func(m map[string]any) bool {
		return m["type"] == "game" && view(m)["count"] == 1.0
	})
}

func TestStaleEventsAreIgnored(t *testing.T) {
	config := DefaultConfig()
	r := newRoom("ROOM42", "count", &countGame{target: 10, max: 2}, rand.New(rand.NewSource(1)), config)
	old, current := newClient(nil), newClient(nil)
	r.handleJoin(&player{id: "a", nickname: "alice"})
	r.handleConnect("a", old)
	r.handleConnect("a", current)

	r.handle(disconnectEvent{playerID: "a", client: old})
	r.handle(commandEvent{playerID: "a", client: old, command: Command{Type: CommandLeave}})
	if len(r.players) != 1 || r.players[0].client != current || r.players[0].grace != nil {
		t.Error("an event of the old connection changed the new one")
	}

	// a grace timer that fired just before the player came back
	r.handle(disconnectEvent{playerID: "a", client: current})
	fired := r.players[0].grace
	r.handleConnect("a", newClient(nil))
	r.handle(graceEvent{playerID: "a", timer: fired})
	if len(r.players) != 1 {
		t.Error("a player was removed although they came back in time")
	}
	r.stop(CloseRoomGone, "")
}

func TestReconnectWithinGrace(t *testing.T) {
	s := newTestServer(t, nil)
	room, ids, peers := s.started("count", "alice", "bob")
	peers[1].conn.Close()
	if grace := peers[0].presence("bob", false, false)["graceMs"].(float64); grace <= 0 || grace > 5000 {
		t.Errorf("unexpected grace %v", grace)
	}
	peers[0].send("add")
	peers[0].untilType("game")

	bob := s.dial(room, ids[1])
	if view(bob.untilType("game"))["count"] != 1.0 {
		t.Error("bob should see what happened in the meantime")
	}
	peers[0].presence("bob", true, false)
}

func TestGraceExpires(t *testing.T) {
	s := newTestServer(t, func(c *Config) { c.ReconnectGrace = 100 * time.Millisecond })
	room, ids, peers := s.started("count", "alice", "bob", "carol")

	peers[2].conn.Close()
	peers[0].presence("carol", false, true)
	peers[0].send("add")
	peers[0].untilType("game")

	// carol can come back and watch, but not play
	carol := s.dial(room, ids[2])
	carol.untilType("game")
	carol.send("add")
	carol.untilType("error")

	peers[1].conn.Close()
	if !view(peers[0].untilType("game-over"))["gameOver"].(bool) {
		t.Error("alice is the only one left")
	}

	// bob missed it and still gets to see the result
	s.dial(room, ids[1]).untilType("game-over")
}

func TestLeaveRunningGame(t *testing.T) {
	s := newTestServer(t, nil)
	_, _, peers := s.started("count", "alice", "bob")
	peers[1].send("leave")
	if code := peers[1].untilClosed(); code != CloseRoomGone {
		t.Errorf("closed with %d", code)
	}
	peers[0].untilType("game-over")
	peers[0].send("leave")
	eventually(t, "a room that everybody left is removed", func() bool { return s.Manager.Count() == 0 })
}

func TestLobbyLeaveAndHostHandover(t *testing.T) {
	s := newTestServer(t, nil)
	created := s.create("count", "alice")
	alice := s.dial(created.RoomID, created.PlayerID)
	bob := s.dial(created.RoomID, s.join(created.RoomID, "bob"))
	carol := s.dial(created.RoomID, s.join(created.RoomID, "carol"))
	bob.lobby("alice", "alice", "bob", "carol")

	alice.send("leave")
	alice.untilClosed()
	bob.lobby("bob", "bob", "carol")

	// the seat and the name are free again
	s.dial(created.RoomID, s.join(created.RoomID, "alice"))
	bob.lobby("bob", "bob", "carol", "alice")

	bob.send("start")
	carol.untilType("start")
}

func TestLobbyGrace(t *testing.T) {
	s := newTestServer(t, func(c *Config) { c.ReconnectGrace = 150 * time.Millisecond })
	created := s.create("count", "alice")
	alice := s.dial(created.RoomID, created.PlayerID)
	bob := s.dial(created.RoomID, s.join(created.RoomID, "bob"))
	bob.lobby("alice", "alice", "bob")

	alice.conn.Close()
	bob.lobby("alice", "-alice", "bob")
	bob.lobby("bob", "bob")

	s.join(created.RoomID, "ghost") // never connects
	bob.lobby("bob", "bob", "-ghost")
	bob.lobby("bob", "bob")

	bob.conn.Close()
	eventually(t, "the empty room is removed", func() bool { return s.Manager.Count() == 0 })
}

func TestJoinRaceForTheLastSeat(t *testing.T) {
	s := newTestServer(t, nil)
	for range 20 {
		created := s.create("count", "host")
		var joined, full atomic.Int32
		var wg sync.WaitGroup
		for i := range 12 {
			wg.Go(func() {
				switch status, _, _ := s.tryJoin(created.RoomID, fmt.Sprint("guest", i)); status {
				case http.StatusOK:
					joined.Add(1)
				case http.StatusConflict:
					full.Add(1)
				}
			})
		}
		wg.Wait()
		if joined.Load() != 3 || full.Load() != 9 {
			t.Fatalf("3 seats were free, %d joined and %d were refused", joined.Load(), full.Load())
		}
	}
}

func TestSameNicknameRace(t *testing.T) {
	s := newTestServer(t, nil)
	created := s.create("count", "host")
	var joined atomic.Int32
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if status, _, _ := s.tryJoin(created.RoomID, "twin"); status == http.StatusOK {
				joined.Add(1)
			}
		})
	}
	wg.Wait()
	if joined.Load() != 1 {
		t.Errorf("%d players share a nickname", joined.Load())
	}
}

// Whoever gets a seat while the host presses start has to be in the game
func TestJoinRacesStart(t *testing.T) {
	s := newTestServer(t, nil)
	for range 20 {
		created := s.create("count", "alice")
		alice := s.dial(created.RoomID, created.PlayerID)
		s.dial(created.RoomID, s.join(created.RoomID, "bob"))
		alice.lobby("alice", "alice", "bob")

		var wg sync.WaitGroup
		wg.Go(func() { alice.send("start") })
		wg.Go(func() {
			status, joined, _ := s.tryJoin(created.RoomID, "carol")
			if status == http.StatusConflict {
				return
			}
			s.dial(created.RoomID, joined.PlayerID).until("lobby or start", func(m map[string]any) bool {
				return m["type"] == "lobby" || m["type"] == "start"
			})
		})
		wg.Wait()
	}
}

func TestSimultaneousCommands(t *testing.T) {
	s := newTestServer(t, nil)
	_, _, peers := s.started("count", "a", "b", "c", "d")
	var wg sync.WaitGroup
	// 200 messages for each player, less than fit in the queue, so nobody is dropped for reading slowly
	for _, p := range peers {
		wg.Go(func() {
			for range 50 {
				p.send("add")
				p.untilType("game")
			}
		})
	}
	wg.Wait()
	for _, p := range peers {
		// everybody sees the counter go up in order, and all 200 commands count
		p.send("nonsense")
		p.untilType("error")
	}
	peers[0].send("add")
	peers[1].until("201", func(m map[string]any) bool { return m["type"] == "game" && view(m)["count"] == 201.0 })
}

func TestMessagesArriveInOrder(t *testing.T) {
	s := newTestServer(t, nil)
	_, _, peers := s.started("count", "alice", "bob")
	go func() {
		for range 200 {
			peers[0].send("add")
			time.Sleep(100 * time.Microsecond)
		}
	}()
	last := 0.0
	for last < 200 {
		count := view(peers[1].untilType("game"))["count"].(float64)
		if count != last+1 {
			t.Fatalf("got %v after %v", count, last)
		}
		last = count
	}
}

// silent connects without ever reading, so it neither takes messages nor answers pings
func (s *testServer) silent(room RoomID, player PlayerID) {
	s.t.Helper()
	address := fmt.Sprintf("ws%s/ws?room=%s&player=%s", strings.TrimPrefix(s.url, "http"), room, player)
	conn, _, err := websocket.DefaultDialer.Dial(address, nil)
	if err != nil {
		s.t.Fatal(err)
	}
	s.t.Cleanup(func() { conn.Close() })
}

// A client that stops reading must not hold up the others
func TestSlowClient(t *testing.T) {
	s := newTestServer(t, func(c *Config) { c.WriteWait = 500 * time.Millisecond })
	created := s.create("big", "alice")
	alice := s.dial(created.RoomID, created.PlayerID)
	s.silent(created.RoomID, s.join(created.RoomID, "sleepy"))
	alice.lobby("alice", "alice", "sleepy")
	alice.send("start")
	alice.untilType("start")

	dropped := false
	for i := range 400 { // 64 KB each, more than the socket buffers hold
		sent := time.Now()
		alice.send("add")
		alice.until("game", func(m map[string]any) bool {
			dropped = dropped || m["type"] == "presence" && strings.Contains(fmt.Sprint(m), "connected:false")
			return m["type"] == "game"
		})
		if waited := time.Since(sent); waited > 2*time.Second {
			t.Fatalf("move %d took %v", i, waited)
		}
	}
	if !dropped {
		alice.presence("sleepy", false, false)
	}
}

func TestDeadConnectionIsNoticed(t *testing.T) {
	s := newTestServer(t, func(c *Config) { c.PongWait = 300 * time.Millisecond })
	created := s.create("count", "alice")
	alice := s.dial(created.RoomID, created.PlayerID)
	s.silent(created.RoomID, s.join(created.RoomID, "bob"))
	alice.lobby("alice", "alice", "bob")
	alice.lobby("alice", "alice", "-bob")
}

func TestCrashStaysInTheRoom(t *testing.T) {
	s := newTestServer(t, nil)
	_, _, other := s.started("count", "carol", "dave")
	_, _, peers := s.started("count", "alice", "bob")

	peers[0].send("crash")
	if code := peers[1].untilClosed(); code != websocket.CloseInternalServerErr {
		t.Errorf("closed with %d", code)
	}
	eventually(t, "the crashed room is removed", func() bool { return s.Manager.Count() == 1 })

	other[0].send("add")
	other[1].untilType("game")
}

func TestMaxRooms(t *testing.T) {
	s := newTestServer(t, func(c *Config) { c.MaxRooms = 3 })
	for range 3 {
		s.create("count", "alice")
	}
	if status, _ := s.request("/api/rooms?nickname=x", `{"game":"count"}`); status != http.StatusServiceUnavailable {
		t.Errorf("expected 503, got %d", status)
	}
}

func TestListGames(t *testing.T) {
	s := newTestServer(t, nil)
	for range 5 {
		response, err := http.Get(s.url + "/api/games")
		if err != nil {
			t.Fatal(err)
		}
		var games []GameMetadata
		json.NewDecoder(response.Body).Decode(&games)
		response.Body.Close()
		if len(games) != 3 || games[0].ID != "count" || games[1].ID != "short" || games[2].ID != "big" {
			t.Fatalf("the order changed: %+v", games)
		}
		if kind := response.Header.Get("Content-Type"); kind != "application/json" {
			t.Fatalf("content type %q", kind)
		}
	}
}

func TestShutdownLeavesNothingBehind(t *testing.T) {
	before := runtime.NumGoroutine()
	func() {
		s := NewServer()
		s.RegisterGame(GameMetadata{ID: "count"}, func() Game { return &countGame{target: 1000, max: 4} })
		mux := http.NewServeMux()
		s.RegisterRoutes(mux)
		web := httptest.NewServer(mux)
		defer web.Close()
		ts := &testServer{Server: s, t: t, url: web.URL}
		for range 20 {
			_, _, peers := ts.started("count", "alice", "bob")
			peers[1].conn.Close()
		}
		s.Shutdown()
		if s.Manager.Count() != 0 {
			t.Error("rooms are left")
		}
	}()
	http.DefaultClient.CloseIdleConnections()
	eventually(t, "all goroutines are gone", func() bool { return runtime.NumGoroutine() <= before+2 })
}
