package ludo

import (
	"encoding/json"
	"errors"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandRoll gameserver.CommandType = "roll"
	CommandMove gameserver.CommandType = "move"
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "ludo",
		Name:       "Ludo",
		Tagline:    "Classic board game for 2-4 players",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 4,
		Accent:     "#FF0000",
	}
)

type TurnState int

const (
	WaitingForRoll TurnState = iota
	WaitingForMove
)

type MovePayload struct {
	Piece int `json:"piece"`
}

type PieceState int

const (
	PieceHome PieceState = iota
	PieceActive
	PieceFinished
)

type Piece struct {
	Progress int
	state    PieceState
}

type PlayerState struct {
	Pieces   [4]Piece
	Finished int
}

type LudoGame struct {
	rng *rand.Rand

	players []gameserver.PlayerInfo

	playerIndex map[gameserver.PlayerID]int

	currentTurn int

	turnState TurnState

	dice int

	playerStates map[gameserver.PlayerID]*PlayerState

	finished []gameserver.PlayerID
}

func NewGame() *LudoGame {
	return &LudoGame{}
}

func (g *LudoGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	g.rng = rng
	g.players = players
	g.currentTurn = 0
	g.dice = 0
	g.turnState = WaitingForRoll
	g.playerStates = make(map[gameserver.PlayerID]*PlayerState)
	g.playerIndex = make(map[gameserver.PlayerID]int)
	for i, player := range players {
		g.playerStates[player.ID] = &PlayerState{
			Pieces: [4]Piece{
				{Progress: 0, state: PieceHome},
				{Progress: 0, state: PieceHome},
				{Progress: 0, state: PieceHome},
				{Progress: 0, state: PieceHome},
			},
			Finished: 0,
		}
		g.playerIndex[player.ID] = i
	}
	g.finished = []gameserver.PlayerID{}
}

func (g *LudoGame) MaxPlayers() int {
	return 4
}

func (g *LudoGame) MinPlayers() int {
	return 2
}

func (g *LudoGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {

	if g.currentPlayer() != playerID {
		return false, errors.New("not your turn")
	}

	switch command.Type {
	case CommandRoll:
		return false, g.handleRoll(playerID) // not possible to finish on roll lol
	case CommandMove:
		var payload MovePayload
		if err := json.Unmarshal(command.Payload, &payload); err != nil {
			return false, err
		}
		return g.handleMove(playerID, payload.Piece)
	default:
		return false, errors.New("unknown command")
	}
}

func (g *LudoGame) handleRoll(playerID gameserver.PlayerID) error {
	if g.turnState != WaitingForRoll {
		return errors.New("not waiting for roll")
	}
	g.dice = g.rng.Intn(6) + 1
	legalMoves := g.legalMoves(playerID)
	if len(legalMoves) == 0 {
		g.advanceTurn(false)
	} else {
		g.turnState = WaitingForMove
	}
	return nil
}

func (g *LudoGame) handleMove(playerID gameserver.PlayerID, piece int) (bool, error) {
	if g.turnState != WaitingForMove {
		return false, errors.New("not waiting for move")
	}
	legalMoves := g.legalMoves(playerID)
	moveIsLegal := false
	for _, m := range legalMoves {
		if m == piece {
			moveIsLegal = true
			break
		}
	}
	if !moveIsLegal {
		return false, errors.New("illegal move")
	}

	state := g.playerStates[playerID]
	p := &state.Pieces[piece]

	switch p.state {
	case PieceHome:
		p.state = PieceActive
		p.Progress = 0
	case PieceActive:
		p.Progress += g.dice
		if p.Progress == FinishProgress {
			p.state = PieceFinished
			state.Finished++
			if state.Finished == PiecesPerPlayer {
				g.finished = append(g.finished, playerID)
				if len(g.finished) == len(g.players)-1 {
					return true, nil
				}
			}
		}
	}

	captured := g.capture(playerID, p)

	extraTurn := captured || g.dice == 6
	g.advanceTurn(extraTurn)
	return false, nil
}

func (g *LudoGame) legalMoves(playerID gameserver.PlayerID) []int {
	state := g.playerStates[playerID]
	var moves []int
	for i, piece := range state.Pieces {
		if piece.state == PieceHome && g.dice == 6 {
			moves = append(moves, i)
		} else if piece.state == PieceActive {
			if piece.Progress+g.dice <= FinishProgress {
				moves = append(moves, i)
			}
		}
	}
	return moves
}

func (g *LudoGame) advanceTurn(extraTurn bool) {
	if !extraTurn {
		g.currentTurn = (g.currentTurn + 1) % len(g.players)
	}
	g.turnState = WaitingForRoll
}
func (g *LudoGame) currentPlayer() gameserver.PlayerID {
	return g.players[g.currentTurn].ID
}

func (g *LudoGame) capture(playerID gameserver.PlayerID, piece *Piece) bool {
	if piece.Progress >= MainTrackLength {
		return false
	}

	square := boardSquare(g.playerIndex[playerID], piece.Progress)

	if square == -1 {
		return false
	}

	if SafeSquares[square] {
		return false
	}

	for otherPlayerID, state := range g.playerStates {
		if otherPlayerID == playerID {
			continue
		}

		for i := range state.Pieces {
			otherPiece := &state.Pieces[i]
			if otherPiece.state == PieceActive && boardSquare(g.playerIndex[otherPlayerID], otherPiece.Progress) == square {
				otherPiece.state = PieceHome
				otherPiece.Progress = 0
				return true
			}
		}
	}
	return false
}
