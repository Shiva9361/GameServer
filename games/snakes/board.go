package snakes

const LastSquare = 100

type Link struct {
	From int `json:"from"`
	To   int `json:"to"`
}

// Links are the ladders (up) and snakes (down). The end of a link is never the start of another one
var Links = []Link{
	{2, 23}, {8, 34}, {20, 77}, {32, 68}, {41, 79}, {74, 88}, {82, 100}, {85, 95},
	{29, 9}, {38, 15}, {47, 5}, {53, 33}, {62, 37}, {86, 54}, {92, 70}, {97, 25},
}

func follow(square int) int {
	for _, link := range Links {
		if link.From == square {
			return link.To
		}
	}
	return square
}
