package checkers

import (
	"encoding/json"
	"math/rand"
	"testing"

	"github.com/Shiva9361/GameServer/gameserver"
)

func send(g gameserver.Game, id string, kind gameserver.CommandType, payload any) (bool, error) {
	data, _ := json.Marshal(payload)
	return g.Handle(gameserver.PlayerID(id), gameserver.Command{Type: kind, Payload: data})
}

func seats(n int) []gameserver.PlayerInfo {
	return []gameserver.PlayerInfo{{ID: "a", Nickname: "alice"}, {ID: "b", Nickname: "bob"}, {ID: "c", Nickname: "carol"}, {ID: "d", Nickname: "dave"}}[:n]
}

// arrange sets up a position with the given seat to move
func arrange(seat int, pieces map[Square]Piece) *CheckersGame {
	g := NewGame()
	g.Init(seats(2), rand.New(rand.NewSource(1)))
	g.board = Board{}
	for at, piece := range pieces {
		g.board[at.Row][at.Col] = piece
	}
	g.currentTurn = seat
	g.legal = g.board.legalMoves(seat)
	return g
}

func move(g *CheckersGame, id string, from, to Square) (bool, error) {
	return send(g, id, CommandMove, MovePayload{From: from, To: to})
}

func TestStart(t *testing.T) {
	g := NewGame()
	g.Init(seats(2), rand.New(rand.NewSource(1)))
	if g.board.count(0) != 12 || g.board.count(1) != 12 {
		t.Fatal("both sides start with 12 pieces")
	}
	if len(g.legal) != 7 {
		t.Fatalf("there are 7 opening moves, got %v", g.legal)
	}
	if _, err := move(g, "b", Square{2, 1}, Square{3, 0}); err == nil {
		t.Error("seat 1 moved first")
	}
	if _, err := move(g, "a", Square{5, 0}, Square{3, 2}); err == nil {
		t.Error("jumped over nothing")
	}
	if _, err := move(g, "a", Square{5, 0}, Square{4, 1}); err != nil {
		t.Error(err)
	}
}

func TestMenDoNotMoveBackwards(t *testing.T) {
	g := arrange(0, map[Square]Piece{{4, 3}: Man0, {0, 1}: Man1})
	if _, err := move(g, "a", Square{4, 3}, Square{5, 4}); err == nil {
		t.Error("a man moved backwards")
	}
	g = arrange(0, map[Square]Piece{{4, 3}: King0, {0, 1}: Man1})
	if _, err := move(g, "a", Square{4, 3}, Square{5, 4}); err != nil {
		t.Error("a king can move backwards")
	}
}

func TestCaptureIsForced(t *testing.T) {
	g := arrange(0, map[Square]Piece{{5, 2}: Man0, {4, 3}: Man1, {7, 0}: Man0, {0, 1}: Man1})
	if _, err := move(g, "a", Square{7, 0}, Square{6, 1}); err == nil {
		t.Fatal("a capture was ignored")
	}
	if _, err := move(g, "a", Square{5, 2}, Square{3, 4}); err != nil {
		t.Fatal(err)
	}
	if g.board[4][3] != Empty || g.board.count(1) != 1 {
		t.Error("the jumped piece is still there")
	}
	if g.currentTurn != 1 {
		t.Error("the turn should have ended")
	}
}

func TestMultiJump(t *testing.T) {
	g := arrange(0, map[Square]Piece{{7, 0}: Man0, {6, 1}: Man1, {4, 3}: Man1, {7, 6}: Man0, {0, 7}: Man1})
	if _, err := move(g, "a", Square{7, 0}, Square{5, 2}); err != nil {
		t.Fatal(err)
	}
	if g.currentTurn != 0 || g.chain == nil || *g.chain != (Square{5, 2}) {
		t.Fatal("the same piece has to go on")
	}
	if _, err := move(g, "a", Square{7, 6}, Square{6, 5}); err == nil {
		t.Error("another piece moved in the middle of a jump")
	}
	if _, err := move(g, "b", Square{0, 7}, Square{1, 6}); err == nil {
		t.Error("the opponent moved in the middle of a jump")
	}
	if _, err := move(g, "a", Square{5, 2}, Square{3, 4}); err != nil {
		t.Fatal(err)
	}
	if g.currentTurn != 1 || g.chain != nil {
		t.Error("the turn should be over")
	}
}

func TestCrowningEndsTheTurn(t *testing.T) {
	// after landing on row 0 a king could jump (1,4), but it was only just crowned
	g := arrange(0, map[Square]Piece{{2, 1}: Man0, {1, 2}: Man1, {1, 4}: Man1})
	if _, err := move(g, "a", Square{2, 1}, Square{0, 3}); err != nil {
		t.Fatal(err)
	}
	if g.board[0][3] != King0 {
		t.Error("not crowned")
	}
	if g.currentTurn != 1 {
		t.Error("crowning ends the turn")
	}
}

func TestEndings(t *testing.T) {
	g := arrange(0, map[Square]Piece{{5, 2}: Man0, {4, 3}: Man1})
	if over, err := move(g, "a", Square{5, 2}, Square{3, 4}); !over || err != nil || g.reason != ReasonNoPieces || g.winner != 0 {
		t.Errorf("capturing the last piece wins: %v %v %q", over, err, g.reason)
	}

	// the man in the corner is stuck behind two pieces that are backed up
	g = arrange(0, map[Square]Piece{{5, 0}: Man1, {7, 2}: Man0, {6, 1}: Man0, {4, 3}: Man0})
	if over, err := move(g, "a", Square{4, 3}, Square{3, 4}); !over || err != nil || g.reason != ReasonBlocked || g.winner != 0 {
		t.Errorf("a player without a move loses: %v %v %q", over, err, g.reason)
	}

	g = arrange(0, map[Square]Piece{{7, 0}: King0, {0, 7}: King1, {0, 1}: Man1})
	g.quiet = quietLimit - 1
	if over, err := move(g, "a", Square{7, 0}, Square{6, 1}); !over || err != nil || g.reason != ReasonDraw || g.winner != -1 {
		t.Errorf("expected a draw: %v %v %q", over, err, g.reason)
	}
}

func TestOnlyTheMoverSeesMoves(t *testing.T) {
	g := NewGame()
	g.Init(seats(2), nil)
	if len(g.View("a").(View).LegalMoves) == 0 || len(g.View("b").(View).LegalMoves) != 0 {
		t.Error("legal moves belong in the view of the player to move")
	}
}
