package temple

import (
	"encoding/json"
	"errors"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandMove gameserver.CommandType = "move"
	CommandPass gameserver.CommandType = "pass" // only without a legal move, a card changes hands anyway

	ReasonMaster  = "master"
	ReasonTemple  = "temple"
	ReasonDraw    = "draw"
	ReasonForfeit = "forfeit"

	quietLimit = 100 // moves without a capture before it is a draw
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "temple",
		Name:       "Temple Duel",
		Tagline:    "Every card you play is theirs next",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 2,
		Accent:     "#b5533c",
	}
)

func NewGame() *TempleGame {
	return &TempleGame{}
}

func (g *TempleGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *TempleGame) MinPlayers() int {
	return Metadata.MinPlayers
}

type TempleGame struct {
	players     []gameserver.PlayerInfo
	playerIndex map[gameserver.PlayerID]int

	board Board
	hands [2][2]int // indexes of Cards
	spare int       // goes to the player who moves next

	currentTurn int
	legal       []Move
	lastMove    *Move
	quiet       int

	winner int // seat, -1 for a draw or while the game is running
	reason string
	over   bool
}

func (g *TempleGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	*g = TempleGame{players: players, playerIndex: make(map[gameserver.PlayerID]int), board: startBoard(), winner: -1}
	for i, player := range players {
		g.playerIndex[player.ID] = i
	}

	deal := rng.Perm(len(Cards))
	g.hands = [2][2]int{{deal[0], deal[1]}, {deal[2], deal[3]}}
	g.spare = deal[4]
	g.legal = g.board.legalMoves(0, g.hands[0])
}

func (g *TempleGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}
	if g.players[g.currentTurn].ID != playerID {
		return false, errors.New("not your turn")
	}

	switch command.Type {
	case CommandMove:
		var move Move
		if err := json.Unmarshal(command.Payload, &move); err != nil {
			return false, errors.New("that is not a move")
		}
		for _, legal := range g.legal {
			if legal == move {
				return g.play(move), nil
			}
		}
		return false, errors.New("that move is not on your cards")
	case CommandPass:
		var pass struct {
			Card int `json:"card"`
		}
		pass.Card = -1
		if err := json.Unmarshal(command.Payload, &pass); err != nil {
			return false, errors.New("that is not a card")
		}
		if len(g.legal) > 0 {
			return false, errors.New("you can still move")
		}
		if hand := g.hands[g.currentTurn]; pass.Card != hand[0] && pass.Card != hand[1] {
			return false, errors.New("you do not have that card")
		}
		g.lastMove = nil
		return g.endTurn(pass.Card), nil
	default:
		return false, errors.New("unknown command")
	}
}

func (g *TempleGame) play(move Move) bool {
	seat := g.currentTurn
	piece, captured := g.board[move.From.Row][move.From.Col], g.board[move.To.Row][move.To.Col]
	g.board[move.From.Row][move.From.Col] = 0
	g.board[move.To.Row][move.To.Col] = piece
	g.lastMove = &move

	if captured != 0 {
		g.quiet = -1
	}
	switch {
	case master(captured):
		g.finish(seat, ReasonMaster)
		return true
	case master(piece) && move.To == temple(1-seat):
		g.finish(seat, ReasonTemple)
		return true
	}
	return g.endTurn(move.Card)
}

// endTurn swaps the used card with the spare one
func (g *TempleGame) endTurn(card int) bool {
	hand := &g.hands[g.currentTurn]
	for i := range hand {
		if hand[i] == card {
			hand[i], g.spare = g.spare, card
			break
		}
	}

	g.quiet++
	if g.quiet >= quietLimit {
		g.finish(-1, ReasonDraw)
		return true
	}
	g.currentTurn = 1 - g.currentTurn
	g.legal = g.board.legalMoves(g.currentTurn, g.hands[g.currentTurn])
	return false
}

// Leave gives the game to the other player
func (g *TempleGame) Leave(playerID gameserver.PlayerID) bool {
	seat, seated := g.playerIndex[playerID]
	if !seated || g.over {
		return g.over
	}
	g.finish(1-seat, ReasonForfeit)
	return true
}

func (g *TempleGame) finish(winner int, reason string) {
	g.over, g.winner, g.reason, g.legal = true, winner, reason, nil
}
