package connect4

import (
	"encoding/json"
	"errors"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandDrop gameserver.CommandType = "drop"
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "connect4",
		Name:       "Connect 4",
		Tagline:    "Drop discs, connect four - 2 players",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 2,
		Accent:     "#1976D2",
	}
)

type DropPayload struct {
	Column int `json:"column"`
}

type Connect4Game struct {
	players []gameserver.PlayerInfo

	playerIndex map[gameserver.PlayerID]int

	currentTurn int

	board Board

	lastRow int
	lastCol int
	hasLast bool

	winner       int // seat of the winner, -1 when there is none
	winningCells [][2]int

	over bool
}

func NewGame() *Connect4Game {
	return &Connect4Game{}
}

func (g *Connect4Game) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	g.players = players
	g.playerIndex = make(map[gameserver.PlayerID]int)
	for i, player := range players {
		g.playerIndex[player.ID] = i
	}
	g.currentTurn = 0
	g.board = Board{}
	g.hasLast = false
	g.winner = -1
	g.winningCells = nil
	g.over = false
}

func (g *Connect4Game) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *Connect4Game) MinPlayers() int {
	return Metadata.MinPlayers
}

func (g *Connect4Game) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}

	if g.currentPlayer() != playerID {
		return false, errors.New("not your turn")
	}

	switch command.Type {
	case CommandDrop:
		var payload DropPayload
		if err := json.Unmarshal(command.Payload, &payload); err != nil {
			return false, err
		}
		return g.handleDrop(payload.Column)
	default:
		return false, errors.New("unknown command")
	}
}

func (g *Connect4Game) handleDrop(col int) (bool, error) {
	if col < 0 || col >= Cols {
		return false, errors.New("no such column")
	}

	row := g.board.dropRow(col)
	if row == -1 {
		return false, errors.New("column is full")
	}

	g.board[row][col] = g.currentTurn + 1
	g.lastRow, g.lastCol, g.hasLast = row, col, true

	if line := g.board.winningLine(row, col); line != nil {
		g.winner = g.currentTurn
		g.winningCells = line
		g.over = true
		return true, nil
	}

	if g.board.full() {
		g.over = true
		return true, nil
	}

	g.currentTurn = (g.currentTurn + 1) % len(g.players)
	return false, nil
}

// legalMoves are the columns that still have room
func (g *Connect4Game) legalMoves() []int {
	var moves []int
	for col := 0; col < Cols; col++ {
		if g.board[0][col] == 0 {
			moves = append(moves, col)
		}
	}
	return moves
}

func (g *Connect4Game) currentPlayer() gameserver.PlayerID {
	return g.players[g.currentTurn].ID
}
