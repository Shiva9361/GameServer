package gameserver

import (
	crand "crypto/rand"
	"encoding/json"
	"errors"
	"log"
	"math/big"
	"math/rand"
	"runtime/debug"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type CommandType string

// commands handled by the room, everything else goes to the game
const (
	CommandStart CommandType = "start"
	CommandLeave CommandType = "leave"
)

type PlayerID string
type RoomID string

type ClientView struct {
	Type string `json:"type"`
	View any    `json:"view"`
}

type PlayerView struct {
	Nickname string `json:"nickname"`
	Ready    bool   `json:"ready"` // connected, there is no separate ready state
}

type PlayerInfo struct {
	ID       PlayerID `json:"id"`
	Nickname string   `json:"nickname"`
}

type Command struct {
	Type    CommandType     `json:"type"`
	Payload json.RawMessage `json:"payload"`
}

type LobbyState struct {
	Type    string       `json:"type"`
	Players []PlayerView `json:"players"`
	Host    string       `json:"host"`
	RoomID  string       `json:"roomID"`
}

// PresenceState tells the players of a running game who is connected
type PresenceState struct {
	Type    string           `json:"type"`
	Players []PlayerPresence `json:"players"`
}

type PlayerPresence struct {
	Nickname  string `json:"nickname"`
	Connected bool   `json:"connected"`
	Left      bool   `json:"left"`    // out of the game for good
	GraceMs   int64  `json:"graceMs"` // time left to reconnect, 0 when connected or out
}

// Game holds the rules of one game. A room calls it from a single goroutine, so a game needs no locking
type Game interface {
	Init(players []PlayerInfo, rng *rand.Rand)
	Handle(playerID PlayerID, cmd Command) (finished bool, err error)
	// Leave takes a player out of a running game, it is never called again for the same player.
	// The game has to go on without them or finish, it must never wait for their turn
	Leave(playerID PlayerID) (finished bool)
	View(playerID PlayerID) any
	MinPlayers() int
	MaxPlayers() int
}

type GameFactory func() Game

var (
	errRoomGone      = errors.New("Room not found")
	errRoomFull      = errors.New("This room is full")
	errRoomStarted   = errors.New("This game has already started")
	errNicknameTaken = errors.New("Somebody in this room already has that nickname")
	errNotInRoom     = errors.New("You are not in this room")
)

type player struct {
	id       PlayerID
	nickname string

	client *client // nil while disconnected

	// running while the player is disconnected, the player is out when it ends
	grace    *time.Timer
	deadline time.Time

	left bool
}

type joinEvent struct {
	player *player
	result chan error
}

type connectEvent struct {
	playerID PlayerID
	client   *client
	result   chan error
}

// disconnectEvent and commandEvent carry the connection they came from. When a player reconnects the old connection can
// still have events in the queue, those must not touch the new one
type disconnectEvent struct {
	playerID PlayerID
	client   *client
}

type commandEvent struct {
	playerID PlayerID
	client   *client
	command  Command
}

type graceEvent struct {
	playerID PlayerID
	timer    *time.Timer
}

type stopEvent struct {
	code   int
	reason string
}

// Room runs one game. Everything below the channels belongs to the goroutine in run, others talk to it with post
type Room struct {
	id     RoomID
	gameID string // never changes

	events chan any
	done   chan struct{}

	config  Config
	game    Game
	rng     *rand.Rand
	players []*player // in the order they joined
	host    PlayerID
	started bool
	over    bool
	expiry  *time.Timer
	stopped bool
}

type RoomManager struct {
	sync.RWMutex
	rooms map[RoomID]*Room
}

func (m *RoomManager) get(id RoomID) (*Room, bool) {
	m.RLock()
	defer m.RUnlock()
	room, exists := m.rooms[RoomID(strings.ToUpper(string(id)))]
	return room, exists
}

func (m *RoomManager) remove(id RoomID) {
	m.Lock()
	defer m.Unlock()
	delete(m.rooms, id)
}

// Count is the number of open rooms
func (m *RoomManager) Count() int {
	m.RLock()
	defer m.RUnlock()
	return len(m.rooms)
}

func GenerateRoomID() RoomID {
	const alphabet = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"

	b := make([]byte, 6)

	for i := range b {
		n, err := crand.Int(crand.Reader, big.NewInt(int64(len(alphabet))))
		if err != nil {
			panic(err)
		}
		b[i] = alphabet[n.Int64()]
	}

	return RoomID(b)
}

func newRoom(id RoomID, gameID string, game Game, rng *rand.Rand, config Config) *Room {
	return &Room{
		id:     id,
		gameID: gameID,
		game:   game,
		rng:    rng,
		config: config,
		events: make(chan any, 32),
		done:   make(chan struct{}),
	}
}

// post sends an event to the room, false means the room is gone
func (r *Room) post(event any) bool {
	select {
	case <-r.done:
		return false
	default:
	}

	select {
	case r.events <- event:
		return true
	case <-r.done:
		return false
	}
}

// ask posts an event that has an answer. The room can go away between taking the event and answering it.
// result needs a buffer of one so that the room never waits for the reader
func (r *Room) ask(event any, result chan error) error {
	if !r.post(event) {
		return errRoomGone
	}
	select {
	case err := <-result:
		return err
	case <-r.done:
		select {
		case err := <-result:
			return err
		default:
			return errRoomGone
		}
	}
}

func (r *Room) join(p *player) error {
	result := make(chan error, 1)
	return r.ask(joinEvent{player: p, result: result}, result)
}

func (r *Room) connect(playerID PlayerID, c *client) error {
	result := make(chan error, 1)
	return r.ask(connectEvent{playerID: playerID, client: c, result: result}, result)
}

// run handles events until the room stops. onStop is called once, before anybody can notice that the room is gone
func (r *Room) run(onStop func()) {
	defer func() {
		// a bug in one game must not take the other rooms down with it
		if cause := recover(); cause != nil {
			log.Printf("room %s (%s) crashed: %v\n%s", r.id, r.gameID, cause, debug.Stack())
			r.stop(websocket.CloseInternalServerErr, "the game crashed")
		}
		onStop()
		close(r.done)
	}()

	for !r.stopped {
		r.handle(<-r.events)
	}
}

func (r *Room) handle(event any) {
	switch e := event.(type) {
	case joinEvent:
		e.result <- r.handleJoin(e.player)
	case connectEvent:
		e.result <- r.handleConnect(e.playerID, e.client)
	case disconnectEvent:
		if p := r.find(e.playerID); p != nil && p.client == e.client {
			p.client = nil
			r.startGrace(p)
			r.broadcastPresence()
		}
	case graceEvent:
		// the timer may have fired just before the player came back
		if p := r.find(e.playerID); p != nil && p.grace != nil && p.grace == e.timer {
			r.leave(p)
		}
	case commandEvent:
		if p := r.find(e.playerID); p != nil && p.client == e.client {
			r.handleCommand(p, e.command)
		}
	case stopEvent:
		r.stop(e.code, e.reason)
	}
}

func (r *Room) find(id PlayerID) *player {
	for _, p := range r.players {
		if p.id == id {
			return p
		}
	}
	return nil
}

func (r *Room) handleJoin(p *player) error {
	if r.started {
		return errRoomStarted
	}
	if len(r.players) >= r.game.MaxPlayers() {
		return errRoomFull
	}
	for _, other := range r.players {
		if strings.EqualFold(other.nickname, p.nickname) {
			return errNicknameTaken
		}
	}

	if len(r.players) == 0 {
		r.host = p.id
	}
	r.players = append(r.players, p)
	r.startGrace(p) // the seat is only kept for somebody who actually connects
	r.broadcastPresence()
	return nil
}

func (r *Room) handleConnect(id PlayerID, c *client) error {
	p := r.find(id)
	if p == nil {
		return errNotInRoom
	}

	if p.client != nil {
		p.client.close(CloseReplaced, "connected from another tab")
	}
	p.client = c
	r.stopGrace(p)

	if r.started {
		kind := "game"
		if r.over {
			kind = "game-over"
		}
		c.queue(ClientView{Type: kind, View: r.game.View(p.id)})
	}
	r.broadcastPresence()
	return nil
}

func (r *Room) startGrace(p *player) {
	r.stopGrace(p)
	if p.left || r.over {
		return
	}

	p.deadline = time.Now().Add(r.config.ReconnectGrace)

	// the callback needs the timer it belongs to, which only exists after AfterFunc returned
	ready := make(chan *time.Timer, 1)
	p.grace = time.AfterFunc(r.config.ReconnectGrace, func() {
		r.post(graceEvent{playerID: p.id, timer: <-ready})
	})
	ready <- p.grace
}

func (r *Room) stopGrace(p *player) {
	if p.grace != nil {
		p.grace.Stop()
		p.grace = nil
	}
}

func (r *Room) handleCommand(p *player, command Command) {
	switch command.Type {
	case CommandLeave:
		r.leave(p)
		return
	case CommandStart:
		if err := r.start(p); err != nil {
			r.sendError(p, err)
		}
		return
	}

	if !r.started {
		r.sendError(p, errors.New("the game has not started"))
		return
	}
	if r.over {
		r.sendError(p, errors.New("the game is over"))
		return
	}
	if p.left {
		r.sendError(p, errors.New("you are out of this game"))
		return
	}

	finished, err := r.game.Handle(p.id, command)
	if err != nil {
		r.sendError(p, err)
		return
	}
	r.afterMove(finished)
}

func (r *Room) start(p *player) error {
	switch {
	case r.started:
		return errors.New("the game has already started")
	case p.id != r.host:
		return errors.New("only the host can start the game")
	case len(r.players) < r.game.MinPlayers():
		return errors.New("not enough players")
	}

	infos := make([]PlayerInfo, 0, len(r.players))
	for _, other := range r.players {
		if other.client == nil {
			return errors.New("wait until everybody is connected")
		}
		infos = append(infos, PlayerInfo{ID: other.id, Nickname: other.nickname})
	}

	// the host should not always be the one to go first
	r.rng.Shuffle(len(infos), func(i, j int) { infos[i], infos[j] = infos[j], infos[i] })

	r.started = true
	r.game.Init(infos, r.rng)
	r.broadcastViews("start")
	r.broadcastPresence()
	return nil
}

// leave is the end for a player, because they asked for it or because they did not reconnect in time
func (r *Room) leave(p *player) {
	r.stopGrace(p)

	if !r.started {
		if p.client != nil {
			p.client.close(CloseRoomGone, "you left the room")
		}
		for i, other := range r.players {
			if other == p {
				r.players = append(r.players[:i:i], r.players[i+1:]...)
				break
			}
		}
		if len(r.players) == 0 {
			r.stop(CloseRoomGone, "the room is empty")
			return
		}
		if r.host == p.id {
			r.host = r.players[0].id
		}
		r.broadcastPresence()
		return
	}

	if p.client != nil {
		// they pressed leave, there is nothing more to show them
		p.client.close(CloseRoomGone, "you left the game")
		p.client = nil
	}

	if !p.left && !r.over {
		p.left = true
		r.afterMove(r.game.Leave(p.id))
	}
	p.left = true
	r.broadcastPresence()

	for _, other := range r.players {
		if !other.left {
			return
		}
	}
	r.stop(CloseRoomGone, "everybody left")
}

// afterMove shows everybody the new state and closes the game when it is finished
func (r *Room) afterMove(finished bool) {
	if !finished {
		r.broadcastViews("game")
		return
	}

	r.over = true
	for _, p := range r.players {
		r.stopGrace(p)
	}
	r.broadcastViews("game-over")
	r.expiry = time.AfterFunc(r.config.FinishedRoomTTL, func() {
		r.post(stopEvent{code: CloseRoomGone, reason: "the game is over"})
	})
}

// stop ends the room, run returns after the current event
func (r *Room) stop(code int, reason string) {
	r.stopped = true
	if r.expiry != nil {
		r.expiry.Stop()
	}
	for _, p := range r.players {
		r.stopGrace(p)
		if p.client != nil {
			p.client.close(code, reason)
			p.client = nil
		}
	}
}

func (r *Room) broadcast(message any) {
	for _, p := range r.players {
		if p.client != nil {
			p.client.queue(message)
		}
	}
}

func (r *Room) broadcastViews(kind string) {
	for _, p := range r.players {
		if p.client != nil {
			p.client.queue(ClientView{Type: kind, View: r.game.View(p.id)})
		}
	}
}

// sendError tells only the player who sent a rejected command why it was rejected
func (r *Room) sendError(p *player, cause error) {
	if p.client != nil {
		p.client.queue(ClientView{Type: "error", View: cause.Error()})
	}
}

// broadcastPresence tells everybody who is here, which before the start is the lobby itself
func (r *Room) broadcastPresence() {
	if !r.started {
		lobby := LobbyState{
			Type:    "lobby",
			Players: make([]PlayerView, 0, len(r.players)),
			RoomID:  string(r.id),
		}
		for _, p := range r.players {
			if p.id == r.host {
				lobby.Host = p.nickname
			}
			lobby.Players = append(lobby.Players, PlayerView{Nickname: p.nickname, Ready: p.client != nil})
		}
		r.broadcast(lobby)
		return
	}

	presence := PresenceState{Type: "presence", Players: make([]PlayerPresence, 0, len(r.players))}
	for _, p := range r.players {
		state := PlayerPresence{Nickname: p.nickname, Connected: p.client != nil, Left: p.left}
		if p.grace != nil {
			state.GraceMs = max(0, time.Until(p.deadline).Milliseconds())
		}
		presence.Players = append(presence.Players, state)
	}
	r.broadcast(presence)
}
