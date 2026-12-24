package tilework

const (
	Colors = 5
	Size   = 5

	perColor   = 20
	perFactory = 4

	Floor  = -1 // a line to put tiles on
	Marker = -1 // the starting player marker among the tiles of a floor
)

var floorPoints = []int{-1, -1, -2, -2, -2, -3, -3}

type Line struct {
	Color int `json:"color"`
	Count int `json:"count"`
}

// Mat is what a player has in front of them. Line i holds i+1 tiles
type Mat struct {
	Lines [Size]Line       `json:"lines"`
	Wall  [Size][Size]bool `json:"wall"`
	Floor []int            `json:"floor"`
	Score int              `json:"score"`
}

// Column is where a color belongs in a row of the wall, every row is shifted by one
func Column(row, color int) int {
	return (color + row) % Size
}

func (m *Mat) accepts(line, color int) bool {
	if line == Floor {
		return true
	}
	at := m.Lines[line]
	return !m.Wall[line][Column(line, color)] && (at.Count == 0 || at.Color == color) && at.Count <= line
}

func (m *Mat) legalLines(color int) []int {
	lines := []int{}
	for line := range Size {
		if m.accepts(line, color) {
			lines = append(lines, line)
		}
	}
	return lines
}

// add puts tiles on a line, what does not fit falls on the floor. The tiles that do not fit there either are returned
func (m *Mat) add(line, color, count int) (discarded int) {
	if line != Floor {
		fits := min(count, line+1-m.Lines[line].Count)
		m.Lines[line] = Line{color, m.Lines[line].Count + fits}
		count -= fits
	}
	for ; count > 0; count-- {
		if len(m.Floor) >= len(floorPoints) {
			return count
		}
		m.Floor = append(m.Floor, color)
	}
	return 0
}

// tile moves every full line to the wall and clears the floor. The discarded tiles are counted by color
func (m *Mat) tile() (points int, discarded [Colors]int) {
	before := m.Score
	for row := range Size {
		line := m.Lines[row]
		if line.Count <= row {
			continue
		}
		col := Column(row, line.Color)
		m.Wall[row][col] = true
		m.Score += m.worth(row, col)
		discarded[line.Color] += row
		m.Lines[row] = Line{}
	}
	for i, tile := range m.Floor {
		m.Score += floorPoints[i]
		if tile != Marker {
			discarded[tile]++
		}
	}
	m.Floor = nil
	m.Score = max(m.Score, 0)
	return m.Score - before, discarded
}

// worth is one point for every tile of the row and of the column that the new tile is connected to
func (m *Mat) worth(row, col int) int {
	run := func(dr, dc int) int {
		n := 0
		for r, c := row+dr, col+dc; r >= 0 && r < Size && c >= 0 && c < Size && m.Wall[r][c]; r, c = r+dr, c+dc {
			n++
		}
		return n
	}
	across, down := run(0, -1)+run(0, 1), run(-1, 0)+run(1, 0)
	switch {
	case across > 0 && down > 0:
		return across + down + 2
	default:
		return across + down + 1
	}
}

func (m *Mat) rows() int {
	n := 0
	for _, row := range m.Wall {
		if row == [Size]bool{true, true, true, true, true} {
			n++
		}
	}
	return n
}

// bonus is 2 for a row, 7 for a column and 10 for all tiles of a color
func (m *Mat) bonus() int {
	points := 2 * m.rows()
	for i := range Size {
		column, color := true, true
		for row := range Size {
			column = column && m.Wall[row][i]
			color = color && m.Wall[row][Column(row, i)]
		}
		if column {
			points += 7
		}
		if color {
			points += 10
		}
	}
	return points
}
