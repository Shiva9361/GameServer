# Endpoints available from backend

Although there are endpoints available for room creating / joining and creating a webworker, the architecture design is such that
the games don't need to know anything about how to route information, the games are provided required data through 
session storage and can communicate with the backend through the abstracted socket that is provided.

# Socket Messages

## Lobby state 
### Games do not need to worry about this
- Nicknames are distinct within a room, ignoring case. The server refuses a second one, so games can use them to tell players apart.
- `ready` means connected. The host can start when everybody is.

```json=
{
    type : "lobby",
    players : [
        {
            nickname: "the nickname",
            ready: "boolean saying whether a player is connected or not"
        }
    ]
    host : "nickname of the host"
    roomID : "exactly what it says"
}
```

## Game state

The game server allows games to send the following view type to the client

```json=
{
    type: "game"
    view: {any object the game wants to use, the client side and server side of the game need to agree on it.}
}
```

In order to do this, for each player, the game backend needs to expose a View method which takes the playerID as parameter

Commands can be sent in the same way, the server abstracts the entire command, so the game can decide that command structure,
and set it as a json directly which will be forwarded to the game 

An example
```
{
    type: "type of command"
    payload: "the payload the game backend is expecting for this command"
}
```

In order to handle this, the Game server needs to have a Handle function which takes the playerID and the command

## Game over

When `Handle` returns `finished = true` the room sends every player the final view with the type `game-over` instead of `game`,
and ignores every command after that.

```json=
{
    type: "game-over"
    view: {the final view, built by the same View method}
}
```

A player that reconnects after the game ended gets `game-over` again. Put `gameOver` and `winner` (the nickname, empty for a draw)
in the view and draw the result from those.

## Players that disconnect or leave

A disconnected player has 60 seconds to come back. After that, or after the command `leave`, they are out: in the lobby the seat is
free again and the next player becomes the host, in a running game the room calls `Leave` on the game.

```go=
Leave(playerID PlayerID) (finished bool)
```

The game has to go on without the player or finish, it must never wait for their turn again. With two players the other one wins.

While a game is running everybody is told who is connected. The game shell shows this, games do not need to worry about it.

```json=
{
    type: "presence"
    players: [ { nickname: "", connected: true, left: false, graceMs: 0 } ]
}
```

A room is removed when everybody left or 5 minutes after the game ended. The times are in `gameserver.Config`.

## Closed connections

| Code | Meaning | What the client does |
|---|---|---|
| 4001 | the player connected from another tab | asks whether to take it back |
| 4002 | the player left or the room is over | goes to the hub |
| 4004 | there is no such room or player | goes to the hub |
| anything else | the connection was lost | reconnects |

## Concurrency

Every room is one goroutine that owns all of its state and calls the game, so a game needs no locks. Everybody else sends the room
events with `post`. Writing to a socket happens in a goroutine per connection behind a queue, a client that does not keep up is
dropped and gets the current state when it reconnects.

## Rejected commands

When `Handle` returns an error the text of the error is sent to the player that sent the command, nobody else hears about it and the
game is not changed.

```json=
{
    type: "error"
    view: "not your turn"
}
```

The client shows it as a short message, games do not have to do anything.

## Creating and joining rooms

- `POST /api/rooms?nickname=` with the body `{"game": "the id of the game"}` creates a room for that game, the id has to be registered
- `POST /api/rooms/{room}?nickname=&game=` joins a room. When `game` is sent and the room is playing something else the answer is a 409. A full or started
  room and a nickname that is taken are a 409 too, the text says which
- Both answer with `game`, `roomID`, `playerID` and `nickname`. "Join with code" on the first page leaves `game` out and opens whatever comes back
- `/?room={room}` is the link that "Share link" sends, it opens the form to join with the code filled in. The share menu needs https, without it
  the link is copied

## The client side of a game

A game is a module at `games/<id>/web/game.js` that exports a `GameView` class which extends `GameShell` from `web/game-shell.js`.
The shell has the top bar, the players, the status, the leave button and the result, the game only brings its board. The methods to
fill in are listed at the top of `game-shell.js`, `games/reversi/web` is a small example.

On a phone the page is one screen that does not scroll: bar, players, board, and the panel with the buttons at the bottom. The stage
gets the height that is left and is a size container, so a board uses `var(--board)`, or `cqw` and `cqh`, to fit into it. A game with
more on the table scrolls inside of the stage. `e2e/phone.spec.js` checks this for every game in five sizes.

- `setup(stage)` creates the board, `draw(view, previous)` shows a view. `previous` is `null` after a page refresh
- `status(view)` is the line about what is going on
- `this.send(type, payload)` sends a command
- `styles.css` is loaded before the game is shown, `cover.svg` is the picture in the hub (400 x 280, see `tools/covers.mjs`)
- The colours and sizes are the variables in `web/main.css`

In the browser `web/` is the root, so a game imports `../../../dom.js`.

# Registering a Game to the Server

- Add the game files in the games folder, as a sibling directory of the ludo example. Only the `web` folder of a game is served
- import the backend in the main.go file 
- Have a NewGame constructor for you game that can be used as follows 

```go=
server.RegisterGame(
	ludo.Metadata,
	func() gameserver.Game {
	    return ludo.NewGame()
    }
)
```

- The metada has the follwoing structure
```go=
type GameMetadata struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Tagline    string `json:"tagline"`
	ComingSoon bool   `json:"comingSoon"`
	MinPlayers int    `json:"minPlayers"`
	MaxPlayers int    `json:"maxPlayers"`
	Accent     string `json:"accent"`
}
```
it can be declared in your game.go file like this 

```go=
var (
	Metadata gameserver.GameMetadata = gameserver.GameMetadata{
		ID:         "ludo",
		Name:       "Ludo",
		Tagline:    "Classic board game for 2-4 players",
		ComingSoon: false,
		MinPlayers: 2,
		MaxPlayers: 4,
		Accent:     "#FF0000",
	}
)
```

Make sure the ID is the same as the folder name of the game

Then add the game to `games/games_test.go` and teach `internal/gametest/bot.go` how to pick a legal move from its view. That is enough
to have it played to the end with every number of players, with players leaving, with nonsense commands and over real connections.
