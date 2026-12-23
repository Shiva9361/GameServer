package reversi

const Size = 8

// Board holds 0 for an empty square, otherwise seat + 1
type Board [Size][Size]int

type Square struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

func inside(row, col int) bool {
	return row >= 0 && row < Size && col >= 0 && col < Size
}

func startBoard() Board {
	var b Board
	b[3][3], b[4][4] = 2, 2
	b[3][4], b[4][3] = 1, 1
	return b
}

// flips are the discs that turn over when the seat plays on a square, none means the move is illegal
func (b *Board) flips(at Square, seat int) []Square {
	if !inside(at.Row, at.Col) || b[at.Row][at.Col] != 0 {
		return nil
	}

	var flipped []Square
	mine, theirs := seat+1, 2-seat

	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			var line []Square
			row, col := at.Row+dr, at.Col+dc
			for inside(row, col) && b[row][col] == theirs {
				line = append(line, Square{row, col})
				row, col = row+dr, col+dc
			}
			if inside(row, col) && b[row][col] == mine {
				flipped = append(flipped, line...)
			}
		}
	}
	return flipped
}

func (b *Board) legalMoves(seat int) []Square {
	var moves []Square
	for row := range b {
		for col := range b[row] {
			if at := (Square{row, col}); len(b.flips(at, seat)) > 0 {
				moves = append(moves, at)
			}
		}
	}
	return moves
}

func (b *Board) count(seat int) int {
	n := 0
	for row := range b {
		for _, disc := range b[row] {
			if disc == seat+1 {
				n++
			}
		}
	}
	return n
}
