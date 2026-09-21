// app.js

import { HubView } from "./hub.js";
import { LobbyView } from "./lobby.js";

const SESSION_KEY = "session";

class App {
    constructor(root, API) {
        this.root = root;
        this.api = API;

        this.current = null;

        this.socket = null;
        this.games = [];

        this.session = null;
        this.messageQueue = Promise.resolve();
    }

    async start() {
        this.games = await this.api.listGames();

        this.session = this.loadSession();

        if (this.session) {
            if (!this.session.started) {
                this.showLobby(this.games.find((g) => g.id === this.session.gameID));
            } else {
                await this.showGame({ id: this.session.gameID }, null);
            }

            this.connect(this.session.roomID, this.session.playerID);
        } else {
            this.showHub();
        }
    }

    show(view) {
        this.current?.destroy?.();

        this.current = view;

        view.mount(this.root);
    }

    showHub() {
        this.show(new HubView(this, this.games));
    }

    showLobby(game) {
        this.show(new LobbyView(game, this));
    }

    async showGame(game, view) {
        const module = await import(`./games/${game.id}/web/game.js`);

        this.show(new module.GameView(this, view));
    }

    async connect(roomID, playerID) {
        if (this.socket) this.socket.close();
        try {
            this.socket = await this.api.connect(roomID, playerID, (msg) =>
                this.messageQueue.then(() => this.handle(msg)).catch((err) => {
                    console.error("Error handling message:", err);
                })
            );
        } catch (err) {
            this.clearSession();
            this.showHub();
        }
    }

    async handle(view) {
        switch (view.type) {
            case "lobby":
                this.current.render(view);
                break;

            case "start":
                if (!this.session) return;
                this.session.started = true;
                this.saveSession(this.session);
                await this.showGame(this.current.game, view.view);
                break;
            case "game":
            case "game-over":
            case "error":
                this.current.handleMessage(view);
                break;
        }
    }

    send(message) {
        this.socket.send(JSON.stringify(message));
    }

    loadSession() {
        try {
            return JSON.parse(sessionStorage.getItem(SESSION_KEY));
        } catch {
            return null;
        }
    }

    saveSession(session) {
        this.session = session;
        sessionStorage.setItem(SESSION_KEY, JSON.stringify(session));
    }

    clearSession() {
        this.session = null;
        sessionStorage.removeItem(SESSION_KEY);
    }

    async createRoom(gameID, nickname) {
        const { roomID: RoomID, playerID: PlayerID } =
            await this.api.createRoom(gameID, nickname);

        this.saveSession({
            gameID,
            roomID: RoomID,
            playerID: PlayerID,
            nickname,
            started: false,
        });

        await this.connect(RoomID, PlayerID, nickname);
    }

    async joinRoom(gameID, roomID, nickname) {
        const { playerID: PlayerID } = await this.api.joinRoom(
            roomID,
            nickname,
            gameID,
        );

        this.saveSession({
            gameID,
            roomID: roomID,
            playerID: PlayerID,
            nickname,
            started: false,
        });

        await this.connect(roomID, PlayerID, nickname);
    }

    leaveGame() {
        this.socket?.close();
        this.socket = null;
        this.clearSession();
        this.showHub();
    }

    destroy() {
        this.current?.destroy?.();
        this.current = null;
        this.socket?.close();
        this.socket = null;
    }
}

export { App };
