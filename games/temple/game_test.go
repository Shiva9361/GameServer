package temple

import (
	"math/rand"
	"testing"

	"github.com/Shiva9361/GameServer/gameserver"
)

func start(count int) *TempleGame {
	players := make([]gameserver.PlayerInfo, count)
	for i := range players {
		players[i].ID = gameserver.PlayerID(string(rune('a' + i)))
		players[i].Nickname = string(rune('A' + i))
	}
	g := NewGame()
	g.Init(players, rand.New(rand.NewSource(1)))
	return g
}

func do(t *testing.T, g *TempleGame, player gameserver.PlayerID, kind gameserver.CommandType, payload string) bool {
	t.Helper()
	finished, err := g.Handle(player, gameserver.Command{Type: kind, Payload: []byte(payload)})
	if err != nil {
		t.Fatalf("%s %s %s: %v", player, kind, payload, err)
	}
	return finished
}

func refuse(t *testing.T, g *TempleGame, player gameserver.PlayerID, kind gameserver.CommandType, payload string) {
	t.Helper()
	if _, err := g.Handle(player, gameserver.Command{Type: kind, Payload: []byte(payload)}); err == nil {
		t.Errorf("%s %s %s was accepted", player, kind, payload)
	}
}

func index(name string) int {
	for i, card := range Cards {
		if card.Name == name {
			return i
		}
	}
	panic(name)
}

// with known cards: a has tiger and crab, b has ox and horse, boar is next
func dealt() *TempleGame {
	g := start(2)
	g.hands = [2][2]int{{index("Tiger"), index("Crab")}, {index("Ox"), index("Horse")}}
	g.spare = index("Boar")
	g.legal = g.board.legalMoves(0, g.hands[0])
	return g
}

func TestCardsAreExchanged(t *testing.T) {
	g := dealt()
	tiger := index("Tiger")
	do(t, g, "a", CommandMove, `{"card":0,"from":{"row":4,"col":0},"to":{"row":2,"col":0}}`)
	if g.hands[0] != [2]int{index("Boar"), index("Crab")} || g.spare != tiger {
		t.Errorf("hand %v, spare %d", g.hands[0], g.spare)
	}
	// the other side sees the cards turned around, horse goes to their left which is our right
	do(t, g, "b", CommandMove, `{"card":10,"from":{"row":0,"col":0},"to":{"row":1,"col":0}}`)
	if g.hands[1] != [2]int{index("Ox"), tiger} {
		t.Errorf("b did not get the tiger: %v", g.hands[1])
	}
}

func TestSecondSeatIsMirrored(t *testing.T) {
	g := dealt()
	var b Board
	b[2][2] = 3
	for _, move := range b.legalMoves(1, [2]int{index("Horse"), index("Horse")}) {
		if move.To == (Square{2, 1}) {
			t.Error("their left is our right")
		}
	}
	refuse(t, g, "a", CommandMove, `{"card":0,"from":{"row":4,"col":0},"to":{"row":3,"col":0}}`)  // tiger goes two
	refuse(t, g, "a", CommandMove, `{"card":11,"from":{"row":4,"col":0},"to":{"row":3,"col":0}}`) // the card of b
	refuse(t, g, "a", CommandPass, `{"card":0}`)
	refuse(t, g, "b", CommandMove, `{"card":11,"from":{"row":0,"col":0},"to":{"row":1,"col":0}}`)
}

func TestBothWaysToWin(t *testing.T) {
	g := dealt()
	g.board = Board{}
	g.board[2][0], g.board[4][2] = 1, 2
	g.board[0][0] = 4
	g.legal = g.board.legalMoves(0, g.hands[0])
	if !do(t, g, "a", CommandMove, `{"card":0,"from":{"row":2,"col":0},"to":{"row":0,"col":0}}`) || g.winner != 0 || g.reason != ReasonMaster {
		t.Errorf("winner %d by %s", g.winner, g.reason)
	}

	g = dealt()
	g.board = Board{}
	g.board[2][2], g.board[0][0] = 2, 4
	g.legal = g.board.legalMoves(0, g.hands[0])
	if !do(t, g, "a", CommandMove, `{"card":0,"from":{"row":2,"col":2},"to":{"row":0,"col":2}}`) || g.winner != 0 || g.reason != ReasonTemple {
		t.Errorf("winner %d by %s", g.winner, g.reason)
	}

	// a student in the temple is not enough
	g = dealt()
	g.board = Board{}
	g.board[2][2], g.board[4][4], g.board[0][0] = 1, 2, 4
	g.legal = g.board.legalMoves(0, g.hands[0])
	if do(t, g, "a", CommandMove, `{"card":0,"from":{"row":2,"col":2},"to":{"row":0,"col":2}}`) {
		t.Error("a student won")
	}
}

func TestPassStillExchangesACard(t *testing.T) {
	g := dealt()
	// every square is taken by their own pieces
	g.board[1] = [Size]int{1, 1, 1, 1, 2}
	g.board[2] = [Size]int{1, 1, 1, 1, 1}
	g.board[0] = [Size]int{1, 1, 1, 1, 1}
	g.board[3] = [Size]int{1, 1, 1, 1, 1}
	g.board[4] = [Size]int{1, 1, 1, 1, 1}
	g.legal = g.board.legalMoves(0, g.hands[0])
	refuse(t, g, "a", CommandPass, `{"card":5}`)
	refuse(t, g, "a", CommandPass, `{}`)
	do(t, g, "a", CommandPass, `{"card":0}`)
	if g.spare != index("Tiger") || g.currentTurn != 1 {
		t.Error("the card was not exchanged")
	}
}

func TestDrawWithoutCaptures(t *testing.T) {
	g := dealt()
	g.quiet = quietLimit - 1
	if !do(t, g, "a", CommandMove, `{"card":0,"from":{"row":4,"col":0},"to":{"row":2,"col":0}}`) || g.winner != -1 {
		t.Error("expected a draw")
	}
}
