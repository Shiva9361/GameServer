package lucky

import (
	"fmt"
	"math/rand"
	"testing"

	"github.com/Shiva9361/GameServer/gameserver"
)

func start(count int) *LuckyGame {
	players := make([]gameserver.PlayerInfo, count)
	for i := range players {
		players[i].ID = gameserver.PlayerID(string(rune('a' + i)))
		players[i].Nickname = string(rune('A' + i))
	}
	g := NewGame()
	g.Init(players, rand.New(rand.NewSource(1)))
	return g
}

func do(t *testing.T, g *LuckyGame, player gameserver.PlayerID, kind gameserver.CommandType, payload string) bool {
	t.Helper()
	finished, err := g.Handle(player, gameserver.Command{Type: kind, Payload: []byte(payload)})
	if err != nil {
		t.Fatalf("%s %s %s: %v", player, kind, payload, err)
	}
	return finished
}

func refuse(t *testing.T, g *LuckyGame, player gameserver.PlayerID, kind gameserver.CommandType, payload string) {
	t.Helper()
	if _, err := g.Handle(player, gameserver.Command{Type: kind, Payload: []byte(payload)}); err == nil {
		t.Errorf("%s %s %s was accepted", player, kind, payload)
	}
}

// table puts the players in the middle of a round, the first card is drawn first
func table(count int, deck ...Card) *LuckyGame {
	g := start(count)
	for _, h := range g.hands {
		h.status, h.numbers, h.extras, h.chance = Active, nil, nil, false
	}
	g.tasks, g.discard, g.phase, g.turn, g.dealer = nil, nil, PhasePlay, 0, 0
	g.deck = nil
	for i := len(deck) - 1; i >= 0; i-- {
		g.deck = append(g.deck, deck[i])
	}
	return g
}

func TestDeck(t *testing.T) {
	deck := newDeck()
	count := map[Card]int{}
	for _, card := range deck {
		count[card]++
	}
	if len(deck) != 94 || count["12"] != 12 || count["1"] != 1 || count["0"] != 1 || count[Freeze] != 3 || count[Double] != 1 {
		t.Errorf("%d cards: %v", len(deck), count)
	}
}

func TestPoints(t *testing.T) {
	for _, c := range []struct {
		numbers, extras []Card
		want            int
	}{
		{[]Card{"12", "11", "5"}, []Card{"+4"}, 32},
		{[]Card{"12", "11", "5"}, []Card{"+10", Double}, 66}, // the bonus is not doubled
		{nil, []Card{"+10", Double}, 10},
		{[]Card{"0", "1", "2", "3", "4", "5", "6"}, nil, 21 + 15},
	} {
		if got := points(c.numbers, c.extras); got != c.want {
			t.Errorf("%v %v: %d instead of %d", c.numbers, c.extras, got, c.want)
		}
	}
}

func TestBustAndStay(t *testing.T) {
	g := table(2, "8", "5", "8")
	refuse(t, g, "a", CommandStay, ``)
	refuse(t, g, "b", CommandHit, ``)
	do(t, g, "a", CommandHit, ``)
	do(t, g, "b", CommandHit, ``)
	do(t, g, "a", CommandHit, ``)
	if g.hands[0].status != Bust || g.current() != 1 {
		t.Errorf("%+v", g.hands[0])
	}
	do(t, g, "b", CommandStay, ``)
	if g.phase != PhaseScored || g.hands[0].total != 0 || g.hands[1].total != 5 {
		t.Errorf("phase %s, %d and %d", g.phase, g.hands[0].total, g.hands[1].total)
	}
	refuse(t, g, "a", CommandDeal, ``) // the deal goes round
	do(t, g, "b", CommandDeal, ``)
	if g.round != 2 {
		t.Error("no new round")
	}
}

func TestSecondChance(t *testing.T) {
	g := table(2, "8", "8")
	g.hands[0].chance = true
	do(t, g, "a", CommandHit, ``)
	g.turn = 0
	do(t, g, "a", CommandHit, ``)
	if h := g.hands[0]; h.status != Active || h.chance || len(h.numbers) != 1 {
		t.Errorf("%+v", h)
	}

	// the second one is given away, nobody to choose from with two players
	g = table(2, Chance)
	g.hands[0].chance = true
	do(t, g, "a", CommandHit, ``)
	if !g.hands[1].chance {
		t.Error("b did not get it")
	}
	// and thrown away when everybody has one
	g = table(2, Chance)
	g.hands[0].chance, g.hands[1].chance = true, true
	do(t, g, "a", CommandHit, ``)
	if len(g.discard) != 1 || g.current() != 1 {
		t.Error("it was not discarded")
	}
}

func TestFreeze(t *testing.T) {
	g := table(3, "8", Freeze)
	do(t, g, "a", CommandHit, ``)
	do(t, g, "b", CommandHit, ``)
	if g.phase != PhaseTarget || g.current() != 1 {
		t.Fatalf("phase %s", g.phase)
	}
	refuse(t, g, "b", CommandHit, ``)
	refuse(t, g, "b", CommandTarget, `{}`)
	refuse(t, g, "b", CommandTarget, `{"seat":9}`)
	do(t, g, "b", CommandTarget, `{"seat":0}`)
	if g.hands[0].status != Frozen || g.current() != 2 {
		t.Errorf("a is %s, turn %d", g.hands[0].status, g.current())
	}
}

func TestFlipThree(t *testing.T) {
	// the freeze in the middle waits for the third card
	g := table(3, FlipThree, "3", Freeze, "4", "9")
	do(t, g, "a", CommandHit, ``)
	do(t, g, "a", CommandTarget, `{"seat":1}`)
	if g.phase != PhaseTarget || g.current() != 1 || len(g.hands[1].numbers) != 2 {
		t.Fatalf("phase %s, turn %d, %v", g.phase, g.current(), g.hands[1].numbers)
	}
	do(t, g, "b", CommandTarget, `{"seat":2}`)
	if g.hands[2].status != Frozen || g.current() != 1 {
		t.Errorf("c is %s, turn %d", g.hands[2].status, g.current())
	}

	// a bust stops it and drops what waited
	g = table(3, FlipThree, "3", Freeze, "3", "9")
	do(t, g, "a", CommandHit, ``)
	do(t, g, "a", CommandTarget, `{"seat":0}`)
	if g.hands[0].status != Bust || g.phase != PhasePlay || g.current() != 1 || len(g.deck) != 1 {
		t.Errorf("a is %s, phase %s", g.hands[0].status, g.phase)
	}
}

func TestSevenEndsTheRound(t *testing.T) {
	g := table(2, "7")
	g.hands[0].numbers = []Card{"1", "2", "3", "4", "5", "6"}
	g.hands[1].numbers = []Card{"12"}
	do(t, g, "a", CommandHit, ``)
	if g.phase != PhaseScored || g.hands[0].total != 28+15 || g.hands[1].total != 12 {
		t.Errorf("phase %s, %d and %d", g.phase, g.hands[0].total, g.hands[1].total)
	}
}

func TestTwoHundred(t *testing.T) {
	g := table(2)
	g.hands[0].total, g.hands[1].total = 195, 196
	g.hands[0].numbers, g.hands[1].numbers = []Card{"10"}, []Card{"9"}
	do(t, g, "a", CommandStay, ``)
	do(t, g, "b", CommandStay, ``)
	if g.over {
		t.Fatal("a tie needs another round")
	}

	g = table(2)
	g.hands[0].total, g.hands[1].total = 195, 196
	g.hands[0].numbers, g.hands[1].numbers = []Card{"10"}, []Card{"12"}
	do(t, g, "a", CommandStay, ``)
	if !do(t, g, "b", CommandStay, ``) || g.winner != 1 {
		t.Errorf("winner %d", g.winner)
	}
}

// the 94 cards are always somewhere, whatever the players do
func TestCardsAreConserved(t *testing.T) {
	rng := rand.New(rand.NewSource(5))
	for seed := range 60 {
		g := start(2 + seed%7)
		for !g.over {
			total := len(g.deck) + len(g.discard)
			for _, h := range g.hands {
				total += len(h.numbers) + len(h.extras)
				if h.chance {
					total++
				}
			}
			for _, open := range g.tasks {
				total += len(open.aside)
				if open.card != "" {
					total++
				}
			}
			if g.phase == PhaseTarget {
				total++
			}
			if total != 94 {
				t.Fatalf("%d cards in round %d", total, g.round)
			}

			seat := g.current()
			if seed%3 == 0 && rng.Intn(80) == 0 {
				g.Leave(g.players[seat].ID)
				continue
			}
			commands := []gameserver.Command{{Type: CommandHit}, {Type: CommandDeal}, {Type: CommandStay},
				{Type: CommandTarget, Payload: []byte(fmt.Sprintf(`{"seat":%d}`, rng.Intn(len(g.hands))))}}
			g.Handle(g.players[seat].ID, commands[rng.Intn(len(commands))])
		}
	}
}
