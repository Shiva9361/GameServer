package temple

const Size = 5

// Board holds 0 for an empty square, otherwise 2*seat + 1 for a student and 2*seat + 2 for a master
type Board [Size][Size]int

type Square struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// Step is seen by the player who uses the card, forward is away from them
type Step struct {
	Forward int `json:"forward"`
	Right   int `json:"right"`
}

type Card struct {
	Name  string `json:"name"`
	Steps []Step `json:"steps"`
}

type Move struct {
	Card int    `json:"card"`
	From Square `json:"from"`
	To   Square `json:"to"`
}

// Cards are the ways to move, five of them are used in a game
var Cards = []Card{
	{"Tiger", []Step{{2, 0}, {-1, 0}}},
	{"Dragon", []Step{{1, -2}, {1, 2}, {-1, -1}, {-1, 1}}},
	{"Frog", []Step{{0, -2}, {1, -1}, {-1, 1}}},
	{"Rabbit", []Step{{0, 2}, {1, 1}, {-1, -1}}},
	{"Crab", []Step{{1, 0}, {0, -2}, {0, 2}}},
	{"Elephant", []Step{{0, -1}, {0, 1}, {1, -1}, {1, 1}}},
	{"Goose", []Step{{0, -1}, {1, -1}, {0, 1}, {-1, 1}}},
	{"Rooster", []Step{{0, -1}, {-1, -1}, {0, 1}, {1, 1}}},
	{"Monkey", []Step{{1, -1}, {1, 1}, {-1, -1}, {-1, 1}}},
	{"Mantis", []Step{{1, -1}, {1, 1}, {-1, 0}}},
	{"Horse", []Step{{1, 0}, {0, -1}, {-1, 0}}},
	{"Ox", []Step{{1, 0}, {0, 1}, {-1, 0}}},
	{"Crane", []Step{{1, 0}, {-1, -1}, {-1, 1}}},
	{"Boar", []Step{{1, 0}, {0, -1}, {0, 1}}},
	{"Eel", []Step{{1, -1}, {-1, -1}, {0, 1}}},
	{"Cobra", []Step{{0, -1}, {1, 1}, {-1, 1}}},
}

func startBoard() Board {
	var b Board
	for col := range Size {
		b[4][col], b[0][col] = 1, 3
	}
	b[4][2], b[0][2] = 2, 4
	return b
}

// the first seat sits at the bottom
func temple(seat int) Square {
	return Square{4 - 4*seat, 2}
}

func owner(piece int) int {
	return (piece+1)/2 - 1 // -1 for an empty square
}

func master(piece int) bool {
	return piece > 0 && piece%2 == 0
}

func (b *Board) legalMoves(seat int, hand [2]int) []Move {
	var moves []Move
	direction := 1 - 2*seat

	for _, card := range hand {
		for row := range Size {
			for col := range Size {
				if owner(b[row][col]) != seat {
					continue
				}
				for _, step := range Cards[card].Steps {
					to := Square{row - direction*step.Forward, col + direction*step.Right}
					if to.Row < 0 || to.Row >= Size || to.Col < 0 || to.Col >= Size || owner(b[to.Row][to.Col]) == seat {
						continue
					}
					moves = append(moves, Move{card, Square{row, col}, to})
				}
			}
		}
	}
	return moves
}
