package uno

import "math/rand"

type Color string

const (
	Red    Color = "red"
	Yellow Color = "yellow"
	Green  Color = "green"
	Blue   Color = "blue"
	Wild   Color = "wild"
)

var Colors = []Color{Red, Yellow, Green, Blue}

type Value string

const (
	Skip     Value = "skip"
	Reverse  Value = "reverse"
	DrawTwo  Value = "draw2"
	WildCard Value = "wild"
	WildFour Value = "wild4"
)

type Card struct {
	Color Color `json:"color"`
	Value Value `json:"value"`
}

const (
	HandSize = 7
	DeckSize = 108
)

// newDeck builds the standard deck: per colour one 0, two of each 1-9, skip, reverse and draw two,
// plus four wild and four wild draw four cards
func newDeck() []Card {
	deck := make([]Card, 0, DeckSize)

	for _, color := range Colors {
		deck = append(deck, Card{color, "0"})

		for n := '1'; n <= '9'; n++ {
			deck = append(deck, Card{color, Value(string(n))}, Card{color, Value(string(n))})
		}

		for _, action := range []Value{Skip, Reverse, DrawTwo} {
			deck = append(deck, Card{color, action}, Card{color, action})
		}
	}

	for i := 0; i < 4; i++ {
		deck = append(deck, Card{Wild, WildCard}, Card{Wild, WildFour})
	}

	return deck
}

func shuffle(cards []Card, rng *rand.Rand) {
	rng.Shuffle(len(cards), func(i, j int) {
		cards[i], cards[j] = cards[j], cards[i]
	})
}

func validColor(color Color) bool {
	for _, c := range Colors {
		if c == color {
			return true
		}
	}
	return false
}
