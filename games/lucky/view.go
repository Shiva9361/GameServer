package lucky

import "github.com/Shiva9361/GameServer/gameserver"

type PlayerView struct {
	Seat      int    `json:"seat"`
	Nickname  string `json:"nickname"`
	IsCurrent bool   `json:"isCurrent"`
	Left      bool   `json:"left"`
	Status    string `json:"status"`
	Numbers   []Card `json:"numbers"`
	Extras    []Card `json:"extras"`
	Chance    bool   `json:"chance"`
	Points    int    `json:"points"` // what the cards are worth right now
	Gained    int    `json:"gained"`
	Total     int    `json:"total"`
}

type View struct {
	Players     []PlayerView `json:"players"`
	Phase       string       `json:"phase"`
	Round       int          `json:"round"`
	Deck        int          `json:"deck"`
	CurrentTurn string       `json:"currentTurn"`
	Action      Card         `json:"action,omitempty"` // the card that needs a target
	Targets     []int        `json:"targets,omitempty"`
	CanStay     bool         `json:"canStay"`
	Events      []Event      `json:"events"`
	GameOver    bool         `json:"gameOver"`
	Winner      string       `json:"winner"`
	Reason      string       `json:"reason,omitempty"`
}

func (g *LuckyGame) View(playerID gameserver.PlayerID) any {
	seat := g.current()
	mine := !g.over && g.players[seat].ID == playerID
	view := View{
		Phase:       g.phase,
		Round:       g.round,
		Deck:        len(g.deck),
		CurrentTurn: g.players[seat].Nickname,
		CanStay:     mine && g.phase == PhasePlay && !g.hands[seat].empty(),
		Events:      append([]Event{}, g.events...),
		GameOver:    g.over,
		Reason:      g.reason,
	}
	if g.phase == PhaseTarget {
		view.Action = g.action
		if mine {
			view.Targets = g.targets(g.chooser, g.action)
		}
	}
	if g.winner >= 0 {
		view.Winner = g.players[g.winner].Nickname
	}
	for i, player := range g.players {
		h := g.hands[i]
		p := PlayerView{
			Seat:      i,
			Nickname:  player.Nickname,
			IsCurrent: !g.over && i == seat,
			Left:      h.status == Left,
			Status:    h.status,
			Numbers:   append([]Card{}, h.numbers...),
			Extras:    append([]Card{}, h.extras...),
			Chance:    h.chance,
			Gained:    h.gained,
			Total:     h.total,
		}
		if h.status != Bust && h.status != Left {
			p.Points = points(h.numbers, h.extras)
		}
		view.Players = append(view.Players, p)
	}
	return view
}
