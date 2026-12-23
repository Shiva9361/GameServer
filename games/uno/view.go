package uno

import "github.com/Shiva9361/GameServer/gameserver"

type PlayerView struct {
	Seat      int    `json:"seat"`
	Nickname  string `json:"nickname"`
	CardCount int    `json:"cardCount"`
	IsCurrent bool   `json:"isCurrent"`
	Left      bool   `json:"left"`
}

type View struct {
	Players       []PlayerView `json:"players"`
	Seat          int          `json:"seat"`
	Hand          []Card       `json:"hand"`
	TopCard       Card         `json:"topCard"`
	CurrentColor  Color        `json:"currentColor"`
	Direction     int          `json:"direction"`
	DrawPileCount int          `json:"drawPileCount"`
	CurrentTurn   string       `json:"currentTurn"`
	TurnState     TurnState    `json:"turnState"`
	Playable      []int        `json:"playable,omitempty"`
	CanPass       bool         `json:"canPass"`
	LastEvent     string       `json:"lastEvent,omitempty"`
	GameOver      bool         `json:"gameOver"`
	Winner        string       `json:"winner"`
}

// View only ever contains the hand of the player it is built for, everybody else is a card count
func (g *UnoGame) View(playerID gameserver.PlayerID) any {
	seat, seated := g.playerIndex[playerID]

	view := View{
		Players:       make([]PlayerView, 0, len(g.players)),
		Seat:          -1,
		Hand:          []Card{},
		TopCard:       g.discardPile[len(g.discardPile)-1],
		CurrentColor:  g.currentColor,
		Direction:     g.direction,
		DrawPileCount: len(g.drawPile),
		CurrentTurn:   g.players[g.currentTurn].Nickname,
		TurnState:     g.turnState,
		LastEvent:     g.lastEvent,
		GameOver:      g.over,
	}

	if seated {
		view.Seat = seat
		view.Hand = append(view.Hand, g.hands[seat]...)
	}

	if g.over {
		view.Winner = g.players[g.winner].Nickname
	} else if playerID == g.currentPlayer() {
		view.Playable = g.playable()
		view.CanPass = g.turnState == WaitingForPlayOrPass
	}

	for i, player := range g.players {
		view.Players = append(view.Players, PlayerView{
			Seat:      i,
			Nickname:  player.Nickname,
			CardCount: len(g.hands[i]),
			IsCurrent: !g.over && i == g.currentTurn,
			Left:      g.left[i],
		})
	}

	return view
}
