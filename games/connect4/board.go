package connect4

const (
	Rows     = 6
	Cols     = 7
	ConnectN = 4
)

type Board [Rows][Cols]int // 0 is empty, otherwise seat + 1

// directions to scan along a line through the last disc, the opposite direction is walked as well
var directions = [4][2]int{
	{0, 1},  // horizontal
	{1, 0},  // vertical
	{1, 1},  // diagonal down-right
	{1, -1}, // diagonal down-left
}

func (b *Board) inside(row, col int) bool {
	return row >= 0 && row < Rows && col >= 0 && col < Cols
}

// dropRow returns the row a disc dropped in the column would land on, or -1 when the column is full
func (b *Board) dropRow(col int) int {
	for row := Rows - 1; row >= 0; row-- {
		if b[row][col] == 0 {
			return row
		}
	}
	return -1
}

func (b *Board) full() bool {
	for col := 0; col < Cols; col++ {
		if b[0][col] == 0 {
			return false
		}
	}
	return true
}

// winningLine returns the cells of the connected line going through (row, col), nil when there is none
func (b *Board) winningLine(row, col int) [][2]int {
	disc := b[row][col]
	if disc == 0 {
		return nil
	}

	for _, d := range directions {
		line := [][2]int{{row, col}}

		for _, sign := range [2]int{1, -1} {
			r, c := row+d[0]*sign, col+d[1]*sign
			for b.inside(r, c) && b[r][c] == disc {
				line = append(line, [2]int{r, c})
				r, c = r+d[0]*sign, c+d[1]*sign
			}
		}

		if len(line) >= ConnectN {
			return line
		}
	}
	return nil
}
