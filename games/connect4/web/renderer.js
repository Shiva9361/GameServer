// renderer.js

const ROWS = 6;
const COLS = 7;

// seat 0 plays red, seat 1 plays yellow, matches the piece colours used in ludo
const COLOURS = ["red", "yellow"];

export class Renderer {
    constructor(root, sendCommand, options = {}) {
        this.root = root;
        this.send = sendCommand;

        this.localPlayer = options.localPlayer ?? null;
        this.onLeave = options.onLeave ?? (() => {});

        this.view = null;

        this.errorTimer = null;

        this.createLayout();

        this.cacheElements();

        this.createBoard();
    }

    createLayout() {
        this.root.innerHTML = `
<div class="c4">

    <div class="c4-board-wrap">

        <div class="c4-board">

            <div class="c4-discs"></div>

            <div class="c4-face"></div>

        </div>

        <div class="c4-columns"></div>

    </div>

    <aside class="c4-sidebar">

        <section class="c4-players"></section>

        <section class="c4-controls"></section>

    </aside>

</div>
`;
    }

    cacheElements() {
        this.discsLayer = this.root.querySelector(".c4-discs");

        this.face = this.root.querySelector(".c4-face");

        this.columnsLayer = this.root.querySelector(".c4-columns");

        this.playersPanel = this.root.querySelector(".c4-players");

        this.controls = this.root.querySelector(".c4-controls");
    }

    createBoard() {
        for (let i = 0; i < ROWS * COLS; i++) {
            const hole = document.createElement("div");

            hole.className = "c4-hole";

            this.face.appendChild(hole);
        }

        this.columns = [];

        for (let col = 0; col < COLS; col++) {
            const button = document.createElement("button");

            button.type = "button";

            button.className = "c4-column";

            button.setAttribute("aria-label", `Drop a disc in column ${col + 1}`);

            button.innerHTML = `<span class="c4-ghost"></span>`;

            button.onclick = () => {
                if (!this.view?.legalMoves?.includes(col)) return;

                this.send({
                    type: "drop",

                    payload: {
                        column: col,
                    },
                });
            };

            this.columnsLayer.appendChild(button);

            this.columns.push(button);
        }
    }

    render(view) {
        const previousView = this.view;

        this.view = view;

        clearTimeout(this.errorTimer);

        this.renderPlayers(view);

        this.renderDiscs(view, previousView);

        this.renderColumns(view);

        this.renderControls(view);
    }

    showError(message) {
        const status = this.controls.querySelector(".controls__status");

        if (!status) return;

        status.textContent = message;

        status.classList.add("controls__status--error");

        clearTimeout(this.errorTimer);

        this.errorTimer = setTimeout(() => {
            if (this.view) this.renderControls(this.view);
        }, 2500);
    }

    localSeat(view) {
        const me = view.players.find((p) => this.isLocalPlayer(p));

        return me ? me.seat : 0;
    }

    renderPlayers(view) {
        this.playersPanel.innerHTML = "";

        for (const player of view.players) {
            const colour = COLOURS[player.seat];

            const card = document.createElement("div");

            card.className = `player-card player-card--${colour}`;

            if (player.isCurrent) card.classList.add("player-card--current");

            if (this.isLocalPlayer(player))
                card.classList.add("player-card--you");

            card.innerHTML = `
                <span class="player-card__swatch"></span>
                <span class="player-card__name">${this.escapeHtml(player.nickname || colour)}</span>
                ${
                    this.isLocalPlayer(player)
                        ? `<span class="player-card__you-tag">You</span>`
                        : ``
                }
            `;

            this.playersPanel.appendChild(card);
        }
    }

    renderDiscs(view, previousView) {
        this.discsLayer.innerHTML = "";

        const winning = new Set(
            (view.winningCells ?? []).map(([row, col]) => `${row}:${col}`),
        );

        for (let row = 0; row < ROWS; row++) {
            for (let col = 0; col < COLS; col++) {
                const slot = document.createElement("div");

                slot.className = "c4-slot";

                const seat = view.board[row][col];

                if (seat !== 0) {
                    const disc = document.createElement("div");

                    disc.className = `c4-disc c4-disc--${COLOURS[seat - 1]}`;

                    const isNew =
                        previousView && previousView.board[row][col] === 0;

                    if (isNew) {
                        // fall from above the board, one row further up for every row it has to travel
                        disc.style.setProperty("--fall", row + 1);

                        disc.classList.add("c4-disc--drop");
                    }

                    if (winning.has(`${row}:${col}`))
                        disc.classList.add("c4-disc--win");

                    if (view.lastMove?.row === row && view.lastMove?.col === col)
                        disc.classList.add("c4-disc--last");

                    slot.appendChild(disc);
                }

                this.discsLayer.appendChild(slot);
            }
        }
    }

    renderColumns(view) {
        const colour = COLOURS[this.localSeat(view)];

        for (let col = 0; col < COLS; col++) {
            const button = this.columns[col];

            const legal = !!view.legalMoves?.includes(col);

            button.disabled = !legal;

            button.classList.toggle("c4-column--legal", legal);

            button.firstElementChild.className = `c4-ghost c4-ghost--${colour}`;
        }
    }

    renderControls(view) {
        this.controls.innerHTML = "";

        const status = document.createElement("p");

        status.className = "controls__status";

        status.textContent = this.statusMessage(view);

        this.controls.appendChild(status);

        if (!view.gameOver) return;

        const result = document.createElement("div");

        result.className = "overlay__panel";

        result.innerHTML = `
            <h2 class="overlay__title">${
                view.winner
                    ? `${this.escapeHtml(view.winner)} wins!`
                    : "It's a draw"
            }</h2>
            <button type="button" class="btn btn--primary">Back to hub</button>
        `;

        result.querySelector("button").onclick = () => this.onLeave();

        this.controls.appendChild(result);
    }

    statusMessage(view) {
        if (view.gameOver) {
            if (!view.winner) return "The board is full";

            return view.winner === this.localPlayer
                ? "Four in a row - you win!"
                : "Four in a row";
        }

        const myTurn = view.currentTurn === this.localPlayer;

        if (myTurn) return "Your turn - pick a column";

        return `Waiting for ${view.currentTurn || "opponent"}...`;
    }

    isLocalPlayer(player) {
        if (this.localPlayer === null) return true;

        return player.nickname === this.localPlayer;
    }

    destroy() {
        clearTimeout(this.errorTimer);

        this.root.innerHTML = "";
    }

    escapeHtml(value) {
        const div = document.createElement("div");

        div.textContent = String(value);

        return div.innerHTML;
    }
}
