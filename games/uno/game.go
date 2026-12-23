package uno

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandPlay gameserver.CommandType = "play"
	CommandDraw gameserver.CommandType = "draw"
	CommandPass gameserver.CommandType = "pass"
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "uno",
		Name:       "UNO",
		Tagline:    "Match cards and empty your hand",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 10,
		Accent:     "#d95f43",
	}
)

type TurnState int

const (
	WaitingForPlay TurnState = iota
	WaitingForPlayOrPass
)

type PlayPayload struct {
	Card  int   `json:"card"`  // index in the hand as sent in the view
	Color Color `json:"color"` // only for wild cards
}

// UnoGame is a single round of UNO. There is no UNO call and no wild draw four challenge, draw cards do not stack
type UnoGame struct {
	rng *rand.Rand

	players []gameserver.PlayerInfo

	playerIndex map[gameserver.PlayerID]int

	hands [][]Card

	left []bool // seats that are out of the game, play skips them

	drawPile    []Card // the top of the pile is the end of the slice
	discardPile []Card

	currentTurn int

	direction int // 1 clockwise, -1 counter clockwise

	currentColor Color

	turnState TurnState

	drawnIndex int // the card a player drew and may still play, only valid while WaitingForPlayOrPass

	lastEvent string

	winner int // seat of the winner, -1 while the round is running

	over bool
}

func NewGame() *UnoGame {
	return &UnoGame{}
}

func (g *UnoGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	g.rng = rng
	g.players = players
	g.playerIndex = make(map[gameserver.PlayerID]int)
	for i, player := range players {
		g.playerIndex[player.ID] = i
	}

	g.drawPile = newDeck()
	shuffle(g.drawPile, rng)

	g.left = make([]bool, len(players))
	g.hands = make([][]Card, len(players))
	for i := range g.hands {
		g.drawCards(i, HandSize)
	}

	g.currentTurn = 0
	g.direction = 1
	g.turnState = WaitingForPlay
	g.drawnIndex = -1
	g.winner = -1
	g.over = false
	g.lastEvent = ""

	g.flipStartingCard()
}

// flipStartingCard turns over the first discard, a wild draw four is shuffled back and action cards affect the first player.
// The dealer is the last seat, so seat 0 is the player to the dealer's left
func (g *UnoGame) flipStartingCard() {
	var card Card
	for {
		card, _ = g.drawCard()
		if card.Value != WildFour {
			break
		}
		g.drawPile = append(g.drawPile, card)
		shuffle(g.drawPile, g.rng)
	}

	g.discardPile = []Card{card}
	g.currentColor = card.Color

	switch card.Value {
	case WildCard:
		// the first player should pick the colour, a random one keeps the turn flow simple
		g.currentColor = Colors[g.rng.Intn(len(Colors))]
	case Skip:
		g.advance(1) // the first player is skipped
		g.lastEvent = fmt.Sprintf("%s is skipped", g.players[0].Nickname)
	case Reverse:
		// the dealer plays first and play continues the other way, with two players that is a skip
		g.direction = -1
		g.currentTurn = len(g.players) - 1
	case DrawTwo:
		g.drawCards(0, 2)
		g.advance(1)
		g.lastEvent = fmt.Sprintf("%s draws 2 cards and is skipped", g.players[0].Nickname)
	}
}

func (g *UnoGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *UnoGame) MinPlayers() int {
	return Metadata.MinPlayers
}

func (g *UnoGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}

	if g.currentPlayer() != playerID {
		return false, errors.New("not your turn")
	}

	switch command.Type {
	case CommandPlay:
		var payload PlayPayload
		if err := json.Unmarshal(command.Payload, &payload); err != nil {
			return false, err
		}
		return g.handlePlay(payload.Card, payload.Color)
	case CommandDraw:
		return false, g.handleDraw()
	case CommandPass:
		return false, g.handlePass()
	default:
		return false, errors.New("unknown command")
	}
}

func (g *UnoGame) handlePlay(index int, color Color) (bool, error) {
	hand := g.hands[g.currentTurn]

	if index < 0 || index >= len(hand) {
		return false, errors.New("no such card")
	}

	if g.turnState == WaitingForPlayOrPass && index != g.drawnIndex {
		return false, errors.New("you can only play the card you just drew")
	}

	card := hand[index]

	if !g.canPlay(card) {
		return false, errors.New("that card cannot be played")
	}

	if card.Color == Wild && !validColor(color) {
		return false, errors.New("choose a colour for the wild card")
	}

	name := g.players[g.currentTurn].Nickname

	g.hands[g.currentTurn] = append(hand[:index:index], hand[index+1:]...)
	g.discardPile = append(g.discardPile, card)

	if card.Color == Wild {
		g.currentColor = color
	} else {
		g.currentColor = card.Color
	}

	if len(g.hands[g.currentTurn]) == 0 {
		g.winner = g.currentTurn
		g.over = true
		g.lastEvent = fmt.Sprintf("%s played their last card", name)
		return true, nil
	}

	g.lastEvent = fmt.Sprintf("%s played %s", name, describe(card, g.currentColor))

	victim := g.nextSeat(1)
	victimName := g.players[victim].Nickname

	switch card.Value {
	case Skip:
		g.lastEvent += fmt.Sprintf(", %s is skipped", victimName)
		g.advance(2)
	case Reverse:
		if g.active() == 2 {
			g.lastEvent += fmt.Sprintf(", %s is skipped", victimName)
			g.advance(2)
		} else {
			g.direction = -g.direction
			g.advance(1)
		}
	case DrawTwo:
		g.drawCards(victim, 2)
		g.lastEvent += fmt.Sprintf(", %s draws 2 cards", victimName)
		g.advance(2)
	case WildFour:
		g.drawCards(victim, 4)
		g.lastEvent += fmt.Sprintf(", %s draws 4 cards", victimName)
		g.advance(2)
	default:
		g.advance(1)
	}

	return false, nil
}

// handleDraw takes one card from the pile. A card that can be played may be played or kept (pass),
// a card that cannot be played ends the turn right away as there would be nothing else to do
func (g *UnoGame) handleDraw() error {
	if g.turnState != WaitingForPlay {
		return errors.New("you already drew a card")
	}

	name := g.players[g.currentTurn].Nickname

	card, ok := g.drawCard()
	if !ok {
		g.lastEvent = fmt.Sprintf("no cards left to draw, %s passes", name)
		g.advance(1)
		return nil
	}

	g.hands[g.currentTurn] = append(g.hands[g.currentTurn], card)
	g.lastEvent = fmt.Sprintf("%s drew a card", name)

	if g.canPlay(card) {
		g.turnState = WaitingForPlayOrPass
		g.drawnIndex = len(g.hands[g.currentTurn]) - 1
	} else {
		g.advance(1)
	}

	return nil
}

func (g *UnoGame) handlePass() error {
	if g.turnState != WaitingForPlayOrPass {
		return errors.New("draw a card before passing")
	}

	g.lastEvent = fmt.Sprintf("%s kept the card and passed", g.players[g.currentTurn].Nickname)
	g.advance(1)
	return nil
}

// canPlay says whether the card matches the discard pile, wild cards always match
func (g *UnoGame) canPlay(card Card) bool {
	if card.Color == Wild {
		return true
	}

	top := g.discardPile[len(g.discardPile)-1]

	return card.Color == g.currentColor || card.Value == top.Value
}

// playable are the indexes in the current player's hand that may be played right now
func (g *UnoGame) playable() []int {
	if g.turnState == WaitingForPlayOrPass {
		return []int{g.drawnIndex}
	}

	var moves []int
	for i, card := range g.hands[g.currentTurn] {
		if g.canPlay(card) {
			moves = append(moves, i)
		}
	}
	return moves
}

// nextSeat is the seat n steps away from the current turn in the direction of play
func (g *UnoGame) nextSeat(n int) int {
	count := len(g.players)
	seat := g.currentTurn
	for n > 0 {
		seat = (seat + g.direction + count) % count
		if !g.left[seat] {
			n--
		}
	}
	return seat
}

// active is the number of players still in the game
func (g *UnoGame) active() int {
	count := 0
	for _, left := range g.left {
		if !left {
			count++
		}
	}
	return count
}

// Leave shuffles the hand of the player into the draw pile, the last player left wins
func (g *UnoGame) Leave(playerID gameserver.PlayerID) bool {
	seat, seated := g.playerIndex[playerID]
	if !seated || g.over || g.left[seat] {
		return g.over
	}

	g.left[seat] = true
	g.drawPile = append(g.drawPile, g.hands[seat]...)
	g.hands[seat] = nil
	shuffle(g.drawPile, g.rng)
	g.lastEvent = fmt.Sprintf("%s left the game", g.players[seat].Nickname)

	if g.active() == 1 {
		for other, left := range g.left {
			if !left {
				g.winner = other
			}
		}
		g.over = true
		return true
	}

	if seat == g.currentTurn {
		g.advance(1)
	}
	return false
}

func (g *UnoGame) advance(n int) {
	g.currentTurn = g.nextSeat(n)
	g.turnState = WaitingForPlay
	g.drawnIndex = -1
}

// drawCard takes the top card of the draw pile, the discard pile is reshuffled when the draw pile runs out
func (g *UnoGame) drawCard() (Card, bool) {
	if len(g.drawPile) == 0 {
		g.reshuffle()
	}

	if len(g.drawPile) == 0 {
		return Card{}, false
	}

	card := g.drawPile[len(g.drawPile)-1]
	g.drawPile = g.drawPile[:len(g.drawPile)-1]
	return card, true
}

func (g *UnoGame) drawCards(seat int, n int) {
	for i := 0; i < n; i++ {
		card, ok := g.drawCard()
		if !ok {
			return
		}
		g.hands[seat] = append(g.hands[seat], card)
	}
}

// reshuffle keeps the top discard in place and turns the rest into the new draw pile
func (g *UnoGame) reshuffle() {
	if len(g.discardPile) <= 1 {
		return
	}

	top := g.discardPile[len(g.discardPile)-1]
	g.drawPile = append(g.drawPile, g.discardPile[:len(g.discardPile)-1]...)
	g.discardPile = []Card{top}

	shuffle(g.drawPile, g.rng)
}

func (g *UnoGame) currentPlayer() gameserver.PlayerID {
	return g.players[g.currentTurn].ID
}

func describe(card Card, chosen Color) string {
	switch card.Value {
	case WildCard:
		return fmt.Sprintf("a wild card, colour is %s", chosen)
	case WildFour:
		return fmt.Sprintf("a wild draw four, colour is %s", chosen)
	case DrawTwo:
		return fmt.Sprintf("%s draw two", card.Color)
	default:
		return fmt.Sprintf("%s %s", card.Color, card.Value)
	}
}
