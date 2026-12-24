// app.js

import { CLOSE } from "./api.js";
import { h, sentence } from "./dom.js";
import { HubView } from "./hub.js";
import { LobbyView } from "./lobby.js";
import { linkedRoom } from "./share.js";

const SESSION_KEY = "session";

const RETRY_MS = [300, 1000, 2000, 4000, 5000];

class App {
    constructor(root, API) {
        this.root = root;
        this.api = API;

        this.current = null;

        this.socket = null;
        this.games = [];

        this.session = null;

        // messages wait here for each other, loading a game takes a moment and what comes after it must not overtake it
        this.queue = Promise.resolve();

        this.presence = null;

        this.attempts = 0;
        this.retryTimer = null;

        // the room of a shared link, it leaves the address so that a refresh does not ask again
        this.invite = linkedRoom();

        if (location.search) history.replaceState(history.state, "", location.pathname);

        this.banner = document.getElementById("banner");
        this.toast = document.getElementById("toast");

        window.addEventListener("popstate", () => this.back());

        window.addEventListener("online", () => {
            if (this.retryTimer) this.connect();
        });
    }

    async start() {
        try {
            this.games = await this.api.listGames();
        } catch (err) {
            this.showBanner(err.message, "Try again", () => {
                this.hideBanner();

                this.start();
            });

            return;
        }

        this.session = this.loadSession();

        if (this.session && this.games.some((game) => game.id === this.session.gameID)) {
            // a seat that is already taken comes first, the invitation is shown after leaving it
            if (this.invite === this.session.roomID) this.invite = null;

            // the first message says whether this is a lobby or a running game
            this.connect();
        } else {
            this.clearSession();

            this.showHub();
        }
    }

    show(view) {
        this.current?.destroy?.();

        this.current = view;

        view.mount(this.root);

        window.scrollTo(0, 0);
    }

    // everything but the list of games has one step in the history, so that the back button of a phone goes to the list
    step() {
        if (!history.state?.inside) history.pushState({ inside: true }, "");
    }

    back() {
        if (this.goingBack || history.state?.inside || this.current instanceof HubView) {
            this.goingBack = false;

            return;
        }

        if (!this.session) {
            this.showHub();

            return;
        }

        this.step();

        this.current?.back?.();
    }

    showHub() {
        if (this.invite) {
            this.showJoin(this.invite);

            this.invite = null;

            return;
        }

        document.title = "Playloop";

        if (history.state?.inside) {
            this.goingBack = true;

            history.back();
        }

        this.show(new HubView(this, this.games));
    }

    showLobby(game) {
        document.title = `${game.name} - Playloop`;

        this.step();

        this.show(new LobbyView(game, this));
    }

    // joining without knowing the game, the server says which one it is
    showJoin(code) {
        document.title = "Join a room - Playloop";

        this.step();

        this.show(new LobbyView(null, this, code));
    }

    async showGame(view) {
        const session = this.session;

        const game = this.game();

        const base = `./games/${game.id}/web`;

        let module;

        try {
            [module] = await Promise.all([import(`${base}/game.js`), this.loadStyles(`${base}/styles.css`)]);
        } catch (err) {
            // the seat is kept, a reload goes straight back to the game
            document.getElementById("load-error").hidden = false;

            throw err;
        }

        if (this.session !== session) return; // left while it was loading

        this.step();

        this.show(new module.GameView(this, game));

        this.current.handleMessage({ type: "game", view });

        if (this.presence) this.current.handlePresence(this.presence);
    }

    // waits for the stylesheet, some games measure themselves when they are drawn. Styles stay loaded, they are scoped by class
    loadStyles(href) {
        if (document.querySelector(`link[href="${href}"]`)) return Promise.resolve();

        return new Promise((resolve) => {
            document.head.append(h("link", { rel: "stylesheet", href, onload: resolve, onerror: resolve }));
        });
    }

    game() {
        return this.games.find((game) => game.id === this.session?.gameID);
    }

    connect() {
        clearTimeout(this.retryTimer);

        this.retryTimer = null;

        this.disconnect();

        const session = this.session;

        const { roomID, playerID } = session;

        // only the newest socket counts, an old one can still deliver a message or its close
        const mine = (handler) => (value) => {
            if (this.socket === socket) handler(value);
        };

        const socket = this.api.connect(roomID, playerID, {
            onOpen: () => {},
            onMessage: mine((message) => {
                this.attempts = 0;

                this.hideBanner();

                this.queue = this.queue
                    .then(() => this.session === session && this.handle(message))
                    .catch((err) => console.error("Error handling message:", err));
            }),
            onClose: mine((code) => {
                this.socket = null;

                // whatever was sent before the close is shown first
                this.queue = this.queue.then(() => this.closed(code));
            }),
        });

        this.socket = socket;
    }

    disconnect() {
        const socket = this.socket;

        this.socket = null;

        socket?.close();
    }

    closed(code) {
        if (!this.session || this.socket) return;

        if (code === CLOSE.REPLACED) {
            this.showBanner("This game is open in another tab", "Play here", () => this.connect());

            return;
        }

        if (code === CLOSE.ROOM_GONE || code === CLOSE.NO_ROOM) {
            this.clearSession();

            // the result stays on the screen until the player has seen enough
            if (this.current?.isOver?.()) return;

            this.showHub();

            this.showToast("That room is closed");

            return;
        }

        const wait = RETRY_MS[Math.min(this.attempts, RETRY_MS.length - 1)];

        this.attempts++;

        if (this.attempts > 1 || !this.current) this.showBanner("Connection lost, reconnecting");

        this.retryTimer = setTimeout(() => this.connect(), wait);
    }

    async handle(message) {
        if (!this.session) return;

        switch (message.type) {
            case "lobby":
                if (!(this.current instanceof LobbyView) || this.current.game !== this.game()) this.showLobby(this.game());

                this.current.render(message);
                break;

            case "start":
            case "game":
            case "game-over":
                if (this.current?.isGame) this.current.handleMessage(message);
                else await this.showGame(message.view);
                break;

            case "presence":
                this.presence = message;

                this.current?.handlePresence?.(message);
                break;

            case "error":
                this.showToast(sentence(message.view));

                this.current?.handleError?.(message.view);
                break;
        }
    }

    // false when there is no connection, a move is never kept for later because the game may have moved on
    send(message) {
        if (this.socket?.readyState !== WebSocket.OPEN) {
            this.showToast("Not connected, try again in a moment");

            return false;
        }

        this.socket.send(JSON.stringify(message));

        return true;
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
        clearTimeout(this.retryTimer);
        this.retryTimer = null;
        this.attempts = 0;
        this.presence = null;
        this.session = null;
        sessionStorage.removeItem(SESSION_KEY);
    }

    async createRoom(gameID, nickname) {
        this.enter(await this.api.createRoom(gameID, nickname));
    }

    async joinRoom(gameID, roomID, nickname) {
        this.enter(await this.api.joinRoom(roomID, nickname, gameID));
    }

    // the server cleans up the nickname and the room code, so use what it answers
    enter({ game, roomID, playerID, nickname }) {
        this.clearSession();

        this.saveSession({ gameID: game, roomID, playerID, nickname });

        this.connect();
    }

    // leaves for good, in a running game that gives it up
    leave() {
        if (this.socket?.readyState === WebSocket.OPEN) this.socket.send(JSON.stringify({ type: "leave" }));

        this.clearSession();

        this.disconnect();

        this.hideBanner();

        this.showHub();
    }

    showBanner(text, label, action) {
        this.banner.replaceChildren(
            h("span", {}, text),
            ...(label ? [h("button", { class: "btn btn--small", onclick: action }, label)] : []),
        );

        this.banner.hidden = false;
    }

    hideBanner() {
        this.banner.hidden = true;
    }

    showToast(text) {
        this.toast.textContent = text;

        this.toast.classList.add("toast--visible");

        clearTimeout(this.toastTimer);

        this.toastTimer = setTimeout(() => this.toast.classList.remove("toast--visible"), 3000);
    }
}

export { App };
