package checkers

const Size = 8

type Piece int

const (
	Empty Piece = iota
	Man0        // seat 0 starts at the bottom and moves up, towards row 0
	Man1
	King0
	King1
)

type Board [Size][Size]Piece

type Square struct {
	Row int `json:"row"`
	Col int `json:"col"`
}

// Move is one step or one jump, a multi jump is a series of moves
type Move struct {
	From    Square `json:"from"`
	To      Square `json:"to"`
	Capture bool   `json:"capture"`
}

func (p Piece) owner() int {
	switch p {
	case Man0, King0:
		return 0
	case Man1, King1:
		return 1
	}
	return -1
}

func (p Piece) king() bool {
	return p == King0 || p == King1
}

func inside(row, col int) bool {
	return row >= 0 && row < Size && col >= 0 && col < Size
}

func startBoard() Board {
	var b Board
	for row := 0; row < Size; row++ {
		for col := 0; col < Size; col++ {
			if (row+col)%2 == 0 {
				continue // only the dark squares are used
			}
			switch {
			case row < 3:
				b[row][col] = Man1
			case row > 4:
				b[row][col] = Man0
			}
		}
	}
	return b
}

// pieceMoves are the steps and jumps of one piece, without looking at whether a capture is forced
func (b *Board) pieceMoves(from Square) (steps, jumps []Move) {
	piece := b[from.Row][from.Col]
	seat := piece.owner()
	if seat < 0 {
		return nil, nil
	}

	for _, dr := range [2]int{-1, 1} {
		if !piece.king() && (dr == -1) != (seat == 0) {
			continue
		}
		for _, dc := range [2]int{-1, 1} {
			row, col := from.Row+dr, from.Col+dc
			if !inside(row, col) {
				continue
			}
			if b[row][col] == Empty {
				steps = append(steps, Move{From: from, To: Square{row, col}})
				continue
			}
			if b[row][col].owner() == seat {
				continue
			}
			if row, col = row+dr, col+dc; inside(row, col) && b[row][col] == Empty {
				jumps = append(jumps, Move{From: from, To: Square{row, col}, Capture: true})
			}
		}
	}
	return steps, jumps
}

// legalMoves of a seat, when there is a capture only captures are legal
func (b *Board) legalMoves(seat int) []Move {
	var steps, jumps []Move
	for row := range b {
		for col := range b[row] {
			if b[row][col].owner() == seat {
				s, j := b.pieceMoves(Square{row, col})
				steps, jumps = append(steps, s...), append(jumps, j...)
			}
		}
	}
	if len(jumps) > 0 {
		return jumps
	}
	return steps
}

func (b *Board) count(seat int) int {
	n := 0
	for row := range b {
		for _, piece := range b[row] {
			if piece.owner() == seat {
				n++
			}
		}
	}
	return n
}
