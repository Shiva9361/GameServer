package gems

import "github.com/Shiva9361/GameServer/gameserver"

type ReservedView struct {
	Level int   `json:"level"`
	Card  *Card `json:"card,omitempty"` // missing when only the owner may see it
}

type PlayerView struct {
	Seat      int             `json:"seat"`
	Nickname  string          `json:"nickname"`
	IsCurrent bool            `json:"isCurrent"`
	Left      bool            `json:"left"`
	Gems      [Colors + 1]int `json:"gems"`
	Cards     [Colors]int     `json:"cards"`
	Points    int             `json:"points"`
	Bought    int             `json:"bought"`
	Reserved  []ReservedView  `json:"reserved"`
	Patrons   int             `json:"patrons"`
}

type View struct {
	Players     []PlayerView    `json:"players"`
	Bank        [Colors + 1]int `json:"bank"`
	Table       [Levels][]*Card `json:"table"`
	Decks       [Levels]int     `json:"decks"`
	Patrons     []Patron        `json:"patrons"`
	CurrentTurn string          `json:"currentTurn"`
	Affordable  []int           `json:"affordable,omitempty"`
	CanReserve  bool            `json:"canReserve"`
	MustReturn  bool            `json:"mustReturn"`
	CanPass     bool            `json:"canPass"`
	LastRound   bool            `json:"lastRound"`
	Last        *Action         `json:"last,omitempty"`
	GameOver    bool            `json:"gameOver"`
	Winner      string          `json:"winner"`
	Reason      string          `json:"reason,omitempty"`
}

func (g *GemGame) View(playerID gameserver.PlayerID) any {
	view := View{
		Bank:        g.bank,
		Patrons:     append([]Patron{}, g.patrons...),
		CurrentTurn: g.players[g.currentTurn].Nickname,
		LastRound:   g.lastRound,
		Last:        g.last,
		GameOver:    g.over,
		Reason:      g.reason,
	}
	if g.winner >= 0 {
		view.Winner = g.players[g.winner].Nickname
	}
	for level, row := range g.table {
		view.Decks[level] = len(g.decks[level])
		for _, id := range row {
			if id == none {
				view.Table[level] = append(view.Table[level], nil)
			} else {
				view.Table[level] = append(view.Table[level], &Cards[id])
			}
		}
	}
	if !g.over && playerID == g.players[g.currentTurn].ID {
		view.MustReturn = g.mustReturn
		if !g.mustReturn {
			view.Affordable = g.affordable(g.currentTurn)
			view.CanReserve = g.canReserve(g.currentTurn)
			view.CanPass = g.stuck()
		}
	}

	for i, player := range g.players {
		h := g.hands[i]
		p := PlayerView{
			Seat:      i,
			Nickname:  player.Nickname,
			IsCurrent: !g.over && i == g.currentTurn,
			Left:      g.left[i],
			Gems:      h.gems,
			Cards:     h.cards,
			Points:    h.points,
			Bought:    h.bought,
			Reserved:  []ReservedView{},
			Patrons:   len(h.patrons),
		}
		for _, reserved := range h.reserved {
			card := &Cards[reserved.Card]
			shown := ReservedView{Level: card.Level}
			if !reserved.Hidden || player.ID == playerID || g.over {
				shown.Card = card
			}
			p.Reserved = append(p.Reserved, shown)
		}
		view.Players = append(view.Players, p)
	}
	return view
}
