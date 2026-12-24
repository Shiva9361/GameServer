package gems

import (
	"encoding/json"
	"errors"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandTake    gameserver.CommandType = "take"
	CommandReserve gameserver.CommandType = "reserve"
	CommandBuy     gameserver.CommandType = "buy"
	CommandReturn  gameserver.CommandType = "return" // one gem, while there are too many
	CommandPass    gameserver.CommandType = "pass"   // only when nothing else is possible

	ReasonPoints  = "points"
	ReasonDraw    = "draw"
	ReasonForfeit = "forfeit"

	goal        = 15
	maxGems     = 10
	maxReserved = 3
	onTable     = 4 // cards of a level
	goldGems    = 5
	none        = -1
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "gems",
		Name:       "Gem Market",
		Tagline:    "Collect gems, buy mines, impress the patrons",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 4,
		Accent:     "#4f9a7c",
	}
)

func NewGame() *GemGame {
	return &GemGame{}
}

func (g *GemGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *GemGame) MinPlayers() int {
	return Metadata.MinPlayers
}

type Reserved struct {
	Card   int
	Hidden bool // from the top of a deck, the others only know the level
}

type hand struct {
	gems     [Colors + 1]int
	cards    [Colors]int
	bought   int
	points   int
	reserved []Reserved
	patrons  []Patron
}

func (h *hand) total() int {
	n := 0
	for _, gems := range h.gems {
		n += gems
	}
	return n
}

// price is what has to be paid after the discount, with gold for what is missing
func (h *hand) price(card Card) (price [Colors + 1]int, ok bool) {
	for color, cost := range card.Cost {
		due := max(0, cost-h.cards[color])
		price[color] = min(due, h.gems[color])
		price[Gold] += due - price[color]
	}
	return price, price[Gold] <= h.gems[Gold]
}

// Action is what somebody did last
type Action struct {
	Seat   int    `json:"seat"`
	Kind   string `json:"kind"`
	Colors []int  `json:"colors,omitempty"`
	Card   *Card  `json:"card,omitempty"`
	Patron bool   `json:"patron,omitempty"`
}

type GemGame struct {
	players     []gameserver.PlayerInfo
	playerIndex map[gameserver.PlayerID]int

	hands []*hand
	left  []bool

	bank    [Colors + 1]int
	decks   [Levels][]int
	table   [Levels][onTable]int // ids of cards or none
	patrons []Patron

	currentTurn int
	mustReturn  bool
	lastRound   bool
	passes      int // in a row
	last        *Action

	winner int // seat, -1 for a draw or while the game is running
	reason string
	over   bool
}

func (g *GemGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	*g = GemGame{players: players, playerIndex: make(map[gameserver.PlayerID]int), left: make([]bool, len(players)), winner: -1}
	for i, player := range players {
		g.playerIndex[player.ID] = i
		g.hands = append(g.hands, &hand{})
	}

	gems := map[int]int{2: 4, 3: 5, 4: 7}[len(players)]
	for color := range Colors {
		g.bank[color] = gems
	}
	g.bank[Gold] = goldGems

	for _, i := range rng.Perm(len(Cards)) {
		level := Cards[i].Level
		g.decks[level] = append(g.decks[level], i)
	}
	for level := range g.table {
		for slot := range g.table[level] {
			g.table[level][slot] = g.draw(level)
		}
	}
	for _, i := range rng.Perm(len(Patrons))[:len(players)+1] {
		g.patrons = append(g.patrons, Patrons[i])
	}
}

func (g *GemGame) draw(level int) int {
	deck := g.decks[level]
	if len(deck) == 0 {
		return none
	}
	g.decks[level] = deck[:len(deck)-1]
	return deck[len(deck)-1]
}

func (g *GemGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}
	if g.players[g.currentTurn].ID != playerID {
		return false, errors.New("not your turn")
	}
	if g.mustReturn != (command.Type == CommandReturn) {
		if g.mustReturn {
			return false, errors.New("give a gem back first, ten is the limit")
		}
		return false, errors.New("you can keep your gems")
	}

	input := struct {
		Colors []int `json:"colors"`
		Color  int   `json:"color"`
		Card   int   `json:"card"`
		Level  int   `json:"level"`
	}{Color: none, Card: none, Level: none}
	if len(command.Payload) > 0 {
		if err := json.Unmarshal(command.Payload, &input); err != nil {
			return false, errors.New("that is not a move")
		}
	}

	switch command.Type {
	case CommandTake:
		return g.handleTake(input.Colors)
	case CommandReserve:
		return g.handleReserve(input.Card, input.Level)
	case CommandBuy:
		return g.handleBuy(input.Card)
	case CommandReturn:
		return g.handleReturn(input.Color)
	case CommandPass:
		if !g.stuck() {
			return false, errors.New("you can still do something")
		}
		g.last = &Action{Seat: g.currentTurn, Kind: "pass"}
		g.passes++
		return g.endTurn(), nil
	default:
		return false, errors.New("unknown command")
	}
}

// available is the number of colors in the bank, gold does not count
func (g *GemGame) available() int {
	n := 0
	for _, gems := range g.bank[:Colors] {
		if gems > 0 {
			n++
		}
	}
	return n
}

func (g *GemGame) handleTake(colors []int) (bool, error) {
	if len(colors) == 0 || len(colors) > 3 {
		return false, errors.New("take three different gems or two of a kind")
	}
	var wanted [Colors]int
	for _, color := range colors {
		if color < 0 || color >= Colors {
			return false, errors.New("you can not take that")
		}
		wanted[color]++
	}

	if len(colors) == 2 && colors[0] == colors[1] {
		if g.bank[colors[0]] < 4 {
			return false, errors.New("two of a kind needs four in the bank")
		}
	} else {
		for color, n := range wanted {
			if n > 1 {
				return false, errors.New("take three different gems or two of a kind")
			}
			if n > g.bank[color] {
				return false, errors.New("the bank has none of those left")
			}
		}
		if len(colors) < min(3, g.available()) {
			return false, errors.New("take three different gems or two of a kind")
		}
	}

	for color, n := range wanted {
		g.bank[color] -= n
		g.hands[g.currentTurn].gems[color] += n
	}
	g.last = &Action{Seat: g.currentTurn, Kind: "take", Colors: append([]int{}, colors...)}
	return g.checkLimit(), nil
}

// find returns where on the table a card is
func (g *GemGame) find(card int) (level, slot int, ok bool) {
	for level := range g.table {
		for slot, id := range g.table[level] {
			if id == card && id != none {
				return level, slot, true
			}
		}
	}
	return 0, 0, false
}

func (g *GemGame) handleReserve(card, level int) (bool, error) {
	h := g.hands[g.currentTurn]
	if len(h.reserved) >= maxReserved {
		return false, errors.New("three reserved cards is the limit")
	}

	action := &Action{Seat: g.currentTurn, Kind: "reserve"}
	if card != none {
		row, slot, ok := g.find(card)
		if !ok {
			return false, errors.New("that card is not on the table")
		}
		h.reserved = append(h.reserved, Reserved{Card: card})
		g.table[row][slot] = g.draw(row)
		action.Card = &Cards[card]
	} else {
		if level < 0 || level >= Levels || len(g.decks[level]) == 0 {
			return false, errors.New("there is no card left")
		}
		h.reserved = append(h.reserved, Reserved{Card: g.draw(level), Hidden: true})
	}
	if g.bank[Gold] > 0 {
		g.bank[Gold]--
		h.gems[Gold]++
	}
	g.last = action
	return g.checkLimit(), nil
}

func (g *GemGame) handleBuy(card int) (bool, error) {
	h := g.hands[g.currentTurn]
	held := none
	for i, reserved := range h.reserved {
		if reserved.Card == card {
			held = i
		}
	}
	row, slot, onTable := g.find(card)
	if held == none && !onTable {
		return false, errors.New("you can not buy that card")
	}
	price, ok := h.price(Cards[card])
	if !ok {
		return false, errors.New("you do not have enough gems")
	}

	for color, n := range price {
		h.gems[color] -= n
		g.bank[color] += n
	}
	if held != none {
		h.reserved = append(h.reserved[:held:held], h.reserved[held+1:]...)
	} else {
		g.table[row][slot] = g.draw(row)
	}
	h.cards[Cards[card].Color]++
	h.points += Cards[card].Points
	h.bought++
	g.last = &Action{Seat: g.currentTurn, Kind: "buy", Card: &Cards[card]}
	g.passes = 0
	return g.endTurn(), nil
}

func (g *GemGame) handleReturn(color int) (bool, error) {
	h := g.hands[g.currentTurn]
	if color < 0 || color > Gold || h.gems[color] == 0 {
		return false, errors.New("you do not have that gem")
	}
	h.gems[color]--
	g.bank[color]++
	return g.checkLimit(), nil
}

func (g *GemGame) checkLimit() bool {
	g.passes = 0
	g.mustReturn = g.hands[g.currentTurn].total() > maxGems
	if g.mustReturn {
		return false
	}
	return g.endTurn()
}

func (g *GemGame) affordable(seat int) []int {
	var ids []int
	h := g.hands[seat]
	check := func(id int) {
		if id == none {
			return
		}
		if _, ok := h.price(Cards[id]); ok {
			ids = append(ids, id)
		}
	}
	for _, row := range g.table {
		for _, id := range row {
			check(id)
		}
	}
	for _, reserved := range h.reserved {
		check(reserved.Card)
	}
	return ids
}

func (g *GemGame) canReserve(seat int) bool {
	if len(g.hands[seat].reserved) >= maxReserved {
		return false
	}
	for _, row := range g.table {
		for _, id := range row {
			if id != none {
				return true
			}
		}
	}
	return false // the decks are empty before the table is
}

// stuck is very rare: nothing in the bank, nothing affordable and three cards reserved
func (g *GemGame) stuck() bool {
	return g.available() == 0 && !g.canReserve(g.currentTurn) && len(g.affordable(g.currentTurn)) == 0
}

func (g *GemGame) endTurn() bool {
	h := g.hands[g.currentTurn]

	// one patron a turn. They are all worth the same, so there is nothing to choose
	for i, patron := range g.patrons {
		pleased := true
		for color, needs := range patron.Needs {
			pleased = pleased && h.cards[color] >= needs
		}
		if pleased {
			h.points += patronPoints
			h.patrons = append(h.patrons, patron)
			g.patrons = append(g.patrons[:i:i], g.patrons[i+1:]...)
			g.last.Patron = true
			break
		}
	}

	g.lastRound = g.lastRound || h.points >= goal
	return g.advance()
}

// advance goes to the next player. Everybody gets the same number of turns, so the end is checked after the last seat
func (g *GemGame) advance() bool {
	remaining := 0
	for _, left := range g.left {
		if !left {
			remaining++
		}
	}
	for {
		g.currentTurn++
		if g.currentTurn == len(g.players) {
			g.currentTurn = 0
			if g.lastRound || g.passes >= remaining {
				g.count()
				return true
			}
		}
		if !g.left[g.currentTurn] {
			return false
		}
	}
}

// count finds the winner, a tie goes to whoever bought fewer cards
func (g *GemGame) count() {
	winner, tie := none, false
	for seat, h := range g.hands {
		if g.left[seat] {
			continue
		}
		if winner == none {
			winner = seat
			continue
		}
		best := g.hands[winner]
		switch {
		case h.points > best.points || h.points == best.points && h.bought < best.bought:
			winner, tie = seat, false
		case h.points == best.points && h.bought == best.bought:
			tie = true
		}
	}
	if tie {
		g.finish(-1, ReasonDraw)
	} else {
		g.finish(winner, ReasonPoints)
	}
}

// Leave puts the gems of the player back into the bank. The last player left wins
func (g *GemGame) Leave(playerID gameserver.PlayerID) bool {
	seat, seated := g.playerIndex[playerID]
	if !seated || g.over || g.left[seat] {
		return g.over
	}
	g.left[seat] = true
	h := g.hands[seat]
	for color, n := range h.gems {
		g.bank[color] += n
	}
	h.gems = [Colors + 1]int{}

	remaining, last := 0, 0
	for i, left := range g.left {
		if !left {
			remaining++
			last = i
		}
	}
	if remaining == 1 {
		g.finish(last, ReasonForfeit)
		return true
	}
	if seat == g.currentTurn {
		g.mustReturn = false
		return g.advance()
	}
	return false
}

func (g *GemGame) finish(winner int, reason string) {
	g.over, g.winner, g.reason = true, winner, reason
	g.currentTurn = max(winner, 0)
}
