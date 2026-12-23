package battleship

import "github.com/Shiva9361/GameServer/gameserver"

// what is known about a square
const (
	Unknown = 0
	Miss    = 1
	Hit     = 2
)

type PlayerView struct {
	Seat      int    `json:"seat"`
	Nickname  string `json:"nickname"`
	IsCurrent bool   `json:"isCurrent"`
	Placed    bool   `json:"placed"`
	Afloat    int    `json:"afloat"` // ships left
}

type SeaView struct {
	Shots [Size][Size]int `json:"shots"`
	Ships []Ship          `json:"ships"` // of the opponent only the ones that sank, until the game is over
	Sunk  []bool          `json:"sunk"`  // for every ship in Ships
}

type View struct {
	Players     []PlayerView `json:"players"`
	Seat        int          `json:"seat"`
	Phase       string       `json:"phase"`
	FleetSizes  []int        `json:"fleetSizes"`
	Mine        SeaView      `json:"mine"`
	Theirs      SeaView      `json:"theirs"`
	CurrentTurn string       `json:"currentTurn"`
	LastShot    *Shot        `json:"lastShot,omitempty"`
	GameOver    bool         `json:"gameOver"`
	Winner      string       `json:"winner"`
	Reason      string       `json:"reason,omitempty"`
}

func (s *Sea) view(everything bool) SeaView {
	view := SeaView{Ships: []Ship{}, Sunk: []bool{}}
	for row := range s.shots {
		for col, fired := range s.shots[row] {
			switch {
			case !fired:
			case s.shipAt[row][col] != 0:
				view.Shots[row][col] = Hit
			default:
				view.Shots[row][col] = Miss
			}
		}
	}
	for i, ship := range s.ships {
		if everything || s.sunk(i) {
			view.Ships = append(view.Ships, ship)
			view.Sunk = append(view.Sunk, s.sunk(i))
		}
	}
	return view
}

// View never contains a ship of the opponent that is still afloat, the browser is not a place for secrets
func (g *BattleshipGame) View(playerID gameserver.PlayerID) any {
	seat, seated := g.playerIndex[playerID]

	view := View{
		Players:     make([]PlayerView, 0, len(g.players)),
		Seat:        -1,
		Phase:       g.phase(),
		FleetSizes:  FleetSizes,
		CurrentTurn: g.players[g.currentTurn].Nickname,
		LastShot:    g.lastShot,
		GameOver:    g.over,
		Reason:      g.reason,
	}

	if seated {
		view.Seat = seat
		view.Mine = g.seas[seat].view(true)
		view.Theirs = g.seas[1-seat].view(g.over)
	}
	if g.winner >= 0 {
		view.Winner = g.players[g.winner].Nickname
	}

	for i, player := range g.players {
		afloat := len(FleetSizes)
		for ship := range g.seas[i].ships {
			if g.seas[i].sunk(ship) {
				afloat--
			}
		}
		view.Players = append(view.Players, PlayerView{
			Seat:      i,
			Nickname:  player.Nickname,
			IsCurrent: !g.over && g.phase() == PhaseFiring && i == g.currentTurn,
			Placed:    g.placed(i),
			Afloat:    afloat,
		})
	}
	return view
}
