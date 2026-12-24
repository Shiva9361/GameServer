package realms

import "github.com/Shiva9361/GameServer/gameserver"

type PlayerView struct {
	Seat      int    `json:"seat"`
	Nickname  string `json:"nickname"`
	IsCurrent bool   `json:"isCurrent"`
	Left      bool   `json:"left"`
	Grid      Grid   `json:"grid"`
	Score     Score  `json:"score"`
}

type SlotView struct {
	Domino *Domino `json:"domino,omitempty"`
	Number int     `json:"number"` // a high number is a good domino and a late turn
	Seat   int     `json:"seat"`   // -1 while it is free
	Done   bool    `json:"done"`
}

type View struct {
	Players     []PlayerView `json:"players"`
	Line        []SlotView   `json:"line"`
	Next        []SlotView   `json:"next"`
	Step        string       `json:"step"`
	Rounds      int          `json:"rounds"` // lines that are still to come
	CurrentTurn string       `json:"currentTurn"`
	LegalMoves  []Place      `json:"legalMoves,omitempty"` // for the domino of the player
	MustDiscard bool         `json:"mustDiscard"`
	Last        *LastPlace   `json:"last,omitempty"`
	GameOver    bool         `json:"gameOver"`
	Winner      string       `json:"winner"`
	Reason      string       `json:"reason,omitempty"`
}

func (g *RealmGame) View(playerID gameserver.PlayerID) any {
	seat := 0
	if g.at < len(g.line) {
		seat = g.current()
	}
	view := View{
		Line:        slots(g.line),
		Next:        slots(g.next),
		Step:        g.step,
		Rounds:      len(g.deck) / g.kings,
		CurrentTurn: g.players[seat].Nickname,
		Last:        g.last,
		GameOver:    g.over,
		Reason:      g.reason,
	}
	for i := range view.Line {
		view.Line[i].Done = i < g.at
	}
	if g.winner >= 0 {
		view.Winner = g.players[g.winner].Nickname
	}
	if !g.over && g.players[seat].ID == playerID && g.step == StepPlace {
		view.LegalMoves = g.grids[seat].legalPlaces(Dominoes[g.line[g.at].Domino])
		view.MustDiscard = len(view.LegalMoves) == 0
	}
	for i, player := range g.players {
		view.Players = append(view.Players, PlayerView{
			Seat:      i,
			Nickname:  player.Nickname,
			IsCurrent: !g.over && i == seat,
			Left:      g.left[i],
			Grid:      *g.grids[i],
			Score:     g.grids[i].score(),
		})
	}
	return view
}

func slots(line []Slot) []SlotView {
	views := make([]SlotView, 0, len(line))
	for _, slot := range line {
		view := SlotView{Number: slot.Domino + 1, Seat: slot.Seat}
		if slot.Domino != nobody {
			view.Domino = &Dominoes[slot.Domino]
		}
		views = append(views, view)
	}
	return views
}
