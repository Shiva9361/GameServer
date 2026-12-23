package reversi

import (
	"encoding/json"
	"errors"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandPlace gameserver.CommandType = "place"
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "reversi",
		Name:       "Reversi",
		Tagline:    "Trap a line of discs and turn it over",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 2,
		Accent:     "#4f9a7c",
	}
)

const (
	ReasonDiscs   = "discs"
	ReasonDraw    = "draw"
	ReasonForfeit = "forfeit"
)

type ReversiGame struct {
	players []gameserver.PlayerInfo

	playerIndex map[gameserver.PlayerID]int

	board Board

	currentTurn int

	legal []Square

	lastMove *Square
	flipped  []Square // by the last move

	passed int // seat that had no move and was skipped, -1 when nobody was

	winner int // seat, -1 for a draw or while the game is running

	reason string

	over bool
}

func NewGame() *ReversiGame {
	return &ReversiGame{}
}

func (g *ReversiGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	g.players = players
	g.playerIndex = make(map[gameserver.PlayerID]int)
	for i, player := range players {
		g.playerIndex[player.ID] = i
	}
	g.board = startBoard()
	g.currentTurn = 0
	g.legal = g.board.legalMoves(0)
	g.lastMove = nil
	g.flipped = nil
	g.passed = -1
	g.winner = -1
	g.reason = ""
	g.over = false
}

func (g *ReversiGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *ReversiGame) MinPlayers() int {
	return Metadata.MinPlayers
}

func (g *ReversiGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}

	if g.players[g.currentTurn].ID != playerID {
		return false, errors.New("not your turn")
	}

	switch command.Type {
	case CommandPlace:
		var at Square
		if err := json.Unmarshal(command.Payload, &at); err != nil {
			return false, errors.New("that is not a move")
		}
		return g.handlePlace(at)
	default:
		return false, errors.New("unknown command")
	}
}

func (g *ReversiGame) handlePlace(at Square) (bool, error) {
	flipped := g.board.flips(at, g.currentTurn)
	if len(flipped) == 0 {
		return false, errors.New("a disc there would not turn anything over")
	}

	g.board[at.Row][at.Col] = g.currentTurn + 1
	for _, s := range flipped {
		g.board[s.Row][s.Col] = g.currentTurn + 1
	}
	g.lastMove = &at
	g.flipped = flipped
	g.passed = -1

	g.currentTurn = 1 - g.currentTurn
	g.legal = g.board.legalMoves(g.currentTurn)
	if len(g.legal) > 0 {
		return false, nil
	}

	// no move for the opponent, the turn comes back
	g.passed = g.currentTurn
	g.currentTurn = 1 - g.currentTurn
	g.legal = g.board.legalMoves(g.currentTurn)
	if len(g.legal) > 0 {
		return false, nil
	}

	g.passed = -1
	switch first, second := g.board.count(0), g.board.count(1); {
	case first > second:
		g.finish(0, ReasonDiscs)
	case second > first:
		g.finish(1, ReasonDiscs)
	default:
		g.finish(-1, ReasonDraw)
	}
	return true, nil
}

// Leave gives the game to the other player
func (g *ReversiGame) Leave(playerID gameserver.PlayerID) bool {
	seat, seated := g.playerIndex[playerID]
	if !seated || g.over {
		return g.over
	}
	g.finish(1-seat, ReasonForfeit)
	return true
}

func (g *ReversiGame) finish(winner int, reason string) {
	g.over = true
	g.winner = winner
	g.reason = reason
	g.legal = nil
}
