import {Renderer} from "./renderer.js";

export class GameView {

    constructor(app,view) {
        this.app = app;
        this.root = null;
        this.renderer = null;
        this.view = view;
    }

    mount(root) {

        this.root = root;

        var session = this.app.loadSession();

        root.innerHTML = `
        <link rel="stylesheet" href="games/ludo/web/styles.css">
            <div class="table">

                <header class="topbar">

                    <div class="topbar__brand">
                        <span class="topbar__dot"></span>
                        Ludo
                    </div>

                    <div class="topbar__meta">
                        <span class="topbar__room" id="room-code">Room ${session.roomID || "------"}</span>
                    </div>

                </header>

                <main id="game-root" class="app-shell"></main>

            </div>
        `;

        const gameRoot = root.querySelector("#game-root");

        if (!session.numPlayers && this.view?.players?.length) { // initial view will give us the players which we can use on reconnect 
            session.numPlayers = this.view.players.length;
        }

        this.app.saveSession(session);

        this.renderer = new Renderer(
            gameRoot,
            command => this.app.send(command),
            {
                localPlayer: session.nickname,
                numPlayers: session.numPlayers,
            }
        );
        window.renderer = this.renderer;

        if (this.view) {
            this.renderer.render(this.view);
        }
    }

    destroy() {
        this.root.innerHTML = "";
        window.renderer = null; 
    }

    handleMessage(message) {

        if (message.type === "game" || message.type === "game-over") {
            this.renderer.render(message.view);
        }
    }
}

window.renderer = null;
