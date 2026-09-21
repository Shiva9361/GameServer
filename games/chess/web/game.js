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
        <link rel="stylesheet" href="games/chess/web/styles.css">
            <div class="table">

                <header class="topbar">

                    <div class="topbar__brand">
                        <span class="topbar__dot"></span>
                        Chess
                    </div>

                    <div class="topbar__meta">
                        <span class="topbar__room" id="room-code">Room ${session.roomID || "------"}</span>
                    </div>

                </header>

                <main id="game-root" class="app-shell"></main>

            </div>
        `;

        const gameRoot = root.querySelector("#game-root");

        this.renderer = new Renderer(
            gameRoot,
            command => this.app.send(command),
            {
                localPlayer: session.nickname,
                onLeave: () => this.app.leaveGame(),
            }
        );

        if (this.view) {
            this.renderer.render(this.view);
        }
    }

    destroy() {
        this.renderer?.destroy();
        this.root.innerHTML = "";
    }

    handleMessage(message) {

        // a reconnect after the game ended replays a "game" message, so the result is read from the view
        if (message.type === "game" || message.type === "game-over") {
            this.renderer.render(message.view);
        } else if (message.type === "error") {
            this.renderer.showError(message.view);
        }
    }
}
