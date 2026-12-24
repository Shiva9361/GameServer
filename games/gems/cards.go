package gems

const (
	Colors = 5 // white, blue, green, red, black
	Gold   = 5 // stands in for any color
	Levels = 3
)

type Card struct {
	ID     int         `json:"id"`
	Level  int         `json:"level"` // 0 to 2
	Color  int         `json:"color"` // the discount it gives
	Points int         `json:"points"`
	Cost   [Colors]int `json:"cost"`
}

type Patron struct {
	ID    int         `json:"id"`
	Needs [Colors]int `json:"needs"` // cards, not gems
}

const patronPoints = 3

// A card is described once and exists in all five colors, so every color is worth the same. The costs are relative:
// the first is the color of the card itself, the next is the color after it, and so on
var blueprints = [Levels][]struct {
	points int
	cost   [Colors]int
}{
	{
		{0, [Colors]int{0, 1, 1, 1, 1}},
		{0, [Colors]int{0, 1, 2, 1, 1}},
		{0, [Colors]int{0, 2, 2, 0, 1}},
		{0, [Colors]int{1, 3, 1, 0, 0}},
		{0, [Colors]int{0, 0, 0, 2, 1}},
		{0, [Colors]int{0, 0, 2, 0, 2}},
		{0, [Colors]int{0, 0, 0, 3, 0}},
		{1, [Colors]int{0, 4, 0, 0, 0}},
	},
	{
		{1, [Colors]int{0, 3, 2, 2, 0}},
		{1, [Colors]int{2, 0, 3, 0, 3}},
		{2, [Colors]int{0, 1, 4, 2, 0}},
		{2, [Colors]int{0, 0, 0, 5, 3}},
		{2, [Colors]int{0, 0, 5, 0, 0}},
		{3, [Colors]int{6, 0, 0, 0, 0}},
	},
	{
		{3, [Colors]int{0, 3, 3, 5, 3}},
		{4, [Colors]int{0, 0, 0, 0, 7}},
		{4, [Colors]int{3, 0, 0, 3, 6}},
		{5, [Colors]int{3, 0, 0, 0, 7}},
	},
}

var Cards = allCards()

var Patrons = allPatrons()

func allCards() []Card {
	var cards []Card
	for level, prints := range blueprints {
		for _, print := range prints {
			for color := range Colors {
				card := Card{ID: len(cards), Level: level, Color: color, Points: print.points}
				for i, n := range print.cost {
					card.Cost[(color+i)%Colors] = n
				}
				cards = append(cards, card)
			}
		}
	}
	return cards
}

func allPatrons() []Patron {
	var patrons []Patron
	for color := range Colors {
		var two, three [Colors]int
		two[color], two[(color+1)%Colors] = 4, 4
		three[color], three[(color+1)%Colors], three[(color+2)%Colors] = 3, 3, 3
		patrons = append(patrons, Patron{2 * color, two}, Patron{2*color + 1, three})
	}
	return patrons
}
