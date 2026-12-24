package temple

import "github.com/Shiva9361/GameServer/gameserver"

// CardView is a card with the index that commands use
type CardView struct {
	ID int `json:"id"`
	Card
}

type PlayerView struct {
	Seat      int         `json:"seat"`
	Nickname  string      `json:"nickname"`
	IsCurrent bool        `json:"isCurrent"`
	Hand      [2]CardView `json:"hand"`
	Pieces    int         `json:"pieces"`
}

type View struct {
	Players     []PlayerView `json:"players"`
	Board       Board        `json:"board"`
	Spare       CardView     `json:"spare"`
	CurrentTurn string       `json:"currentTurn"`
	LegalMoves  []Move       `json:"legalMoves,omitempty"`
	MustPass    bool         `json:"mustPass"`
	LastMove    *Move        `json:"lastMove,omitempty"`
	GameOver    bool         `json:"gameOver"`
	Winner      string       `json:"winner"`
	Reason      string       `json:"reason,omitempty"`
}

func (g *TempleGame) View(playerID gameserver.PlayerID) any {
	view := View{
		Board:       g.board,
		Spare:       CardView{g.spare, Cards[g.spare]},
		CurrentTurn: g.players[g.currentTurn].Nickname,
		LastMove:    g.lastMove,
		GameOver:    g.over,
		Reason:      g.reason,
	}
	if g.winner >= 0 {
		view.Winner = g.players[g.winner].Nickname
	}
	if !g.over && playerID == g.players[g.currentTurn].ID {
		view.LegalMoves = append(view.LegalMoves, g.legal...)
		view.MustPass = len(g.legal) == 0
	}

	for i, player := range g.players {
		pieces := 0
		for _, row := range g.board {
			for _, piece := range row {
				if owner(piece) == i {
					pieces++
				}
			}
		}
		view.Players = append(view.Players, PlayerView{
			Seat:      i,
			Nickname:  player.Nickname,
			IsCurrent: !g.over && i == g.currentTurn,
			Hand:      [2]CardView{{g.hands[i][0], Cards[g.hands[i][0]]}, {g.hands[i][1], Cards[g.hands[i][1]]}},
			Pieces:    pieces,
		})
	}
	return view
}
