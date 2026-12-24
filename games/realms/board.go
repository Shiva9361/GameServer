package realms

// The castle is in the middle of a grid that is big enough for every kingdom of 5 x 5 around it
const (
	Size   = 9
	Middle = 4
	Limit  = 5
)

const (
	Empty = iota
	Field
	Forest
	Lake
	Meadow
	Marsh
	Mine
	Castle
)

type Half struct {
	Land   int `json:"land"`
	Crowns int `json:"crowns"`
}

type Domino [2]Half

// Dominoes are sorted, the ones at the end are worth more
var Dominoes = []Domino{
	{{Field, 0}, {Field, 0}},
	{{Field, 0}, {Field, 0}},
	{{Forest, 0}, {Forest, 0}},
	{{Forest, 0}, {Forest, 0}},
	{{Forest, 0}, {Forest, 0}},
	{{Forest, 0}, {Forest, 0}},
	{{Lake, 0}, {Lake, 0}},
	{{Lake, 0}, {Lake, 0}},
	{{Lake, 0}, {Lake, 0}},
	{{Meadow, 0}, {Meadow, 0}},
	{{Meadow, 0}, {Meadow, 0}},
	{{Marsh, 0}, {Marsh, 0}},
	{{Field, 0}, {Forest, 0}},
	{{Field, 0}, {Lake, 0}},
	{{Field, 0}, {Meadow, 0}},
	{{Field, 0}, {Marsh, 0}},
	{{Forest, 0}, {Lake, 0}},
	{{Forest, 0}, {Meadow, 0}},
	{{Field, 1}, {Forest, 0}},
	{{Field, 1}, {Lake, 0}},
	{{Field, 1}, {Meadow, 0}},
	{{Field, 1}, {Marsh, 0}},
	{{Field, 1}, {Mine, 0}},
	{{Forest, 1}, {Field, 0}},
	{{Forest, 1}, {Field, 0}},
	{{Forest, 1}, {Field, 0}},
	{{Forest, 1}, {Field, 0}},
	{{Forest, 1}, {Lake, 0}},
	{{Forest, 1}, {Meadow, 0}},
	{{Lake, 1}, {Field, 0}},
	{{Lake, 1}, {Field, 0}},
	{{Lake, 1}, {Forest, 0}},
	{{Lake, 1}, {Forest, 0}},
	{{Lake, 1}, {Forest, 0}},
	{{Lake, 1}, {Forest, 0}},
	{{Field, 0}, {Meadow, 1}},
	{{Lake, 0}, {Meadow, 1}},
	{{Field, 0}, {Marsh, 1}},
	{{Meadow, 0}, {Marsh, 1}},
	{{Mine, 1}, {Field, 0}},
	{{Field, 0}, {Meadow, 2}},
	{{Lake, 0}, {Meadow, 2}},
	{{Field, 0}, {Marsh, 2}},
	{{Meadow, 0}, {Marsh, 2}},
	{{Mine, 2}, {Field, 0}},
	{{Marsh, 0}, {Mine, 2}},
	{{Marsh, 0}, {Mine, 2}},
	{{Field, 0}, {Mine, 3}},
}

type Grid [Size][Size]Half

// Place is where the first half goes, the second one is next to it: 0 right, 1 down, 2 left, 3 up
type Place struct {
	Row int `json:"row"`
	Col int `json:"col"`
	Dir int `json:"dir"`
}

var directions = [4][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}

func newGrid() *Grid {
	var grid Grid
	grid[Middle][Middle] = Half{Land: Castle}
	return &grid
}

func inside(row, col int) bool {
	return row >= 0 && row < Size && col >= 0 && col < Size
}

func (g *Grid) fits(domino Domino, at Place) bool {
	if at.Dir < 0 || at.Dir > 3 || !inside(at.Row, at.Col) {
		return false
	}
	row, col := at.Row+directions[at.Dir][0], at.Col+directions[at.Dir][1]
	if !inside(row, col) || g[at.Row][at.Col].Land != Empty || g[row][col].Land != Empty {
		return false
	}

	top, bottom, left, right := min(at.Row, row), max(at.Row, row), min(at.Col, col), max(at.Col, col)
	for r := range g {
		for c := range g[r] {
			if g[r][c].Land != Empty {
				top, bottom, left, right = min(top, r), max(bottom, r), min(left, c), max(right, c)
			}
		}
	}
	if bottom-top >= Limit || right-left >= Limit {
		return false
	}

	return g.touches(domino[0], at.Row, at.Col) || g.touches(domino[1], row, col)
}

// touches says whether the half is next to the same land or the castle
func (g *Grid) touches(half Half, row, col int) bool {
	for _, d := range directions {
		if r, c := row+d[0], col+d[1]; inside(r, c) && (g[r][c].Land == half.Land || g[r][c].Land == Castle) {
			return true
		}
	}
	return false
}

func (g *Grid) legalPlaces(domino Domino) []Place {
	var places []Place
	for row := range Size {
		for col := range Size {
			for dir := range directions {
				if at := (Place{row, col, dir}); g.fits(domino, at) {
					places = append(places, at)
				}
			}
		}
	}
	return places
}

func (g *Grid) put(domino Domino, at Place) {
	g[at.Row][at.Col] = domino[0]
	g[at.Row+directions[at.Dir][0]][at.Col+directions[at.Dir][1]] = domino[1]
}

// Score is squares times crowns for every area. The rest decides ties
type Score struct {
	Points  int `json:"points"`
	Largest int `json:"largest"`
	Crowns  int `json:"crowns"`
}

func (s Score) beats(other Score) bool {
	if s.Points != other.Points {
		return s.Points > other.Points
	}
	if s.Largest != other.Largest {
		return s.Largest > other.Largest
	}
	return s.Crowns > other.Crowns
}

func (g *Grid) score() Score {
	var score Score
	var seen [Size][Size]bool
	var walk func(row, col, land int) (int, int)
	walk = func(row, col, land int) (squares, crowns int) {
		if !inside(row, col) || seen[row][col] || g[row][col].Land != land {
			return 0, 0
		}
		seen[row][col] = true
		squares, crowns = 1, g[row][col].Crowns
		for _, d := range directions {
			s, c := walk(row+d[0], col+d[1], land)
			squares, crowns = squares+s, crowns+c
		}
		return squares, crowns
	}
	for row := range g {
		for col := range g[row] {
			if land := g[row][col].Land; land != Empty && land != Castle {
				squares, crowns := walk(row, col, land)
				score.Points += squares * crowns
				score.Crowns += crowns
				score.Largest = max(score.Largest, squares)
			}
		}
	}
	return score
}
