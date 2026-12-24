package lucky

import "strconv"

// Card is what is printed on it: "0" to "12", "+2" to "+10", "x2" or one of the actions
type Card string

const (
	Double Card = "x2"

	Freeze    Card = "freeze"
	FlipThree Card = "flip3"
	Chance    Card = "chance"
)

const (
	flipBonus = 15
	flipCount = 7
	goal      = 200
)

// number returns the value of a number card
func (c Card) number() (int, bool) {
	if c[0] == '+' {
		return 0, false
	}
	n, err := strconv.Atoi(string(c))
	return n, err == nil
}

// newDeck has as many cards of a number as the number itself, and a single 0
func newDeck() []Card {
	deck := []Card{"0"}
	for n := 1; n <= 12; n++ {
		for range n {
			deck = append(deck, Card(strconv.Itoa(n)))
		}
	}
	deck = append(deck, "+2", "+4", "+6", "+8", "+10", Double)
	for range 3 {
		deck = append(deck, Freeze, FlipThree, Chance)
	}
	return deck
}

// points adds up the cards. Only the numbers are doubled
func points(numbers, extras []Card) int {
	sum := 0
	for _, card := range numbers {
		n, _ := card.number()
		sum += n
	}
	for _, card := range extras {
		if card == Double {
			sum *= 2
		}
	}
	for _, card := range extras {
		if card[0] == '+' {
			n, _ := strconv.Atoi(string(card[1:]))
			sum += n
		}
	}
	if len(numbers) >= flipCount {
		sum += flipBonus
	}
	return sum
}
