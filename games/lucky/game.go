package lucky

import (
	"encoding/json"
	"errors"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandHit    gameserver.CommandType = "hit"
	CommandStay   gameserver.CommandType = "stay"
	CommandTarget gameserver.CommandType = "target" // who gets the action card
	CommandDeal   gameserver.CommandType = "deal"   // starts the next round

	ReasonPoints  = "points"
	ReasonForfeit = "forfeit"
)

// what a player is doing in this round
const (
	Active = "active"
	Stayed = "stayed"
	Frozen = "frozen"
	Bust   = "bust"
	Seven  = "seven"
	Left   = "left"
)

const (
	PhasePlay   = "play"
	PhaseTarget = "target"
	PhaseScored = "scored"
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "lucky",
		Name:       "Lucky Seven",
		Tagline:    "One more card, or was that one too many",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 8,
		Accent:     "#c98a2e",
	}
)

type hand struct {
	total   int
	gained  int
	status  string
	numbers []Card
	extras  []Card
	chance  bool
}

func (h *hand) empty() bool {
	return len(h.numbers)+len(h.extras) == 0 && !h.chance
}

// task is something that has to happen before the next player can go on. The last one is done first
type task struct {
	seat  int
	draws int    // cards that are still to be drawn
	three bool   // a flip three, action cards wait until all of it is drawn
	aside []Card // those that wait
	card  Card   // an action card that needs somebody to get it
}

// Event is something that happened since the last command, for the screen
type Event struct {
	Seat   int    `json:"seat"`
	Kind   string `json:"kind"` // draw, bust, saved, seven, stay, freeze, flip3 or chance
	Card   Card   `json:"card,omitempty"`
	Target int    `json:"target"`
}

type LuckyGame struct {
	players     []gameserver.PlayerInfo
	playerIndex map[gameserver.PlayerID]int
	rng         *rand.Rand

	hands   []*hand
	deck    []Card
	discard []Card

	round  int
	dealer int
	turn   int // whose turn it is to hit or stay

	phase   string
	tasks   []*task
	chooser int // who picks the target in PhaseTarget
	action  Card
	turnRun bool // the current player had their card, the next one follows once the tasks are done

	events []Event

	winner int // seat, -1 while the game is running
	reason string
	over   bool
}

func NewGame() *LuckyGame {
	return &LuckyGame{}
}

func (g *LuckyGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *LuckyGame) MinPlayers() int {
	return Metadata.MinPlayers
}

func (g *LuckyGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	*g = LuckyGame{players: players, playerIndex: make(map[gameserver.PlayerID]int), rng: rng, deck: newDeck(), winner: -1, dealer: -1}
	for i, player := range players {
		g.playerIndex[player.ID] = i
		g.hands = append(g.hands, &hand{status: Active})
	}
	rng.Shuffle(len(g.deck), func(i, j int) { g.deck[i], g.deck[j] = g.deck[j], g.deck[i] })
	g.startRound()
}

// startRound deals a card to everybody
func (g *LuckyGame) startRound() {
	g.round++
	g.phase = PhasePlay
	g.dealer = g.after(g.dealer)
	for _, h := range g.hands {
		g.discard = append(append(g.discard, h.numbers...), h.extras...)
		if h.chance {
			g.discard = append(g.discard, Chance)
		}
		h.numbers, h.extras, h.chance, h.gained = nil, nil, false, 0
		if h.status != Left {
			h.status = Active
		}
	}

	g.tasks = nil
	for i := range g.hands {
		seat := (g.dealer + len(g.hands) - 1 - i) % len(g.hands)
		g.tasks = append(g.tasks, &task{seat: seat, draws: 1}) // backwards, the last task goes first
	}
	g.turn = g.dealer
	g.turnRun = false
	g.run()
}

// after returns the next player who has not left
func (g *LuckyGame) after(seat int) int {
	for range g.hands {
		seat = (seat + 1) % len(g.hands)
		if g.hands[seat].status != Left {
			break
		}
	}
	return seat
}

func (g *LuckyGame) active(seat int) bool {
	return g.hands[seat].status == Active
}

func (g *LuckyGame) anyActive() bool {
	for seat := range g.hands {
		if g.active(seat) {
			return true
		}
	}
	return false
}

// current is the player everybody waits for
func (g *LuckyGame) current() int {
	switch g.phase {
	case PhaseTarget:
		return g.chooser
	case PhaseScored:
		return g.after(g.dealer) // deals the next round
	default:
		return g.turn
	}
}

func (g *LuckyGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}
	seat := g.current()
	if g.players[seat].ID != playerID {
		return false, errors.New("not your turn")
	}

	switch command.Type {
	case CommandHit:
		if g.phase != PhasePlay {
			return false, errors.New("you can not take a card now")
		}
		g.events = nil
		g.turnRun = true
		g.tasks = append(g.tasks, &task{seat: seat, draws: 1})
	case CommandStay:
		if g.phase != PhasePlay {
			return false, errors.New("you can not stay now")
		}
		if g.hands[seat].empty() {
			return false, errors.New("take at least one card")
		}
		g.events = []Event{{Seat: seat, Kind: "stay", Target: seat}}
		g.turnRun = true
		g.hands[seat].status = Stayed
	case CommandTarget:
		target := struct {
			Seat int `json:"seat"`
		}{-1}
		if err := json.Unmarshal(command.Payload, &target); err != nil {
			return false, errors.New("that is not a player")
		}
		if g.phase != PhaseTarget {
			return false, errors.New("there is no card to give away")
		}
		allowed := false
		for _, seat := range g.targets(g.chooser, g.action) {
			allowed = allowed || seat == target.Seat
		}
		if !allowed {
			return false, errors.New("that player can not get this card")
		}
		g.events = nil
		g.phase = PhasePlay
		g.apply(g.chooser, target.Seat, g.action)
	case CommandDeal:
		if g.phase != PhaseScored {
			return false, errors.New("the round is not over")
		}
		g.events = nil
		g.startRound()
		return g.over, nil
	default:
		return false, errors.New("unknown command")
	}

	g.run()
	return g.over, nil
}

// targets are the players that can get an action card. A second chance has to go to somebody else who has none
func (g *LuckyGame) targets(from int, card Card) []int {
	seats := []int{}
	for seat, h := range g.hands {
		if g.active(seat) && (card != Chance || seat != from && !h.chance) {
			seats = append(seats, seat)
		}
	}
	return seats
}

func (g *LuckyGame) apply(from, to int, card Card) {
	g.events = append(g.events, Event{Seat: from, Kind: string(card), Card: card, Target: to})
	switch card {
	case Chance:
		g.hands[to].chance = true
		return // it stays in front of the player
	case Freeze:
		g.hands[to].status = Frozen
	case FlipThree:
		g.tasks = append(g.tasks, &task{seat: to, draws: 3, three: true})
	}
	g.discard = append(g.discard, card)
}

// run does the open tasks until somebody has to decide something
func (g *LuckyGame) run() {
	for {
		if !g.anyActive() || g.flipped() {
			g.score()
			return
		}
		if len(g.tasks) == 0 {
			if g.turnRun || !g.active(g.turn) {
				g.turnRun = false
				for range g.hands {
					g.turn = g.after(g.turn)
					if g.active(g.turn) {
						break
					}
				}
			}
			return
		}

		top := g.tasks[len(g.tasks)-1]
		switch {
		case !g.active(top.seat):
			// out of the round, whatever they still had to do is dropped
			g.tasks = g.tasks[:len(g.tasks)-1]
			g.discard = append(g.discard, top.aside...)
			if top.card != "" {
				g.discard = append(g.discard, top.card)
			}
		case top.card != "":
			g.tasks = g.tasks[:len(g.tasks)-1]
			switch targets := g.targets(top.seat, top.card); len(targets) {
			case 0:
				g.discard = append(g.discard, top.card)
			case 1:
				g.apply(top.seat, targets[0], top.card)
			default:
				g.phase, g.chooser, g.action = PhaseTarget, top.seat, top.card
				return
			}
		case top.draws > 0:
			top.draws--
			g.draw(top)
		default:
			g.tasks = g.tasks[:len(g.tasks)-1]
			for i := len(top.aside) - 1; i >= 0; i-- {
				g.tasks = append(g.tasks, &task{seat: top.seat, card: top.aside[i]})
			}
		}
	}
}

func (g *LuckyGame) flipped() bool {
	for _, h := range g.hands {
		if h.status == Seven {
			return true
		}
	}
	return false
}

func (g *LuckyGame) draw(from *task) {
	if len(g.deck) == 0 {
		g.deck, g.discard = g.discard, nil
		g.rng.Shuffle(len(g.deck), func(i, j int) { g.deck[i], g.deck[j] = g.deck[j], g.deck[i] })
	}
	seat, h := from.seat, g.hands[from.seat]
	if len(g.deck) == 0 {
		h.status = Stayed // every card is on the table
		return
	}
	card := g.deck[len(g.deck)-1]
	g.deck = g.deck[:len(g.deck)-1]
	g.events = append(g.events, Event{Seat: seat, Kind: "draw", Card: card, Target: seat})

	if _, isNumber := card.number(); isNumber {
		for _, other := range h.numbers {
			if other != card {
				continue
			}
			if h.chance {
				h.chance = false
				g.discard = append(g.discard, card, Chance)
				g.events = append(g.events, Event{Seat: seat, Kind: "saved", Card: card, Target: seat})
				return
			}
			h.numbers = append(h.numbers, card) // stays visible, a bust is worth nothing anyway
			h.status = Bust
			g.events = append(g.events, Event{Seat: seat, Kind: "bust", Card: card, Target: seat})
			return
		}
		h.numbers = append(h.numbers, card)
		if len(h.numbers) == flipCount {
			h.status = Seven
			g.events = append(g.events, Event{Seat: seat, Kind: "seven", Card: card, Target: seat})
		}
		return
	}

	switch {
	case card == Double || card[0] == '+':
		h.extras = append(h.extras, card)
	case card == Chance && !h.chance:
		h.chance = true
	case from.three && card != Chance:
		from.aside = append(from.aside, card)
	default:
		g.tasks = append(g.tasks, &task{seat: seat, card: card})
	}
}

// score ends the round. The game is over when somebody leads with 200 points or more, a tie needs another round
func (g *LuckyGame) score() {
	for _, open := range g.tasks {
		g.discard = append(g.discard, open.aside...)
		if open.card != "" {
			g.discard = append(g.discard, open.card)
		}
	}
	g.tasks = nil
	g.phase = PhaseScored

	best, winner := 0, -1
	for seat, h := range g.hands {
		if h.status == Left {
			continue
		}
		if h.status != Bust {
			h.gained = points(h.numbers, h.extras)
		}
		h.total += h.gained
		switch {
		case h.total > best:
			best, winner = h.total, seat
		case h.total == best:
			winner = -1
		}
	}
	if best >= goal && winner >= 0 {
		g.finish(winner, ReasonPoints)
	}
}

// Leave takes the player out of this and all other rounds. The last player left wins
func (g *LuckyGame) Leave(playerID gameserver.PlayerID) bool {
	seat, seated := g.playerIndex[playerID]
	if !seated || g.over || g.hands[seat].status == Left {
		return g.over
	}
	wasCurrent := g.current() == seat
	g.hands[seat].status = Left

	remaining, last := 0, 0
	for i, h := range g.hands {
		if h.status != Left {
			remaining++
			last = i
		}
	}
	if remaining == 1 {
		g.finish(last, ReasonForfeit)
		return true
	}

	if g.phase == PhaseScored {
		return false // somebody else deals
	}
	if g.phase == PhaseTarget {
		if !wasCurrent {
			if len(g.targets(g.chooser, g.action)) > 0 {
				return false
			}
		}
		g.phase = PhasePlay
		g.discard = append(g.discard, g.action)
	}
	g.events = nil
	g.run()
	return g.over
}

func (g *LuckyGame) finish(winner int, reason string) {
	g.over, g.winner, g.reason = true, winner, reason
}
