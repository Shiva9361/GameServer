package ludo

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

func newTestGame(n int) *LudoGame {
	g := NewGame()
	g.Init(seats(n), rand.New(rand.NewSource(1)))
	return g
}

// ready puts the game right after a roll
func ready(g *LudoGame, seat, dice int) {
	g.currentTurn = seat
	g.dice = dice
	g.turnState = WaitingForMove
}

func piece(g *LudoGame, id string, i int) *Piece {
	return &g.playerStates[gameserver.PlayerID(id)].Pieces[i]
}

// home finishes the first n pieces of a player
func home(g *LudoGame, id string, n int) {
	for i := range n {
		*piece(g, id, i) = Piece{FinishProgress, PieceFinished}
	}
	g.playerStates[gameserver.PlayerID(id)].Finished = n
}

func TestLeavingHomeNeedsASix(t *testing.T) {
	g := newTestGame(2)
	ready(g, 0, 5)
	if moves := g.legalMoves("a"); len(moves) != 0 {
		t.Errorf("no piece can move on a 5, got %v", moves)
	}
	ready(g, 0, 6)
	if moves := g.legalMoves("a"); len(moves) != 4 {
		t.Errorf("all pieces can come out, got %v", moves)
	}
	if _, err := send(g, "a", CommandMove, MovePayload{0}); err != nil {
		t.Fatal(err)
	}
	if p := piece(g, "a", 0); p.state != PieceActive || p.Progress != 0 {
		t.Errorf("the piece should be on the start square: %+v", p)
	}
	if g.currentTurn != 0 || g.turnState != WaitingForRoll {
		t.Error("a six rolls again")
	}
}

func TestRollAndMoveOrder(t *testing.T) {
	g := newTestGame(2)
	if _, err := send(g, "a", CommandMove, MovePayload{0}); err == nil {
		t.Error("moved before rolling")
	}
	if _, err := send(g, "b", CommandRoll, nil); err == nil {
		t.Error("rolled out of turn")
	}
	ready(g, 0, 6)
	if _, err := send(g, "a", CommandRoll, nil); err == nil {
		t.Error("rolled twice")
	}
	for _, i := range []int{-1, 4} {
		if _, err := send(g, "a", CommandMove, MovePayload{i}); err == nil {
			t.Errorf("piece %d does not exist", i)
		}
	}
}

func TestCapture(t *testing.T) {
	g := newTestGame(2)
	*piece(g, "a", 0) = Piece{13, PieceActive} // three squares behind
	*piece(g, "b", 0) = Piece{3, PieceActive}  // on 16
	ready(g, 0, 3)
	send(g, "a", CommandMove, MovePayload{0})
	if p := piece(g, "b", 0); p.state != PieceHome {
		t.Errorf("bob should be back home: %+v", p)
	}
	if g.currentTurn != 0 {
		t.Error("a capture rolls again")
	}

	g = newTestGame(2)
	*piece(g, "a", 0) = Piece{10, PieceActive}
	*piece(g, "b", 0) = Piece{0, PieceActive} // on 13, a safe square
	ready(g, 0, 3)
	send(g, "a", CommandMove, MovePayload{0})
	if p := piece(g, "b", 0); p.state != PieceActive {
		t.Error("captured on a safe square")
	}
	if g.currentTurn != 1 {
		t.Error("the turn should be over")
	}
}

func TestExactRollToFinish(t *testing.T) {
	g := newTestGame(2)
	*piece(g, "a", 0) = Piece{FinishProgress - 2, PieceActive}
	ready(g, 0, 3)
	if moves := g.legalMoves("a"); len(moves) != 0 {
		t.Errorf("3 is too far, got %v", moves)
	}
	ready(g, 0, 2)
	send(g, "a", CommandMove, MovePayload{0})
	if p := piece(g, "a", 0); p.state != PieceFinished {
		t.Errorf("the piece should be done: %+v", p)
	}
}

// the client shows the result from these two fields, it used to wait forever for a winner that was never sent
func TestWinnerIsInTheView(t *testing.T) {
	g := newTestGame(2)
	home(g, "a", 3)
	*piece(g, "a", 3) = Piece{FinishProgress - 2, PieceActive}
	ready(g, 0, 2)
	over, err := send(g, "a", CommandMove, MovePayload{3})
	if !over || err != nil {
		t.Fatal(over, err)
	}
	for _, id := range []gameserver.PlayerID{"a", "b"} {
		if view := g.View(id).(View); !view.GameOver || view.Winner != "alice" {
			t.Errorf("unexpected view: %+v", view)
		}
	}
	if _, err := send(g, "b", CommandRoll, nil); err == nil {
		t.Error("rolled after the end")
	}
}

func TestFinishedPlayersAreSkipped(t *testing.T) {
	g := newTestGame(3)
	home(g, "b", 3)
	*piece(g, "b", 3) = Piece{FinishProgress - 6, PieceActive}
	ready(g, 1, 6)
	if over, _ := send(g, "b", CommandMove, MovePayload{3}); over {
		t.Fatal("two players are still racing")
	}
	if g.currentTurn != 2 {
		t.Errorf("bob is done and has no use for the extra roll, it should be carol's turn, got %d", g.currentTurn)
	}
	g.advanceTurn(false)
	g.advanceTurn(false)
	if g.currentTurn != 2 {
		t.Errorf("bob should be skipped, got %d", g.currentTurn)
	}
}

func TestLeave(t *testing.T) {
	g := newTestGame(3)
	*piece(g, "a", 0) = Piece{20, PieceActive}
	ready(g, 0, 4)
	if g.Leave("a") {
		t.Fatal("two players are left")
	}
	if g.currentTurn != 1 || g.turnState != WaitingForRoll {
		t.Error("it should be bob's roll")
	}
	if p := piece(g, "a", 0); p.state != PieceHome {
		t.Error("the pieces of a player who left are taken off the board")
	}
	if !g.Leave("c") || g.View("b").(View).Winner != "bob" {
		t.Error("bob is the last one left")
	}

	// whoever finished first stays the winner when the others give up
	g = newTestGame(3)
	home(g, "a", 4)
	g.finished = []gameserver.PlayerID{"a"}
	g.currentTurn = 1
	if g.Leave("a") {
		t.Error("the race for second place goes on")
	}
	if !g.Leave("b") || g.View("c").(View).Winner != "alice" {
		t.Error("alice won")
	}
}
