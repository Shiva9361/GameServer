package checkers

import (
	"encoding/json"
	"errors"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandMove gameserver.CommandType = "move"
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "checkers",
		Name:       "Checkers",
		Tagline:    "Jump and capture every piece",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 2,
		Accent:     "#b5563c",
	}
)

const (
	ReasonNoPieces = "no-pieces"
	ReasonBlocked  = "blocked"
	ReasonDraw     = "draw"
	ReasonForfeit  = "forfeit"
)

// quietLimit is the number of turns in a row without a capture or a man moving after which the game is drawn
const quietLimit = 80

type MovePayload struct {
	From Square `json:"from"`
	To   Square `json:"to"`
}

type CheckersGame struct {
	players []gameserver.PlayerInfo

	playerIndex map[gameserver.PlayerID]int

	board Board

	currentTurn int

	legal []Move

	chain *Square // the piece that has to go on jumping

	lastMove *Move

	quiet int

	winner int // seat, -1 for a draw or while the game is running

	reason string

	over bool
}

func NewGame() *CheckersGame {
	return &CheckersGame{}
}

func (g *CheckersGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	g.players = players
	g.playerIndex = make(map[gameserver.PlayerID]int)
	for i, player := range players {
		g.playerIndex[player.ID] = i
	}
	g.board = startBoard()
	g.currentTurn = 0
	g.legal = g.board.legalMoves(0)
	g.chain = nil
	g.lastMove = nil
	g.quiet = 0
	g.winner = -1
	g.reason = ""
	g.over = false
}

func (g *CheckersGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *CheckersGame) MinPlayers() int {
	return Metadata.MinPlayers
}

func (g *CheckersGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}

	if g.players[g.currentTurn].ID != playerID {
		return false, errors.New("not your turn")
	}

	switch command.Type {
	case CommandMove:
		var payload MovePayload
		if err := json.Unmarshal(command.Payload, &payload); err != nil {
			return false, errors.New("that is not a move")
		}
		return g.handleMove(payload)
	default:
		return false, errors.New("unknown command")
	}
}

func (g *CheckersGame) handleMove(payload MovePayload) (bool, error) {
	var move *Move
	for i := range g.legal {
		if g.legal[i].From == payload.From && g.legal[i].To == payload.To {
			move = &g.legal[i]
			break
		}
	}
	if move == nil {
		if len(g.legal) > 0 && g.legal[0].Capture {
			return false, errors.New("you have to capture")
		}
		return false, errors.New("illegal move")
	}

	from, to := move.From, move.To
	piece := g.board[from.Row][from.Col]
	wasMan := !piece.king()

	g.board[from.Row][from.Col] = Empty
	if move.Capture {
		g.board[(from.Row+to.Row)/2][(from.Col+to.Col)/2] = Empty
	}

	crowned := false
	if wasMan && (to.Row == 0 || to.Row == Size-1) {
		piece += King0 - Man0
		crowned = true
	}
	g.board[to.Row][to.Col] = piece
	last := *move
	g.lastMove = &last

	if move.Capture || wasMan {
		g.quiet = 0
	} else {
		g.quiet++
	}

	// a piece that was just crowned stops, otherwise it jumps for as long as it can
	if move.Capture && !crowned {
		if _, jumps := g.board.pieceMoves(to); len(jumps) > 0 {
			g.chain = &to
			g.legal = jumps
			return false, nil
		}
	}

	g.chain = nil
	g.currentTurn = 1 - g.currentTurn
	g.legal = g.board.legalMoves(g.currentTurn)

	switch {
	case g.board.count(g.currentTurn) == 0:
		g.finish(1-g.currentTurn, ReasonNoPieces)
	case len(g.legal) == 0:
		g.finish(1-g.currentTurn, ReasonBlocked)
	case g.quiet >= quietLimit:
		g.finish(-1, ReasonDraw)
	}
	return g.over, nil
}

// Leave gives the game to the other player
func (g *CheckersGame) Leave(playerID gameserver.PlayerID) bool {
	seat, seated := g.playerIndex[playerID]
	if !seated || g.over {
		return g.over
	}
	g.finish(1-seat, ReasonForfeit)
	return true
}

func (g *CheckersGame) finish(winner int, reason string) {
	g.over = true
	g.winner = winner
	g.reason = reason
	g.legal = nil
	g.chain = nil
}
