# Endpoints available from backend

Although there are endpoints available for room creating / joining and creating a webworker, the architecture design is such that
the games don't need to know anything about how to route information, the games are provided required data through 
session storage and can communicate with the backend through the abstracted socket that is provided.

# Socket Messages

## Lobby state 
### Games do not need to worry about this
- An implicit assumption is that the nicknames are distinct, not really validating it for now, might in the future.

```json=
{
    type : "lobby",
    players : [
        nickname: "the nickname",
        ready: "boolean saying whether a player is ready or not" 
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

A player that reconnects after the game ended is sent a normal `game` message, so the client side of a game should not depend on the
message type: put `gameOver` and `winner` (the nickname, empty for a draw) in the view and draw the result from those.
`GameView.handleMessage` receives both `game` and `game-over`.

## Rejected commands

When `Handle` returns an error the text of the error is sent to the player that sent the command, nobody else hears about it and the
game is not changed.

```json=
{
    type: "error"
    view: "not your turn"
}
```

`GameView.handleMessage` receives this too, games can show it or ignore it.

## Creating and joining rooms

- `POST /api/rooms?nickname=` with the body `{"game": "the id of the game"}` creates a room for that game, the id has to be registered
- `POST /api/rooms/{room}?nickname=&game=` joins a room. When `game` is sent and the room is playing something else the answer is a 409

## The client side of a game

A game is a module at `games/<id>/web/game.js` that exports a `GameView` class, see the ludo, connect4, uno and chess folders.

- `constructor(app, view)`, `view` is the first view or `null` after a page refresh, the server sends the current one right after connecting
- `mount(root)` and `destroy()`
- `handleMessage(message)` gets the `game`, `game-over` and `error` messages
- `app.send(command)` sends a command, `app.loadSession()` has the nickname and room, `app.leaveGame()` goes back to the hub when a game is over

# Registering a Game to the Server

- Add the game files in the games folder, as a sibling directory of the ludo example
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


