package gameserver

import (
	"encoding/json"
	"math/rand"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/gorilla/websocket"
)

type CreateRoomRequest struct {
	Game string `json:"game"`
}

type CreateRoomResponse struct {
	RoomID   RoomID   `json:"roomID"`
	PlayerID PlayerID `json:"playerID"`
}

type JoinRoomResponse struct {
	PlayerID PlayerID `json:"playerID"`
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

type Server struct {
	Manager  *RoomManager
	Games    map[string]GameDetails
	Upgrader websocket.Upgrader
}

func NewServer() *Server {
	return &Server{
		Manager: &RoomManager{
			Rooms: make(map[RoomID]*Room),
		},
		Upgrader: websocket.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
		},
		Games: make(map[string]GameDetails),
	}
}

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/rooms", s.CreateRoom)
	mux.HandleFunc("POST /api/rooms/{room}", s.JoinRoom)
	mux.HandleFunc("GET /api/games", s.ListGames)

	mux.HandleFunc("GET /ws", s.WebSocket)
}

func (s *Server) CreateRoom(w http.ResponseWriter, r *http.Request) {
	var req CreateRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	game, exists := s.Games[req.Game]
	if !exists {
		http.Error(w, "Unknown game", http.StatusBadRequest)
		return
	}

	// Unique player and room ID
	playerID := PlayerID(uuid.New().String())
	playerNickname := r.URL.Query().Get("nickname")
	player := &Player{
		ID:       playerID,
		Nickname: playerNickname,
	}
	for {
		roomID := GenerateRoomID()
		s.Manager.Lock()
		if _, exists := s.Manager.Rooms[roomID]; !exists {
			room := &Room{
				ID:       roomID,
				Players:  make(map[PlayerID]*Player),
				RNG:      rand.New(rand.NewSource(int64(time.Now().UnixNano()))),
				Host:     playerID,
				Joinable: true,
				events:   make(chan RoomEvent, 32),
				GameID:   game.details.ID,
				Game:     game.gameFactory(),
			}
			s.Manager.Rooms[roomID] = room
			s.Manager.Unlock()

			go room.Run()

			room.events <- JoinEvent{Player: player}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(CreateRoomResponse{
				RoomID:   room.ID,
				PlayerID: player.ID,
			})

			return
		}
		s.Manager.Unlock()

	}
}

func (s *Server) JoinRoom(w http.ResponseWriter, r *http.Request) {
	roomID := RoomID(r.PathValue("room"))
	if roomID == "" {
		http.Error(w, "Missing room ID", http.StatusBadRequest)
		return
	}
	s.Manager.RLock()
	room, exists := s.Manager.Rooms[RoomID(roomID)]
	s.Manager.RUnlock()
	if !exists {
		http.Error(w, "Room not found", http.StatusNotFound)
		return
	}

	if gameID := r.URL.Query().Get("game"); gameID != "" && gameID != room.GameID {
		http.Error(w, "This room is playing "+s.Games[room.GameID].details.Name, http.StatusConflict)
		return
	}

	playerID := PlayerID(uuid.New().String())
	playerNickname := r.URL.Query().Get("nickname")
	player := &Player{
		ID:       playerID,
		Nickname: playerNickname,
	}

	room.events <- JoinEvent{Player: player}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(JoinRoomResponse{
		PlayerID: player.ID,
	})
}

func (s *Server) WebSocket(w http.ResponseWriter, r *http.Request) {
	roomID := r.URL.Query().Get("room")
	if roomID == "" {
		http.Error(w, "Missing room ID", http.StatusBadRequest)
		return
	}

	s.Manager.RLock()
	room, exists := s.Manager.Rooms[RoomID(roomID)]
	s.Manager.RUnlock()

	if !exists {
		http.Error(w, "Room not found", http.StatusNotFound)
		return
	}

	playerID := PlayerID(r.URL.Query().Get("player"))
	if playerID == "" {
		http.Error(w, "Missing player ID", http.StatusBadRequest)
		return
	}

	conn, err := s.Upgrader.Upgrade(w, r, nil)
	if err != nil {
		http.Error(w, "Failed to upgrade to WebSocket", http.StatusInternalServerError)
		conn.Close()
		return
	}

	result := make(chan error)

	room.events <- ConnectionEvent{PlayerID: playerID, Conn: conn, Result: result}

	if err := <-result; err != nil {
		conn.Close()
		http.Error(w, err.Error(), http.StatusForbidden)
		return
	}

	go s.readLoop(room, playerID, conn)
}

func (s *Server) readLoop(room *Room, playerID PlayerID, conn *websocket.Conn) {
	defer func() {
		conn.Close()
		room.events <- LeaveEvent{PlayerID: playerID}
	}()

	for {
		var cmd Command
		err := conn.ReadJSON(&cmd)
		if err != nil {
			break
		}
		room.events <- CommandEvent{PlayerID: playerID, Command: cmd}
	}
}

func (s *Server) RegisterGame(metadata GameMetadata, factory GameFactory) {
	s.Games[metadata.ID] = GameDetails{
		details:     metadata,
		gameFactory: factory,
	}
}

func (s *Server) ListGames(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	games := make([]GameMetadata, 0, len(s.Games))
	for _, details := range s.Games {
		games = append(games, details.details)
	}
	json.NewEncoder(w).Encode(games)
}
