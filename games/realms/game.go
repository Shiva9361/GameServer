package realms

import (
	"encoding/json"
	"errors"
	"math/rand"
	"sort"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandPick    gameserver.CommandType = "pick"
	CommandPlace   gameserver.CommandType = "place"
	CommandDiscard gameserver.CommandType = "discard" // only when the domino fits nowhere

	StepPick  = "pick"
	StepPlace = "place"

	ReasonPoints  = "points"
	ReasonDraw    = "draw"
	ReasonForfeit = "forfeit"

	nobody = -1
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "realms",
		Name:       "Domino Realms",
		Tagline:    "Lay land around your castle and crown it",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 4,
		Accent:     "#6f9a4a",
	}
)

func NewGame() *RealmGame {
	return &RealmGame{}
}

func (g *RealmGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *RealmGame) MinPlayers() int {
	return Metadata.MinPlayers
}

// Slot is a domino on the table and who claimed it
type Slot struct {
	Domino int
	Seat   int
}

type LastPlace struct {
	Seat  int   `json:"seat"`
	Place Place `json:"place"`
}

type RealmGame struct {
	players     []gameserver.PlayerInfo
	playerIndex map[gameserver.PlayerID]int

	grids []*Grid
	left  []bool

	deck []int

	// The line that is played now, from the lowest domino to the highest, and the one that is picked from.
	// In the first round there is nothing to place yet and the domino of the line is nobody
	line  []Slot
	next  []Slot
	at    int // in line
	step  string
	kings int

	last *LastPlace

	winner int // seat, -1 for a draw or while the game is running
	reason string
	over   bool
}

func (g *RealmGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	*g = RealmGame{players: players, playerIndex: make(map[gameserver.PlayerID]int), left: make([]bool, len(players)), winner: -1, step: StepPick}
	for i, player := range players {
		g.playerIndex[player.ID] = i
		g.grids = append(g.grids, newGrid())
	}

	// two players have two kings each
	g.kings = len(players)
	if len(players) == 2 {
		g.kings = 4
	}
	for _, king := range rng.Perm(g.kings) {
		g.line = append(g.line, Slot{nobody, king % len(players)})
	}
	g.deck = rng.Perm(len(Dominoes))[:12*len(players)]
	g.deal()
}

func (g *RealmGame) deal() {
	n := min(g.kings, len(g.deck))
	drawn := append([]int{}, g.deck[:n]...)
	g.deck = g.deck[n:]
	sort.Ints(drawn)
	g.next = nil
	for _, domino := range drawn {
		g.next = append(g.next, Slot{domino, nobody})
	}
}

func (g *RealmGame) current() int {
	return g.line[g.at].Seat
}

func (g *RealmGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}
	if g.players[g.current()].ID != playerID {
		return false, errors.New("not your turn")
	}

	switch command.Type {
	case CommandPick:
		pick := struct {
			Slot int `json:"slot"`
		}{nobody}
		if err := json.Unmarshal(command.Payload, &pick); err != nil {
			return false, errors.New("that is not a domino")
		}
		if g.step != StepPick {
			return false, errors.New("place your domino first")
		}
		if pick.Slot < 0 || pick.Slot >= len(g.next) || g.next[pick.Slot].Seat != nobody {
			return false, errors.New("that domino is taken")
		}
		g.next[pick.Slot].Seat = g.current()
		return g.endTurn(), nil
	case CommandPlace:
		at := Place{Row: nobody}
		if err := json.Unmarshal(command.Payload, &at); err != nil {
			return false, errors.New("that is not a place")
		}
		if g.step != StepPlace {
			return false, errors.New("pick a domino first")
		}
		seat, domino := g.current(), Dominoes[g.line[g.at].Domino]
		if !g.grids[seat].fits(domino, at) {
			return false, errors.New("the domino does not fit there")
		}
		g.grids[seat].put(domino, at)
		g.last = &LastPlace{seat, at}
		return g.placed(), nil
	case CommandDiscard:
		if g.step != StepPlace {
			return false, errors.New("there is nothing to discard")
		}
		if len(g.grids[g.current()].legalPlaces(Dominoes[g.line[g.at].Domino])) > 0 {
			return false, errors.New("the domino still fits somewhere")
		}
		return g.placed(), nil
	default:
		return false, errors.New("unknown command")
	}
}

func (g *RealmGame) placed() bool {
	if len(g.next) == 0 {
		return g.endTurn() // the last round has nothing to pick
	}
	g.step = StepPick
	return false
}

func (g *RealmGame) endTurn() bool {
	g.at++
	return g.settle()
}

// settle goes to the next king whose player is still here and starts a new line when there is none
func (g *RealmGame) settle() bool {
	for {
		for ; g.at < len(g.line); g.at++ {
			if slot := g.line[g.at]; slot.Seat != nobody && !g.left[slot.Seat] {
				g.step = StepPick
				if slot.Domino != nobody {
					g.step = StepPlace
				}
				return false
			}
		}
		if len(g.next) == 0 {
			g.count()
			return true
		}
		g.line, g.at = g.next, 0
		g.deal()
	}
}

func (g *RealmGame) count() {
	var best Score
	winner, first := nobody, true
	for seat, grid := range g.grids {
		if g.left[seat] {
			continue
		}
		score := grid.score()
		switch {
		case first || score.beats(best):
			best, winner, first = score, seat, false
		case !best.beats(score):
			winner = nobody
		}
	}
	if winner == nobody {
		g.finish(nobody, ReasonDraw)
	} else {
		g.finish(winner, ReasonPoints)
	}
}

// Leave takes the kings of the player off the table. The last player left wins
func (g *RealmGame) Leave(playerID gameserver.PlayerID) bool {
	seat, seated := g.playerIndex[playerID]
	if !seated || g.over || g.left[seat] {
		return g.over
	}
	g.left[seat] = true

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

	wasCurrent := g.current() == seat
	for i := range g.next {
		if g.next[i].Seat == seat {
			g.next[i].Seat = nobody // somebody else can have it
		}
	}
	if wasCurrent {
		return g.settle()
	}
	return false
}

func (g *RealmGame) finish(winner int, reason string) {
	g.over, g.winner, g.reason = true, winner, reason
	g.next = nil
}
