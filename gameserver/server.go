package gameserver

import (
	crand "crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

const MaxNicknameLength = 18

type CreateRoomRequest struct {
	Game string `json:"game"`
}

type CreateRoomResponse struct {
	Game     string   `json:"game"`
	RoomID   RoomID   `json:"roomID"`
	PlayerID PlayerID `json:"playerID"`
	Nickname string   `json:"nickname"`
}

type JoinRoomResponse struct {
	Game     string   `json:"game"`
	RoomID   RoomID   `json:"roomID"`
	PlayerID PlayerID `json:"playerID"`
	Nickname string   `json:"nickname"`
}

type GameDetails struct {
	details     GameMetadata
	gameFactory GameFactory
}

type GameMetadata struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Tagline    string `json:"tagline"`
	ComingSoon bool   `json:"comingSoon"`
	MinPlayers int    `json:"minPlayers"`
	MaxPlayers int    `json:"maxPlayers"`
	Accent     string `json:"accent"`
}

// Config are the limits of a server, tests use much shorter times
type Config struct {
	ReconnectGrace  time.Duration // how long a disconnected player keeps their seat
	FinishedRoomTTL time.Duration // how long the result stays around
	WriteWait       time.Duration
	PongWait        time.Duration // a connection that is silent for this long is dead
	MaxRooms        int
}

func DefaultConfig() Config {
	return Config{
		ReconnectGrace:  60 * time.Second,
		FinishedRoomTTL: 5 * time.Minute,
		WriteWait:       10 * time.Second,
		PongWait:        45 * time.Second,
		MaxRooms:        1000,
	}
}

type Server struct {
	Manager  *RoomManager
	Config   Config // set before serving
	Upgrader websocket.Upgrader

	games map[string]GameDetails
	order []string // the hub lists the games in the order they were registered
}

func NewServer() *Server {
	return &Server{
		Manager: &RoomManager{rooms: make(map[RoomID]*Room)},
		Config:  DefaultConfig(),
		Upgrader: websocket.Upgrader{
			// there are no cookies, a connection is only useful with the secret player id, so any origin is fine.
			// Checking it would break reverse proxies that do not forward the host
			CheckOrigin: func(r *http.Request) bool { return true },
		},
		games: make(map[string]GameDetails),
	}
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/rooms", s.CreateRoom)
	mux.HandleFunc("POST /api/rooms/{room}", s.JoinRoom)
	mux.HandleFunc("GET /api/games", s.ListGames)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("ok\n"))
	})

	mux.HandleFunc("GET /ws", s.WebSocket)
}

func newPlayer(r *http.Request) (*player, error) {
	nickname := strings.TrimSpace(r.URL.Query().Get("nickname"))

	if nickname == "" {
		return nil, errors.New("Choose a nickname")
	}
	if !utf8.ValidString(nickname) || utf8.RuneCountInString(nickname) > MaxNicknameLength {
		return nil, errors.New("A nickname can have up to 18 characters")
	}
	for _, c := range nickname {
		if !unicode.IsGraphic(c) {
			return nil, errors.New("That nickname has characters that cannot be shown")
		}
	}

	return &player{id: PlayerID(uuid.New().String()), nickname: nickname}, nil
}

// newRNG is seeded from the system, the time would make shuffles and dice guessable
func newRNG() *rand.Rand {
	var seed [8]byte
	if _, err := crand.Read(seed[:]); err != nil {
		panic(err)
	}
	return rand.New(rand.NewSource(int64(binary.LittleEndian.Uint64(seed[:]))))
}

func (s *Server) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req CreateRoomRequest
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1024)).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	game, exists := s.games[req.Game]
	if !exists {
		http.Error(w, "Unknown game", http.StatusBadRequest)
		return
	}
	host, err := newPlayer(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	room := s.openRoom(game)
	if room == nil {
		http.Error(w, "The server is full, try again later", http.StatusServiceUnavailable)
		return
	}
	if err := room.join(host); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, CreateRoomResponse{Game: room.gameID, RoomID: room.id, PlayerID: host.id, Nickname: host.nickname})
}

// openRoom starts an empty room under a free id, nil when the server has too many rooms
func (s *Server) openRoom(game GameDetails) *Room {
	s.Manager.Lock()
	defer s.Manager.Unlock()

	if len(s.Manager.rooms) >= s.Config.MaxRooms {
		return nil
	}

	id := GenerateRoomID()
	for s.Manager.rooms[id] != nil {
		id = GenerateRoomID()
	}

	room := newRoom(id, game.details.ID, game.gameFactory(), newRNG(), s.Config)
	s.Manager.rooms[id] = room
	go room.run(func() { s.Manager.remove(id) })
	return room
}

func (s *Server) JoinRoom(w http.ResponseWriter, r *http.Request) {
	room, exists := s.Manager.get(RoomID(r.PathValue("room")))
	if !exists {
		http.Error(w, errRoomGone.Error(), http.StatusNotFound)
		return
	}

	if gameID := r.URL.Query().Get("game"); gameID != "" && gameID != room.gameID {
		http.Error(w, "This room is playing "+s.games[room.gameID].details.Name, http.StatusConflict)
		return
	}

	guest, err := newPlayer(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	switch err := room.join(guest); err {
	case nil:
		writeJSON(w, JoinRoomResponse{Game: room.gameID, RoomID: room.id, PlayerID: guest.id, Nickname: guest.nickname})
	case errRoomGone:
		http.Error(w, err.Error(), http.StatusNotFound)
	default:
		http.Error(w, err.Error(), http.StatusConflict)
	}
}

func (s *Server) WebSocket(w http.ResponseWriter, r *http.Request) {
	roomID := RoomID(r.URL.Query().Get("room"))
	playerID := PlayerID(r.URL.Query().Get("player"))
	if roomID == "" || playerID == "" {
		http.Error(w, "Missing room or player ID", http.StatusBadRequest)
		return
	}

	conn, err := s.Upgrader.Upgrade(w, r, nil)
	if err != nil {
		return // Upgrade has already answered
	}

	c := newClient(conn)
	go c.writeLoop(s.Config.WriteWait, s.Config.PongWait/3)

	// browsers do not show why a handshake was refused, so this is told with a close code
	room, exists := s.Manager.get(roomID)
	if !exists {
		c.close(CloseNoRoom, errRoomGone.Error())
		return
	}
	if err := room.connect(playerID, c); err != nil {
		c.close(CloseNoRoom, err.Error())
		return
	}

	go c.readLoop(room, playerID, s.Config.PongWait)
}

// Shutdown closes every room, http.Server.Shutdown does not know about websockets
func (s *Server) Shutdown() {
	s.Manager.RLock()
	rooms := make([]*Room, 0, len(s.Manager.rooms))
	for _, room := range s.Manager.rooms {
		rooms = append(rooms, room)
	}
	s.Manager.RUnlock()

	for _, room := range rooms {
		room.post(stopEvent{code: websocket.CloseServiceRestart, reason: "the server is restarting"})
	}
	for _, room := range rooms {
		<-room.done
	}
}

func (s *Server) RegisterGame(metadata GameMetadata, factory GameFactory) {
	if _, exists := s.games[metadata.ID]; !exists {
		s.order = append(s.order, metadata.ID)
	}
	s.games[metadata.ID] = GameDetails{
		details:     metadata,
		gameFactory: factory,
	}
}

func (s *Server) ListGames(w http.ResponseWriter, r *http.Request) {
	games := make([]GameMetadata, 0, len(s.order))
	for _, id := range s.order {
		games = append(games, s.games[id].details)
	}
	writeJSON(w, games)
}

func writeJSON(w http.ResponseWriter, value any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(value)
}
