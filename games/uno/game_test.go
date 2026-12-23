package uno

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"strings"
	"testing"

	"github.com/Shiva9361/GameServer/gameserver"
)

func newTestGame(n int) (*UnoGame, []gameserver.PlayerID) {
	players := make([]gameserver.PlayerInfo, n)
	ids := make([]gameserver.PlayerID, n)
	for i := range players {
		ids[i] = gameserver.PlayerID(fmt.Sprintf("p%d", i))
		players[i] = gameserver.PlayerInfo{ID: ids[i], Nickname: fmt.Sprintf("player%d", i)}
	}

	g := NewGame()
	g.Init(players, rand.New(rand.NewSource(1)))
	return g, ids
}

// arrange puts the game into a known state, seat 0 to play clockwise
func arrange(g *UnoGame, top Card, hands ...[]Card) {
	g.discardPile = []Card{top}
	g.currentColor = top.Color
	g.hands = hands
	g.currentTurn = 0
	g.direction = 1
	g.turnState = WaitingForPlay
	g.drawnIndex = -1
	g.winner = -1
	g.over = false
}

func c(color Color, value Value) Card {
	return Card{Color: color, Value: value}
}

func play(g *UnoGame, id gameserver.PlayerID, index int, color Color) (bool, error) {
	payload, _ := json.Marshal(PlayPayload{Card: index, Color: color})
	return g.Handle(id, gameserver.Command{Type: CommandPlay, Payload: payload})
}

func command(g *UnoGame, id gameserver.PlayerID, t gameserver.CommandType) (bool, error) {
	return g.Handle(id, gameserver.Command{Type: t})
}

func filler(n int) []Card {
	cards := make([]Card, n)
	for i := range cards {
		cards[i] = c(Blue, "1")
	}
	return cards
}

func TestDeck(t *testing.T) {
	deck := newDeck()

	if len(deck) != DeckSize {
		t.Fatalf("deck has %d cards, want %d", len(deck), DeckSize)
	}

	counts := map[Card]int{}
	for _, card := range deck {
		counts[card]++
	}

	for _, color := range Colors {
		if counts[c(color, "0")] != 1 {
			t.Errorf("%s 0 should appear once, got %d", color, counts[c(color, "0")])
		}
		for n := '1'; n <= '9'; n++ {
			if got := counts[c(color, Value(string(n)))]; got != 2 {
				t.Errorf("%s %c should appear twice, got %d", color, n, got)
			}
		}
		for _, action := range []Value{Skip, Reverse, DrawTwo} {
			if got := counts[c(color, action)]; got != 2 {
				t.Errorf("%s %s should appear twice, got %d", color, action, got)
			}
		}
	}

	if counts[c(Wild, WildCard)] != 4 || counts[c(Wild, WildFour)] != 4 {
		t.Errorf("expected four wild and four wild draw four, got %d and %d", counts[c(Wild, WildCard)], counts[c(Wild, WildFour)])
	}
}

func TestInitDeals(t *testing.T) {
	for n := Metadata.MinPlayers; n <= Metadata.MaxPlayers; n++ {
		g, _ := newTestGame(n)

		total := len(g.drawPile) + len(g.discardPile)
		for seat, hand := range g.hands {
			// the starting card can be a draw two for the first player
			if len(hand) < HandSize {
				t.Errorf("%d players: seat %d has %d cards", n, seat, len(hand))
			}
			total += len(hand)
		}

		if total != DeckSize {
			t.Errorf("%d players: %d cards in play, want %d", n, total, DeckSize)
		}
		if top := g.discardPile[0]; top.Value == WildFour {
			t.Errorf("%d players: a wild draw four cannot start the discard pile", n)
		}
		if !validColor(g.currentColor) {
			t.Errorf("%d players: invalid starting colour %q", n, g.currentColor)
		}
	}
}

func TestStartingCardEffects(t *testing.T) {
	setup := func(top Card) *UnoGame {
		g, _ := newTestGame(3)
		arrange(g, c(Red, "0"), filler(7), filler(7), filler(7))
		g.drawPile = []Card{c(Green, "4"), c(Blue, "2"), c(Blue, "3"), top}
		g.discardPile = nil
		g.flipStartingCard()
		return g
	}

	if g := setup(c(Red, Skip)); g.currentTurn != 1 {
		t.Errorf("skip: first player should be skipped, turn is %d", g.currentTurn)
	}

	if g := setup(c(Red, Reverse)); g.direction != -1 || g.currentTurn != 2 {
		t.Errorf("reverse: dealer should play first counter clockwise, got seat %d direction %d", g.currentTurn, g.direction)
	}

	if g := setup(c(Red, DrawTwo)); len(g.hands[0]) != 9 || g.currentTurn != 1 {
		t.Errorf("draw two: first player should draw 2 and be skipped, got %d cards, turn %d", len(g.hands[0]), g.currentTurn)
	}

	if g := setup(c(Red, "5")); g.currentTurn != 0 || g.currentColor != Red {
		t.Errorf("number: first player plays on red, got seat %d colour %s", g.currentTurn, g.currentColor)
	}

	if g := setup(c(Wild, WildCard)); g.currentTurn != 0 || !validColor(g.currentColor) {
		t.Errorf("wild: a colour should have been picked, got %q", g.currentColor)
	}

	g, _ := newTestGame(3)
	arrange(g, c(Red, "0"), filler(7), filler(7), filler(7))
	g.drawPile = []Card{c(Green, "4"), c(Wild, WildFour)}
	g.discardPile = nil
	g.flipStartingCard()
	if g.discardPile[0].Value == WildFour {
		t.Error("a wild draw four must be shuffled back instead of starting the game")
	}
}

func TestPlayMatching(t *testing.T) {
	g, ids := newTestGame(3)
	arrange(g, c(Red, "5"),
		[]Card{c(Blue, "9"), c(Red, "2"), c(Blue, "5"), c(Green, "7")},
		filler(7), filler(7))

	if _, err := play(g, ids[0], 0, ""); err == nil {
		t.Fatal("blue 9 on red 5 should be rejected")
	}
	if g.currentTurn != 0 || len(g.hands[0]) != 4 {
		t.Fatal("a rejected play must not change the game")
	}
	if _, err := play(g, ids[0], 7, ""); err == nil {
		t.Fatal("playing a card that is not in the hand should be rejected")
	}
	if _, err := play(g, ids[1], 0, ""); err == nil {
		t.Fatal("playing out of turn should be rejected")
	}

	// same number, other colour
	if _, err := play(g, ids[0], 2, ""); err != nil {
		t.Fatalf("blue 5 on red 5 should be allowed: %v", err)
	}
	if g.currentColor != Blue || g.currentTurn != 1 {
		t.Fatalf("expected blue and seat 1 to play, got %s and seat %d", g.currentColor, g.currentTurn)
	}
	if got := len(g.hands[0]); got != 3 {
		t.Fatalf("played card should leave the hand, %d cards left", got)
	}

	// same colour, other number
	g.currentTurn = 0
	g.discardPile = []Card{c(Red, "8")}
	g.currentColor = Red
	if _, err := play(g, ids[0], 1, ""); err != nil {
		t.Fatalf("red 2 on red 8 should be allowed: %v", err)
	}
}

func TestSkip(t *testing.T) {
	g, ids := newTestGame(3)
	arrange(g, c(Red, "5"), []Card{c(Red, Skip), c(Red, "1")}, filler(7), filler(7))

	if _, err := play(g, ids[0], 0, ""); err != nil {
		t.Fatal(err)
	}
	if g.currentTurn != 2 {
		t.Fatalf("seat 1 should be skipped, seat %d is to play", g.currentTurn)
	}
}

func TestReverse(t *testing.T) {
	g, ids := newTestGame(3)
	arrange(g, c(Red, "5"), []Card{c(Red, Reverse), c(Red, "1")}, filler(7), []Card{c(Red, "3"), c(Blue, "1")})

	if _, err := play(g, ids[0], 0, ""); err != nil {
		t.Fatal(err)
	}
	if g.direction != -1 || g.currentTurn != 2 {
		t.Fatalf("play should go back to seat 2, got seat %d direction %d", g.currentTurn, g.direction)
	}

	// and it keeps going that way
	if _, err := play(g, ids[2], 0, ""); err != nil {
		t.Fatal(err)
	}
	if g.currentTurn != 1 {
		t.Fatalf("expected seat 1 after seat 2 in reverse, got seat %d", g.currentTurn)
	}

	// with two players a reverse is a skip
	g, ids = newTestGame(2)
	arrange(g, c(Red, "5"), []Card{c(Red, Reverse), c(Red, "1")}, filler(7))
	if _, err := play(g, ids[0], 0, ""); err != nil {
		t.Fatal(err)
	}
	if g.currentTurn != 0 {
		t.Fatalf("reverse with two players should give the turn back, seat %d is to play", g.currentTurn)
	}
}

func TestDrawTwo(t *testing.T) {
	g, ids := newTestGame(3)
	arrange(g, c(Red, "5"), []Card{c(Red, DrawTwo), c(Red, "1")}, filler(7), filler(7))
	g.drawPile = filler(10)

	if _, err := play(g, ids[0], 0, ""); err != nil {
		t.Fatal(err)
	}
	if len(g.hands[1]) != 9 {
		t.Fatalf("seat 1 should have drawn 2 cards, has %d", len(g.hands[1]))
	}
	if g.currentTurn != 2 {
		t.Fatalf("seat 1 should be skipped, seat %d is to play", g.currentTurn)
	}
}

func TestDrawCardsDoNotStack(t *testing.T) {
	g, ids := newTestGame(3)
	arrange(g, c(Red, "5"), []Card{c(Red, DrawTwo), c(Red, "1")}, []Card{c(Red, DrawTwo), c(Red, "2")}, filler(7))
	g.drawPile = filler(10)

	if _, err := play(g, ids[0], 0, ""); err != nil {
		t.Fatal(err)
	}
	// the victim is skipped, it never gets the chance to answer with its own draw two
	if _, err := play(g, ids[1], 0, ""); err == nil {
		t.Fatal("the player who has to draw cannot play")
	}
}

func TestWildNeedsColour(t *testing.T) {
	g, ids := newTestGame(3)
	arrange(g, c(Red, "5"), []Card{c(Wild, WildCard), c(Red, "1")}, filler(7), filler(7))

	if _, err := play(g, ids[0], 0, ""); err == nil {
		t.Fatal("a wild card without a colour should be rejected")
	}
	if _, err := play(g, ids[0], 0, Wild); err == nil {
		t.Fatal("wild is not a colour to choose")
	}
	if _, err := play(g, ids[0], 0, Green); err != nil {
		t.Fatal(err)
	}
	if g.currentColor != Green || g.currentTurn != 1 {
		t.Fatalf("expected green and seat 1 to play, got %s and seat %d", g.currentColor, g.currentTurn)
	}

	// the chosen colour is what has to be matched
	if _, err := play(g, ids[1], 0, ""); err == nil {
		t.Fatal("blue 1 should not match a green wild")
	}
}

func TestWildFour(t *testing.T) {
	g, ids := newTestGame(3)
	arrange(g, c(Red, "5"), []Card{c(Wild, WildFour), c(Red, "1")}, filler(7), filler(7))
	g.drawPile = filler(10)

	if _, err := play(g, ids[0], 0, Yellow); err != nil {
		t.Fatal(err)
	}
	if len(g.hands[1]) != 11 || g.currentTurn != 2 || g.currentColor != Yellow {
		t.Fatalf("expected seat 1 to draw 4 and lose the turn, got %d cards, seat %d, colour %s", len(g.hands[1]), g.currentTurn, g.currentColor)
	}
}

func TestDrawUnplayableEndsTurn(t *testing.T) {
	g, ids := newTestGame(3)
	arrange(g, c(Red, "5"), []Card{c(Blue, "9")}, filler(7), filler(7))
	g.drawPile = []Card{c(Blue, "3")}

	if _, err := command(g, ids[0], CommandDraw); err != nil {
		t.Fatal(err)
	}
	if len(g.hands[0]) != 2 || g.currentTurn != 1 || g.turnState != WaitingForPlay {
		t.Fatalf("expected the turn to move on after drawing a dud, got %d cards, seat %d", len(g.hands[0]), g.currentTurn)
	}
}

func TestDrawPlayableCanBePlayedOrKept(t *testing.T) {
	newGame := func() (*UnoGame, []gameserver.PlayerID) {
		g, ids := newTestGame(3)
		// the red 2 could be played right now, but once a card was drawn only that card may be played
		arrange(g, c(Red, "5"), []Card{c(Red, "2"), c(Blue, "8")}, filler(7), filler(7))
		g.drawPile = []Card{c(Red, "9")}
		return g, ids
	}

	g, ids := newGame()
	if _, err := command(g, ids[0], CommandPass); err == nil {
		t.Fatal("passing before drawing should be rejected")
	}
	if _, err := command(g, ids[0], CommandDraw); err != nil {
		t.Fatal(err)
	}
	if g.currentTurn != 0 || g.turnState != WaitingForPlayOrPass {
		t.Fatal("a playable card should leave the player to decide")
	}
	if _, err := command(g, ids[0], CommandDraw); err == nil {
		t.Fatal("drawing twice should be rejected")
	}

	view := g.View(ids[0]).(View)
	if len(view.Playable) != 1 || view.Playable[0] != 2 || !view.CanPass {
		t.Fatalf("only the drawn card should be playable, got %v canPass=%v", view.Playable, view.CanPass)
	}

	if _, err := play(g, ids[0], 0, ""); err == nil {
		t.Fatal("playing a different card after drawing should be rejected")
	}
	if _, err := play(g, ids[0], 2, ""); err != nil {
		t.Fatalf("playing the drawn card should be allowed: %v", err)
	}
	if g.currentTurn != 1 {
		t.Fatalf("expected seat 1 next, got seat %d", g.currentTurn)
	}

	// keep it instead
	g, ids = newGame()
	command(g, ids[0], CommandDraw)
	if _, err := command(g, ids[0], CommandPass); err != nil {
		t.Fatal(err)
	}
	if g.currentTurn != 1 || len(g.hands[0]) != 3 || g.turnState != WaitingForPlay {
		t.Fatalf("passing should keep the card and move on, got %d cards, seat %d", len(g.hands[0]), g.currentTurn)
	}
}

func TestReshuffle(t *testing.T) {
	g, ids := newTestGame(2)
	arrange(g, c(Red, "5"), []Card{c(Blue, "9")}, filler(7))
	g.drawPile = nil
	g.discardPile = []Card{c(Green, "1"), c(Green, "2"), c(Yellow, "3"), c(Yellow, "4"), c(Red, "5")}

	if _, err := command(g, ids[0], CommandDraw); err != nil {
		t.Fatal(err)
	}
	if len(g.hands[0]) != 2 {
		t.Fatalf("the draw should have worked after a reshuffle, hand has %d cards", len(g.hands[0]))
	}
	if len(g.discardPile) != 1 || g.discardPile[0] != c(Red, "5") {
		t.Fatalf("only the top card should stay on the discard pile, got %v", g.discardPile)
	}
	if len(g.drawPile) != 3 {
		t.Fatalf("expected 3 cards left to draw, got %d", len(g.drawPile))
	}
}

func TestDrawWithNothingLeftPasses(t *testing.T) {
	g, ids := newTestGame(2)
	arrange(g, c(Red, "5"), []Card{c(Blue, "9")}, filler(7))
	g.drawPile = nil

	if _, err := command(g, ids[0], CommandDraw); err != nil {
		t.Fatal(err)
	}
	if g.currentTurn != 1 {
		t.Fatal("with no cards left the turn should move on instead of getting stuck")
	}
}

func TestWin(t *testing.T) {
	g, ids := newTestGame(3)
	arrange(g, c(Red, "5"), []Card{c(Red, "1")}, filler(7), filler(7))

	finished, err := play(g, ids[0], 0, "")
	if err != nil || !finished {
		t.Fatalf("playing the last card should finish the game, finished=%v err=%v", finished, err)
	}

	view := g.View(ids[1]).(View)
	if !view.GameOver || view.Winner != "player0" {
		t.Fatalf("unexpected result: over=%v winner=%q", view.GameOver, view.Winner)
	}
	if len(view.Playable) != 0 {
		t.Fatalf("nothing is playable after the game, got %v", view.Playable)
	}

	if _, err := command(g, ids[1], CommandDraw); err == nil {
		t.Fatal("commands after the game is over should be rejected")
	}
}

func TestLastCardWinsEvenAsActionCard(t *testing.T) {
	g, ids := newTestGame(3)
	arrange(g, c(Red, "5"), []Card{c(Red, DrawTwo)}, filler(7), filler(7))
	g.drawPile = filler(10)

	if finished, err := play(g, ids[0], 0, ""); err != nil || !finished {
		t.Fatalf("finished=%v err=%v", finished, err)
	}
	if len(g.hands[1]) != 7 {
		t.Fatalf("nobody needs to draw once the game is won, seat 1 has %d cards", len(g.hands[1]))
	}
}

func TestUnknownCommand(t *testing.T) {
	g, ids := newTestGame(2)
	if _, err := command(g, ids[g.currentTurn], "shout"); err == nil {
		t.Fatal("unknown commands should be rejected")
	}
}

func TestViewHidesOtherHands(t *testing.T) {
	g, ids := newTestGame(3)
	secret := []Card{c(Yellow, "7"), c(Green, "3"), c(Wild, WildFour)}
	arrange(g, c(Red, "5"), secret, []Card{c(Blue, "2"), c(Blue, "3")}, []Card{c(Blue, "4")})

	for i, id := range ids {
		view := g.View(id).(View)

		if view.Seat != i || len(view.Hand) != len(g.hands[i]) {
			t.Errorf("seat %d should see its own %d cards, got seat %d with %d", i, len(g.hands[i]), view.Seat, len(view.Hand))
		}

		for j, p := range view.Players {
			if p.CardCount != len(g.hands[j]) {
				t.Errorf("seat %d sees %d cards for seat %d, want %d", i, p.CardCount, j, len(g.hands[j]))
			}
		}

		raw, _ := json.Marshal(view)
		text := string(raw)
		if i != 0 && (strings.Contains(text, "yellow") && strings.Contains(text, `"value":"7"`)) {
			t.Errorf("seat %d can see seat 0's cards: %s", i, text)
		}
		if i != 0 && strings.Contains(text, string(WildFour)) {
			t.Errorf("seat %d can see seat 0's wild draw four: %s", i, text)
		}
	}

	stranger := g.View("nobody").(View)
	if stranger.Seat != -1 || len(stranger.Hand) != 0 {
		t.Errorf("an unknown player should see no hand, got seat %d with %d cards", stranger.Seat, len(stranger.Hand))
	}

	if playable := g.View(ids[1]).(View).Playable; len(playable) != 0 {
		t.Errorf("only the current player gets playable cards, seat 1 got %v", playable)
	}
}

func TestLeave(t *testing.T) {
	g, ids := newTestGame(4)
	arrange(g, c(Red, "5"), []Card{c(Red, "1"), c(Red, "2")}, filler(3), []Card{c(Red, Reverse), c(Blue, "9")}, filler(3))
	pile := len(g.drawPile)

	if g.Leave(ids[1]) {
		t.Fatal("three players are left")
	}
	if len(g.drawPile) != pile+3 || len(g.hands[1]) != 0 {
		t.Error("the hand goes back into the draw pile")
	}
	if g.currentTurn != 0 {
		t.Error("it is still the turn of seat 0")
	}

	play(g, ids[0], 0, "")
	if g.currentTurn != 2 {
		t.Fatalf("seat 1 left, expected seat 2 to play, got %d", g.currentTurn)
	}

	if g.Leave(ids[0]) {
		t.Fatal("two players are left")
	}
	// with two players left a reverse is a skip, no matter how many started
	play(g, ids[2], 0, "")
	if g.currentTurn != 2 {
		t.Errorf("a reverse between two players skips the other one, got seat %d", g.currentTurn)
	}

	if !g.Leave(ids[2]) || g.View(ids[3]).(View).Winner != "player3" {
		t.Error("the last player left wins")
	}
}
