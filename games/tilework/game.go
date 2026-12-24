package tilework

import (
	"encoding/json"
	"errors"
	"math/rand"

	"github.com/Shiva9361/GameServer/gameserver"
)

const (
	CommandTake gameserver.CommandType = "take"

	Centre = -1 // a source to take tiles from

	ReasonPoints  = "points"
	ReasonDraw    = "draw"
	ReasonForfeit = "forfeit"
)

var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "tilework",
		Name:       "Tilework",
		Tagline:    "Draft tiles and build the best wall",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 4,
		Accent:     "#3f7fa6",
	}
)

func NewGame() *TileGame {
	return &TileGame{}
}

func (g *TileGame) MaxPlayers() int {
	return Metadata.MaxPlayers
}

func (g *TileGame) MinPlayers() int {
	return Metadata.MinPlayers
}

type Take struct {
	Source int `json:"source"` // index of a factory or Centre
	Color  int `json:"color"`
	Line   int `json:"line"` // index of a line or Floor
}

type LastTake struct {
	Take
	Seat  int `json:"seat"`
	Count int `json:"count"`
}

type TileGame struct {
	players     []gameserver.PlayerInfo
	playerIndex map[gameserver.PlayerID]int
	rng         *rand.Rand

	mats []*Mat
	left []bool

	bag       []int
	lid       []int // used tiles, they go back into the bag when it is empty
	factories [][]int
	centre    []int
	marker    bool // the starting player marker is still in the centre

	currentTurn int
	starter     int // of the next round
	round       int
	gained      []int // points in the last round, nil in the first one
	bonus       []int // at the end of the game
	last        *LastTake

	winner int // seat, -1 for a draw or while the game is running
	reason string
	over   bool
}

func (g *TileGame) Init(players []gameserver.PlayerInfo, rng *rand.Rand) {
	*g = TileGame{players: players, playerIndex: make(map[gameserver.PlayerID]int), rng: rng, left: make([]bool, len(players)), winner: -1}
	for i, player := range players {
		g.playerIndex[player.ID] = i
		g.mats = append(g.mats, &Mat{})
	}
	for color := range Colors {
		for range perColor {
			g.bag = append(g.bag, color)
		}
	}
	g.shuffle()
	g.startRound()
}

func (g *TileGame) shuffle() {
	g.rng.Shuffle(len(g.bag), func(i, j int) { g.bag[i], g.bag[j] = g.bag[j], g.bag[i] })
}

func (g *TileGame) startRound() {
	g.round++
	g.marker = true
	g.centre = nil
	g.factories = make([][]int, 2*len(g.players)+1)
	for i := range g.factories {
		for range perFactory {
			if len(g.bag) == 0 {
				g.bag, g.lid = g.lid, nil
				g.shuffle()
			}
			if len(g.bag) == 0 {
				break // a round can start with less tiles
			}
			g.factories[i] = append(g.factories[i], g.bag[len(g.bag)-1])
			g.bag = g.bag[:len(g.bag)-1]
		}
	}
	g.currentTurn = g.starter
	if g.left[g.currentTurn] {
		g.advance()
	}
}

func (g *TileGame) Handle(playerID gameserver.PlayerID, command gameserver.Command) (bool, error) {
	if g.over {
		return false, errors.New("game is over")
	}
	if g.players[g.currentTurn].ID != playerID {
		return false, errors.New("not your turn")
	}

	switch command.Type {
	case CommandTake:
		take := Take{Source: -9}
		if err := json.Unmarshal(command.Payload, &take); err != nil {
			return false, errors.New("that is not a move")
		}
		return g.handleTake(take)
	default:
		return false, errors.New("unknown command")
	}
}

func (g *TileGame) handleTake(take Take) (bool, error) {
	if take.Source < Centre || take.Source >= len(g.factories) || take.Color < 0 || take.Color >= Colors || take.Line < Floor || take.Line >= Size {
		return false, errors.New("there is nothing there")
	}
	source := g.centre
	if take.Source != Centre {
		source = g.factories[take.Source]
	}
	var rest []int
	for _, tile := range source {
		if tile != take.Color {
			rest = append(rest, tile)
		}
	}
	count := len(source) - len(rest)
	if count == 0 {
		return false, errors.New("no tiles of that color there")
	}
	mat := g.mats[g.currentTurn]
	if !mat.accepts(take.Line, take.Color) {
		return false, errors.New("that color does not fit on this line")
	}

	if take.Source == Centre {
		g.centre = rest
		if g.marker {
			g.marker = false
			g.starter = g.currentTurn
			if len(mat.Floor) < len(floorPoints) {
				mat.Floor = append(mat.Floor, Marker)
			}
		}
	} else {
		g.factories[take.Source] = nil
		g.centre = append(g.centre, rest...)
	}
	for range mat.add(take.Line, take.Color, count) {
		g.lid = append(g.lid, take.Color)
	}
	g.last = &LastTake{take, g.currentTurn, count}

	g.advance()
	return g.checkRound(), nil
}

func (g *TileGame) advance() {
	for range g.players {
		g.currentTurn = (g.currentTurn + 1) % len(g.players)
		if !g.left[g.currentTurn] {
			return
		}
	}
}

// checkRound moves the tiles to the walls once everything is taken
func (g *TileGame) checkRound() bool {
	if len(g.centre) > 0 {
		return false
	}
	for _, factory := range g.factories {
		if len(factory) > 0 {
			return false
		}
	}

	done := false
	g.gained = make([]int, len(g.players))
	for seat, mat := range g.mats {
		if g.left[seat] {
			continue
		}
		points, discarded := mat.tile()
		g.gained[seat] = points
		for color, n := range discarded {
			for range n {
				g.lid = append(g.lid, color)
			}
		}
		done = done || mat.rows() > 0
	}
	if done || len(g.bag)+len(g.lid) == 0 {
		g.count()
		return true
	}
	g.startRound()
	return false
}

// count gives the bonus points. A tie goes to whoever has more full rows
func (g *TileGame) count() {
	g.bonus = make([]int, len(g.players))
	best, winner := [2]int{-1, -1}, -1
	for seat, mat := range g.mats {
		if g.left[seat] {
			continue
		}
		g.bonus[seat] = mat.bonus()
		mat.Score += g.bonus[seat]
		switch score := [2]int{mat.Score, mat.rows()}; {
		case score == best:
			winner = -1
		case score[0] > best[0] || score[0] == best[0] && score[1] > best[1]:
			best, winner = score, seat
		}
	}
	if winner < 0 {
		g.finish(-1, ReasonDraw)
	} else {
		g.finish(winner, ReasonPoints)
	}
}

// Leave takes the player out of the turn order. Their tiles stay where they are, the last player left wins
func (g *TileGame) Leave(playerID gameserver.PlayerID) bool {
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
	if seat == g.currentTurn {
		g.advance()
	}
	return false
}

func (g *TileGame) finish(winner int, reason string) {
	g.over, g.winner, g.reason = true, winner, reason
}
