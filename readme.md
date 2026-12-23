# Playloop

Playloop is a stateless, lightweight game server made for my personal use, for deploying in my low power homelab. 
The following are some design decisions I took to keep it minimal

- No storing player info after a game is over
- Nickname based player entry 
- Web files served as an embed in go instead of a seperate client server

Due to my specific requirements of wanting a staic binary, adding games to the server requires slightly modifying the main file to 
register the game. I would have like to make it yaml based, but dynamically loading stuff will take away all the security provided by
the compiler so it is what it is.

The API for developing and adding a new game can be found in the architecture.md file

## Games

Ludo, UNO, Chess, Snakes & Ladders, Battleship, Connect 4, Checkers, Reversi and Dots & Boxes.

## Running it

```
go run .                                  # http://localhost:8080, SERVER_PORT changes the port
docker build -t playloop .
docker run -d --restart unless-stopped -p 8080:8080 playloop
```

`GET /healthz` answers `ok`, the image uses it as its health check. Behind a reverse proxy `/ws` needs websocket upgrades.
Rooms only live in memory, so a restart ends the games that are running.

## Testing it

```
make test     # rules of every game, the rooms and the client helpers
make race     # the same three times with the race detector
make soak     # many rooms at once with players that drop out
make fuzz     # hostile commands
make e2e      # plays every game in a real browser, needs node and playwright
```
