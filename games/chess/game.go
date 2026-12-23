package chess

import (
	"encoding/json"
	"errors"
	"math/rand"
	"strings"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandMove        gameserver.CommandType = "move"
	CommandResign      gameserver.CommandType = "resign"
	CommandOfferDraw   gameserver.CommandType = "offerDraw"
	CommandAcceptDraw  gameserver.CommandType = "acceptDraw"
	CommandDeclineDraw gameserver.CommandType = "declineDraw"
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "chess",
		Name:       "Chess",
		Tagline:    "Checkmate the king",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 2,
		Accent:     "#6b9a63",
	}
)

// how a game ended, sent to the client as is
const (
	ReasonCheckmate    = "checkmate"
	ReasonStalemate    = "stalemate"
	ReasonResignation  = "resignation"
	ReasonAgreement    = "agreement"
	ReasonFiftyMoves   = "fifty-move"
	ReasonRepetition   = "repetition"
	ReasonInsufficient = "insufficient"
	ReasonForfeit      = "forfeit" // the opponent left
)

// the draw by repetition and by the fifty move rule happen automatically, nobody has to claim them
const (
	repetitions   = 3
	fiftyMoveRule = 100 // plies
)

type MovePayload struct {
	From      string `json:"from"`
	To        string `json:"to"`
	Promotion string `json:"promotion"` // q, r, b or n, only when a pawn reaches the last rank
}

// ChessGame seats the first player as white and the second as black
type ChessGame struct {
	players []gameserver.PlayerInfo

	playerIndex map[gameserver.PlayerID]int

	pos Position

	legal []Move // legal moves of the side to move

	check bool // the side to move is in check

	history []string // moves in standard algebraic notation

	seen map[string]int // how often every position has occurred

	lastMove *Move

	captured [2][]Piece // what white (0) and black (1) have taken

	drawOffer int // seat that offered a draw, -1 when there is no offer

	winner int // seat of the winner, -1 for a draw or while the game is running

	reason string

	over bool
}

func NewGame() *ChessGame {
	return &ChessGame{}
}

func (g *ChessGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	g.players = players
	g.playerIndex = make(map[gameserver.PlayerID]int)
	for i, player := range players {
		g.playerIndex[player.ID] = i
	}

	g.start(startPosition())
}

// start resets the game to the given position
func (g *ChessGame) start(pos Position) {
	g.pos = pos
	g.legal = pos.legalMoves()
	g.check = pos.inCheck()
	g.history = nil
	g.seen = map[string]int{pos.key(): 1}
	g.lastMove = nil
	g.captured = [2][]Piece{}
	g.drawOffer = -1
	g.winner = -1
	g.reason = ""
	g.over = false
}

func (g *ChessGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *ChessGame) MinPlayers() int {
	return Metadata.MinPlayers
}

func (g *ChessGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}

	seat, seated := g.playerIndex[playerID]
	if !seated {
		return false, errors.New("you are not playing")
	}

	switch command.Type {
	case CommandMove:
		var payload MovePayload
		if err := json.Unmarshal(command.Payload, &payload); err != nil {
			return false, err
		}
		return g.handleMove(seat, payload)
	case CommandResign:
		g.finish(1-seat, ReasonResignation)
		return true, nil
	case CommandOfferDraw:
		return g.handleOfferDraw(seat)
	case CommandAcceptDraw:
		if g.drawOffer != 1-seat {
			return false, errors.New("there is no draw offer to accept")
		}
		g.finish(-1, ReasonAgreement)
		return true, nil
	case CommandDeclineDraw:
		if g.drawOffer != 1-seat {
			return false, errors.New("there is no draw offer to decline")
		}
		g.drawOffer = -1
		return false, nil
	default:
		return false, errors.New("unknown command")
	}
}

// Leave gives the game to the opponent
func (g *ChessGame) Leave(playerID gameserver.PlayerID) bool {
	seat, seated := g.playerIndex[playerID]
	if !seated || g.over {
		return g.over
	}
	g.finish(1-seat, ReasonForfeit)
	return true
}

func (g *ChessGame) handleOfferDraw(seat int) (bool, error) {
	switch g.drawOffer {
	case seat:
		return false, errors.New("you already offered a draw")
	case 1 - seat:
		// both sides want it
		g.finish(-1, ReasonAgreement)
		return true, nil
	default:
		g.drawOffer = seat
		return false, nil
	}
}

func (g *ChessGame) handleMove(seat int, payload MovePayload) (bool, error) {
	if Color(seat) != g.pos.turn {
		return false, errors.New("not your turn")
	}

	from, fromOK := parseSquare(payload.From)
	to, toOK := parseSquare(payload.To)
	if !fromOK || !toOK {
		return false, errors.New("no such square")
	}

	promotion, promotionOK := parsePromotion(payload.Promotion)
	if !promotionOK {
		return false, errors.New("cannot promote to that piece")
	}

	move, found := g.findMove(from, to, promotion)
	if !found {
		if promotion == None && g.findsPromotion(from, to) {
			return false, errors.New("choose a piece to promote to")
		}
		return false, errors.New("illegal move")
	}

	notation := g.pos.notation(move, g.legal)

	if taken := g.pieceTaken(move); taken != Empty {
		g.captured[seat] = append(g.captured[seat], taken)
	}

	g.pos = g.pos.apply(move)
	g.lastMove = &move
	g.legal = g.pos.legalMoves()
	g.check = g.pos.inCheck()

	// a move answers a draw offer of the opponent, the player who offered may keep playing
	if g.drawOffer == 1-seat {
		g.drawOffer = -1
	}

	g.seen[g.pos.key()]++

	switch {
	case len(g.legal) == 0 && g.check:
		notation += "#"
		g.finish(seat, ReasonCheckmate)
	case len(g.legal) == 0:
		g.finish(-1, ReasonStalemate)
	case g.pos.insufficientMaterial():
		g.finish(-1, ReasonInsufficient)
	case g.seen[g.pos.key()] >= repetitions:
		g.finish(-1, ReasonRepetition)
	case g.pos.halfmove >= fiftyMoveRule:
		g.finish(-1, ReasonFiftyMoves)
	}

	if g.check && !g.over {
		notation += "+"
	}

	g.history = append(g.history, notation)

	return g.over, nil
}

func (g *ChessGame) finish(winner int, reason string) {
	g.over = true
	g.winner = winner
	g.reason = reason
	g.drawOffer = -1
}

func (g *ChessGame) findMove(from, to int, promotion PieceType) (Move, bool) {
	for _, m := range g.legal {
		if m.From == from && m.To == to && m.Promotion == promotion {
			return m, true
		}
	}
	return Move{}, false
}

func (g *ChessGame) findsPromotion(from, to int) bool {
	for _, m := range g.legal {
		if m.From == from && m.To == to && m.Promotion != None {
			return true
		}
	}
	return false
}

// pieceTaken is the piece the move captures, which for en passant is not the one on the target square
func (g *ChessGame) pieceTaken(m Move) Piece {
	piece := g.pos.board[m.From]

	if taken := g.pos.board[m.To]; taken != Empty {
		return taken
	}

	if piece.Type() == Pawn && fileOf(m.From) != fileOf(m.To) {
		return makePiece(piece.Color().opposite(), Pawn)
	}

	return Empty
}

func parsePromotion(name string) (PieceType, bool) {
	switch strings.ToLower(name) {
	case "":
		return None, true
	case "q":
		return Queen, true
	case "r":
		return Rook, true
	case "b":
		return Bishop, true
	case "n":
		return Knight, true
	default:
		return None, false
	}
}
