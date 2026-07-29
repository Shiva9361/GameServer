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
    }

    async start() {

        this.games = await this.api.listGames();

        this.session = this.loadSession();
        
        if (this.session) {
            await this.showGame({id: this.session.gameID}, null);
            this.connect(this.session.roomID, this.session.playerID)
        }
        else {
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

    connect(roomID, playerID) {
        if (this.socket) this.socket.close();

        this.socket = this.api.connect(roomID, playerID, (msg) =>
            this.handle(msg),
        );
        if (!this.socket) {
            // The room is no longer valid so clear stuff
            this.clearSession();
            this.showHub(); 
        }
    }

    handle(view) {
        switch (view.type) {
            case "lobby":
                this.current.render(view);
                break;

            case "start":
                this.showGame(this.current.game, view.view);
                break;
            case "game":
                this.current.handleMessage(view);
                break;
        }
    }

    send(message) {
        console.log("Sending message:", message);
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
        sessionStorage.setItem(SESSION_KEY, JSON.stringify(session));
    }

    clearSession() {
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
        });

        this.connect(RoomID, PlayerID, nickname);
    }

    async joinRoom(gameID, roomID, nickname) {
        const { playerID: PlayerID } = await this.api.joinRoom(roomID, nickname);

        this.saveSession({
            gameID,
            roomID: roomID,
            playerID: PlayerID,
            nickname,
        });

        this.connect(roomID, PlayerID, nickname);
    }

    destroy() {
        this.current?.destroy?.();
        this.current = null;

        if (this.socket) {
            this.socket.close();
            this.socket = null;
        }
    }
}

export { App };
