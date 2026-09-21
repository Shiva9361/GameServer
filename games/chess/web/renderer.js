// renderer.js

const FILES = "abcdefgh";

const REASONS = {
    checkmate: "Checkmate",
    stalemate: "Stalemate",
    resignation: "Resignation",
    agreement: "Draw by agreement",
    "fifty-move": "Fifty-move rule",
    repetition: "Threefold repetition",
    insufficient: "Insufficient material",
};

// letter sent to the server, name shown in the picker
const PROMOTIONS = [
    ["q", "Queen"],
    ["r", "Rook"],
    ["b", "Bishop"],
    ["n", "Knight"],
];

// most valuable first, for the captured pieces
const CAPTURE_ORDER = "QRBNP";

const ASSETS = "games/chess/web/assets";

export class Renderer {
    constructor(root, sendCommand, options = {}) {
        this.root = root;
        this.send = sendCommand;

        this.localPlayer = options.localPlayer ?? null;
        this.onLeave = options.onLeave ?? (() => {});

        this.view = null;

        this.flipped = null;

        // square of the piece the player picked up
        this.selected = null;

        // from and to of a pawn move that waits for the piece to promote to
        this.pendingPromotion = null;

        this.confirmingResign = false;

        this.movesByFrom = new Map();

        this.timers = [];

        this.createLayout();

        this.cacheElements();
    }

    createLayout() {
        this.root.innerHTML = `
<div class="chess">

    <div class="chess-board-wrap">

        <div class="chess-board"></div>

        <div class="chess-promotion"></div>

    </div>

    <aside class="chess-sidebar">

        <section class="chess-players"></section>

        <section class="chess-history">

            <ol class="chess-moves"></ol>

        </section>

        <section class="chess-controls"></section>

    </aside>

</div>
`;
    }

    cacheElements() {
        this.board = this.root.querySelector(".chess-board");

        this.promotion = this.root.querySelector(".chess-promotion");

        this.playersPanel = this.root.querySelector(".chess-players");

        this.moveList = this.root.querySelector(".chess-moves");

        this.controls = this.root.querySelector(".chess-controls");
    }

    // squares are laid out in the order they appear on screen, black sees the board from the other side
    buildBoard(flipped) {
        this.board.innerHTML = "";

        this.squares = {};

        for (let row = 0; row < 8; row++) {
            for (let col = 0; col < 8; col++) {
                const r = flipped ? 7 - row : row;
                const c = flipped ? 7 - col : col;

                const name = `${FILES[c]}${8 - r}`;

                const square = document.createElement("button");

                square.type = "button";

                square.className = `chess-square chess-square--${(c + r) % 2 === 1 ? "dark" : "light"}`;

                square.dataset.square = name;

                square.dataset.row = r;

                square.dataset.col = c;

                square.setAttribute("aria-label", name);

                if (col === 0)
                    square.insertAdjacentHTML(
                        "beforeend",
                        `<span class="chess-coord chess-coord--rank">${8 - r}</span>`,
                    );

                if (row === 7)
                    square.insertAdjacentHTML(
                        "beforeend",
                        `<span class="chess-coord chess-coord--file">${FILES[c]}</span>`,
                    );

                square.onclick = () => this.onSquareClick(name);

                this.board.appendChild(square);

                this.squares[name] = square;
            }
        }
    }

    render(view) {
        const previousView = this.view;

        this.view = view;

        const flipped = view.myColor === "black";

        if (this.flipped !== flipped) {
            this.flipped = flipped;

            this.buildBoard(flipped);
        }

        this.selected = null;

        this.pendingPromotion = null;

        this.confirmingResign = false;

        this.clearTimers();

        this.movesByFrom = new Map();

        for (const move of view.legalMoves ?? []) {
            if (!this.movesByFrom.has(move.from))
                this.movesByFrom.set(move.from, []);

            this.movesByFrom.get(move.from).push(move);
        }

        this.paintBoard();

        this.renderPromotion();

        this.renderPlayers(view);

        this.renderMoves(view);

        this.renderControls(view);

        if (previousView && this.moveChanged(previousView, view))
            this.animateMove(view.lastMove);
    }

    moveChanged(previousView, view) {
        return (
            !!view.lastMove &&
            (previousView.moves?.length ?? 0) !== (view.moves?.length ?? 0)
        );
    }

    // draws the pieces and every highlight, called again whenever the selection changes
    paintBoard() {
        const view = this.view;

        const targets = new Map();

        for (const move of this.movesByFrom.get(this.selected) ?? [])
            targets.set(move.to, move);

        for (const [name, square] of Object.entries(this.squares)) {
            const piece = view.board[square.dataset.row][square.dataset.col];

            square.querySelector(".chess-piece")?.remove();

            if (piece) {
                const img = document.createElement("img");

                img.className = "chess-piece";

                img.src = `${ASSETS}/piece-${piece}.svg`;

                img.alt = piece;

                img.draggable = false;

                square.appendChild(img);
            }

            square.classList.toggle(
                "chess-square--last",
                view.lastMove?.from === name || view.lastMove?.to === name,
            );

            square.classList.toggle("chess-square--check", view.checkSquare === name);

            square.classList.toggle("chess-square--selected", this.selected === name);

            square.classList.toggle("chess-square--movable", this.movesByFrom.has(name));

            const target = targets.get(name);

            square.classList.toggle("chess-square--target", !!target);

            // moving a pawn diagonally to an empty square is en passant, which also takes something
            square.classList.toggle(
                "chess-square--capture",
                !!target &&
                    (piece !== "" ||
                        (view.board[this.rowOf(this.selected)][this.colOf(this.selected)][1] === "P" &&
                            this.selected[0] !== name[0])),
            );
        }
    }

    rowOf(name) {
        return this.squares[name].dataset.row;
    }

    colOf(name) {
        return this.squares[name].dataset.col;
    }

    onSquareClick(name) {
        const view = this.view;

        if (!view || view.gameOver || this.pendingPromotion) return;

        if (this.selected) {
            const options = (this.movesByFrom.get(this.selected) ?? []).filter(
                (move) => move.to === name,
            );

            if (options.length) {
                this.playMove(options);

                return;
            }
        }

        this.selected =
            this.movesByFrom.has(name) && name !== this.selected ? name : null;

        this.paintBoard();
    }

    playMove(options) {
        const { from, to } = options[0];

        // the server sends one move for every piece a pawn can become
        if (options[0].promotion) {
            this.pendingPromotion = { from, to };

            this.renderPromotion();

            return;
        }

        this.selected = null;

        this.paintBoard();

        this.send({ type: "move", payload: { from, to } });
    }

    renderPromotion() {
        this.promotion.innerHTML = "";

        this.promotion.classList.toggle("chess-promotion--visible", !!this.pendingPromotion);

        if (!this.pendingPromotion) return;

        const colour = this.view.myColor === "black" ? "b" : "w";

        this.promotion.innerHTML = `
            <div class="overlay__panel">
                <h2 class="overlay__title">Promote to</h2>
                <div class="chess-promotion__choices">
                    ${PROMOTIONS.map(
                        ([letter, name]) => `
                        <button type="button" class="chess-promotion__choice" data-piece="${letter}" aria-label="${name}">
                            <img src="${ASSETS}/piece-${colour}${letter.toUpperCase()}.svg" alt="${name}" draggable="false">
                        </button>`,
                    ).join("")}
                </div>
                <button type="button" class="btn btn--pass" id="chess-cancel">Cancel</button>
            </div>
        `;

        for (const choice of this.promotion.querySelectorAll(".chess-promotion__choice")) {
            choice.onclick = () => {
                const { from, to } = this.pendingPromotion;

                this.pendingPromotion = null;

                this.selected = null;

                this.renderPromotion();

                this.paintBoard();

                this.send({
                    type: "move",

                    payload: { from, to, promotion: choice.dataset.piece },
                });
            };
        }

        this.promotion.querySelector("#chess-cancel").onclick = () => {
            this.pendingPromotion = null;

            this.renderPromotion();
        };
    }

    // slides the piece that just moved from where it was, castling and captures only animate the mover
    animateMove(lastMove) {
        const from = this.squares[lastMove.from];

        const piece = this.squares[lastMove.to]?.querySelector(".chess-piece");

        if (!from || !piece) return;

        const a = from.getBoundingClientRect();

        const b = this.squares[lastMove.to].getBoundingClientRect();

        piece.style.transition = "none";

        piece.style.transform = `translate(${a.left - b.left}px, ${a.top - b.top}px)`;

        piece.getBoundingClientRect();

        piece.style.transition = "transform 0.18s ease-out";

        piece.style.transform = "";
    }

    renderPlayers(view) {
        this.playersPanel.innerHTML = "";

        // the opponent is on top like on the board, the local player at the bottom
        const players = [...view.players].sort(
            (a, b) => Number(this.isLocalPlayer(a)) - Number(this.isLocalPlayer(b)),
        );

        for (const player of players) {
            const card = document.createElement("div");

            card.className = `player-card player-card--${player.color}`;

            if (player.isCurrent) card.classList.add("player-card--current");

            if (this.isLocalPlayer(player))
                card.classList.add("player-card--you");

            const captured = [...(player.captured ?? [])]
                .sort(
                    (a, b) =>
                        CAPTURE_ORDER.indexOf(a[1]) - CAPTURE_ORDER.indexOf(b[1]),
                )
                .map(
                    (piece) =>
                        `<img class="chess-captured__piece" src="${ASSETS}/piece-${piece}.svg" alt="${piece}" draggable="false">`,
                )
                .join("");

            card.innerHTML = `
                <span class="player-card__swatch"></span>
                <span class="player-card__name">${this.escapeHtml(player.nickname)}</span>
                ${
                    this.isLocalPlayer(player)
                        ? `<span class="player-card__you-tag">You</span>`
                        : ``
                }
                <span class="chess-captured" title="Pieces taken">${captured}</span>
            `;

            this.playersPanel.appendChild(card);
        }
    }

    renderMoves(view) {
        this.moveList.innerHTML = "";

        const moves = view.moves ?? [];

        if (!moves.length) {
            this.moveList.innerHTML = `<li class="chess-moves__empty">No moves yet</li>`;

            return;
        }

        for (let i = 0; i < moves.length; i += 2) {
            const row = document.createElement("li");

            row.className = "chess-moves__row";

            const cell = (index) =>
                `<span class="chess-moves__move${index === moves.length - 1 ? " chess-moves__move--last" : ""}">${
                    moves[index] !== undefined ? this.escapeHtml(moves[index]) : ""
                }</span>`;

            row.innerHTML = `
                <span class="chess-moves__no">${i / 2 + 1}.</span>
                ${cell(i)}
                ${cell(i + 1)}
            `;

            this.moveList.appendChild(row);
        }

        this.moveList.scrollTop = this.moveList.scrollHeight;
    }

    renderControls(view) {
        this.controls.innerHTML = "";

        const status = document.createElement("p");

        status.className = "controls__status";

        status.textContent = this.statusMessage(view);

        this.controls.appendChild(status);

        if (view.gameOver) {
            const result = document.createElement("div");

            result.className = "overlay__panel";

            result.innerHTML = `
                <h2 class="overlay__title">${this.escapeHtml(this.resultTitle(view))}</h2>
                <p class="overlay__reason">${this.escapeHtml(REASONS[view.reason] ?? "")}</p>
                <button type="button" class="btn btn--primary">Back to hub</button>
            `;

            result.querySelector("button").onclick = () => this.onLeave();

            this.controls.appendChild(result);

            return;
        }

        if (!view.myColor) return;

        const opponentOffered =
            !!view.drawOfferedBy && view.drawOfferedBy !== this.localPlayer;

        const iOffered = !!view.drawOfferedBy && !opponentOffered;

        if (opponentOffered) {
            const offer = document.createElement("div");

            offer.className = "chess-offer";

            offer.innerHTML = `
                <p class="chess-offer__text">${this.escapeHtml(view.drawOfferedBy)} offers a draw</p>
                <div class="chess-offer__buttons">
                    <button type="button" class="btn btn--primary" id="chess-accept">Accept</button>
                    <button type="button" class="btn btn--pass" id="chess-decline">Decline</button>
                </div>
            `;

            offer.querySelector("#chess-accept").onclick = () =>
                this.send({ type: "acceptDraw" });

            offer.querySelector("#chess-decline").onclick = () =>
                this.send({ type: "declineDraw" });

            this.controls.appendChild(offer);
        } else {
            const drawButton = document.createElement("button");

            drawButton.type = "button";

            drawButton.className = "btn btn--pass";

            drawButton.textContent = iOffered ? "Draw offered" : "Offer a draw";

            drawButton.disabled = iOffered;

            drawButton.onclick = () => this.send({ type: "offerDraw" });

            this.controls.appendChild(drawButton);
        }

        // resigning takes two clicks so that it cannot happen by accident
        const resignButton = document.createElement("button");

        resignButton.type = "button";

        resignButton.className = `btn btn--danger${this.confirmingResign ? " btn--danger-armed" : ""}`;

        resignButton.textContent = this.confirmingResign ? "Really resign?" : "Resign";

        resignButton.onclick = () => {
            if (!this.confirmingResign) {
                this.confirmingResign = true;

                this.renderControls(view);

                this.timers.push(
                    setTimeout(() => {
                        this.confirmingResign = false;

                        if (this.view === view) this.renderControls(view);
                    }, 3000),
                );

                return;
            }

            this.send({ type: "resign" });
        };

        this.controls.appendChild(resignButton);
    }

    showError(message) {
        const status = this.controls.querySelector(".controls__status");

        if (!status) return;

        status.textContent = message;

        status.classList.add("controls__status--error");

        this.timers.push(
            setTimeout(() => {
                status.textContent = this.statusMessage(this.view);

                status.classList.remove("controls__status--error");
            }, 2500),
        );
    }

    statusMessage(view) {
        if (view.gameOver) {
            if (!view.winner) return "The game is drawn";

            return view.winner === this.localPlayer
                ? "You won the game"
                : `${view.winner} won the game`;
        }

        if (view.currentTurn !== this.localPlayer)
            return `Waiting for ${view.currentTurn || "opponent"}...`;

        return view.inCheck ? "Check! Your move" : "Your move";
    }

    resultTitle(view) {
        if (!view.winner) return "Draw";

        return view.winner === this.localPlayer
            ? "You win!"
            : `${view.winner} wins!`;
    }

    isLocalPlayer(player) {
        if (this.localPlayer === null) return true;

        return player.nickname === this.localPlayer;
    }

    clearTimers() {
        for (const timer of this.timers) clearTimeout(timer);

        this.timers = [];
    }

    destroy() {
        this.clearTimers();

        this.root.innerHTML = "";
    }

    escapeHtml(value) {
        const div = document.createElement("div");

        div.textContent = String(value);

        return div.innerHTML;
    }
}
