// renderer.js

const COLOURS = ["red", "green", "yellow", "blue"];

import {
    cellSize,
    origin,
    cellCenter,
    cellRect,
    rotate,
    rotateList,
    trackPosition,
    boardPosition,
    homePosition,
    goalPosition,
    piecePosition,
} from "./geometry.js";

export class Renderer {
    constructor(root, sendCommand, options = {}) {
        this.root = root;
        this.send = sendCommand;

        this.localPlayer = options.localPlayer ?? null;

        this.view = null;

        this.createLayout();

        this.cacheElements();

        this.createPiecePool(options.numPlayers ?? 4);

        this.installResizeHandler();
    }

    createLayout() {
        this.root.innerHTML = `
<div class="ludo">

    <div id="board-container">

        <img
            id="board"
            src="games/ludo/web/assets/board.svg"
            draggable="false"
            alt="Ludo board">

        <div id="pieces"></div>

        <div id="overlay"></div>

    </div>

    <aside id="sidebar">

        <section id="players"></section>

        <section id="dice"></section>

        <section id="controls"></section>

    </aside>

</div>
`;
    }

    cacheElements() {
        this.boardContainer = this.root.querySelector("#board-container");

        this.board = this.root.querySelector("#board");

        this.piecesLayer = this.root.querySelector("#pieces");

        this.overlay = this.root.querySelector("#overlay");

        this.playersPanel = this.root.querySelector("#players");

        this.dicePanel = this.root.querySelector("#dice");

        this.controls = this.root.querySelector("#controls");
    }

    createPiecePool(numPlayers) {
        this.pieces = {};

        for (let playerIndex = 0; playerIndex < numPlayers; playerIndex++) {
            const colour = COLOURS[playerIndex];
            this.pieces[colour] = [];

            for (let i = 0; i < 4; i++) {
                const img = document.createElement("img");

                img.className = "piece";

                img.draggable = false;

                img.dataset.colour = colour;

                img.dataset.index = i;

                img.src = `games/ludo/web/assets/piece-${colour}.svg`;

                img.alt = `${colour} piece ${i + 1}`;

                this.piecesLayer.appendChild(img);

                this.pieces[colour].push(img);
            }
        }
    }

    installResizeHandler() {
        const resize = () => {
            if (!this.view) return;

            this.renderPieces(this.view, null);
        };

        window.addEventListener("resize", resize);

        if ("ResizeObserver" in window) {
            new ResizeObserver(resize).observe(this.boardContainer);
        }
    }

    render(view) {
        const previousView = this.view;

        this.view = view;

        this.renderPlayers(view);

        this.renderDice(view);

        this.renderControls(view);

        this.renderPieces(view, previousView);

        this.renderOverlay(view);
    }

    destroy() {
        this.root.innerHTML = "";
    }

    renderPlayers(view) {
        this.playersPanel.innerHTML = "";

        for (
            let playerIndex = 0;
            playerIndex < view.players.length;
            playerIndex++
        ) {
            const player = view.players[playerIndex];

            const colour = COLOURS[playerIndex];

            const counts = this.countPieceStates(player.pieces);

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
                <div class="player-card__stats">
                    <span class="player-card__stat" title="At home">${counts.home}</span>
                    <span class="player-card__stat" title="On the board">${counts.board}</span>
                    <span class="player-card__stat" title="Finished">${counts.finished}</span>
                </div>
            `;

            this.playersPanel.appendChild(card);
        }
    }

    countPieceStates(pieces) {
        const counts = { home: 0, board: 0, finished: 0 };

        for (const piece of pieces) {
            if (piece.state === 0) counts.home++;
            else if (piece.state === 1) counts.board++;
            else if (piece.state === 2) counts.finished++;
        }

        return counts;
    }

    renderDice(view) {
        const value = view.dice ?? null;

        const isRolling = view.turnState === 0;

        const face = value ? value : "blank";

        this.dicePanel.innerHTML = `
            <div class="dice-tray">
                <img
                    class="dice-face${isRolling ? " dice-face--rolling" : ""}"
                    src="games/ludo/web/assets/dice-${face}.svg"
                    alt="${value ? `Dice showing ${value}` : "Dice, not rolled yet"}"
                    draggable="false">
            </div>
        `;
    }

    renderControls(view) {
        this.controls.innerHTML = "";

        const currentPlayer = view.currentTurn;

        const myTurn =
            currentPlayer !== null && currentPlayer == this.localPlayer;

        const status = document.createElement("p");

        status.className = "controls__status";

        status.textContent = this.statusMessage(view, currentPlayer, myTurn);

        this.controls.appendChild(status);

        if (myTurn && view.turnState === 0) {
            const rollButton = document.createElement("button");

            rollButton.type = "button";

            rollButton.className = "btn btn--roll";

            rollButton.textContent = "Roll dice";

            rollButton.onclick = () => {
                this.send({ type: "roll" });
            };

            this.controls.appendChild(rollButton);
        }

        const noLegalMoves =
            view.turnState === 1 &&
            (!view.legalMoves || view.legalMoves.length === 0);

        if (myTurn && noLegalMoves) {
            const passButton = document.createElement("button");

            passButton.type = "button";

            passButton.className = "btn btn--pass";

            passButton.textContent = "No moves - pass";

            passButton.onclick = () => {
                this.send({ type: "pass" });
            };

            this.controls.appendChild(passButton);
        }
    }

    statusMessage(view, currentPlayer, myTurn) {
        if (view.winner) return `${view.winner} wins the game!`;

        if (!currentPlayer) return "Waiting for players...";

        if (myTurn && view.turnState === 0)
            // state is defined in the go implementation
            return "Your turn - roll the dice";

        if (myTurn && view.turnState === 1) return "Choose a piece to move";

        if (myTurn) return "Your turn";

        return `Waiting for ${currentPlayer.nickname || "opponent"}...`;
    }

    renderOverlay(view) {
        if (!view.winner) {
            this.overlay.classList.remove("overlay--visible");

            this.overlay.innerHTML = "";

            return;
        }

        this.overlay.classList.add("overlay--visible");

        this.overlay.innerHTML = `
            <div class="overlay__panel">
                <h2 class="overlay__title">${this.escapeHtml(view.winner)} wins!</h2>
                <button type="button" class="btn btn--roll" id="overlay-play-again">Play again</button>
            </div>
        `;

        const playAgain = this.overlay.querySelector("#overlay-play-again");

        playAgain.onclick = () => {
            // maybe if i feel like it ill add in backend 

            this.send({ type: "restart" });
        };
    }

    renderPieces(view, previousView) {
        const rect = this.board.getBoundingClientRect();

        const width = rect.width;
        const height = rect.height;

        const occupied = new Map();

        for (
            let playerIndex = 0;
            playerIndex < view.players.length;
            playerIndex++
        ) {
            const player = view.players[playerIndex];

            const colour = COLOURS[playerIndex];

            for (
                let pieceIndex = 0;
                pieceIndex < player.pieces.length;
                pieceIndex++
            ) {
                const piece = player.pieces[pieceIndex];
                const oldpiece =
                    previousView?.players?.[playerIndex]?.pieces?.[pieceIndex];

                const element = this.pieces[colour][pieceIndex];

                if (
                    oldpiece &&
                    oldpiece.state === 1 &&
                    piece.state === 1 &&
                    oldpiece.progress !== piece.progress
                ) {
                    this.animatePiece(
                        element,
                        colour,
                        player,
                        piece,
                        pieceIndex,
                        occupied,
                        width,
                        height,
                        view,
                        oldpiece.progress,
                        piece.progress,
                    );
                } else {
                    this.renderPiece(
                        element,
                        colour,
                        player,
                        piece,
                        pieceIndex,
                        occupied,
                        width,
                        height,
                        view,
                    );
                }
            }
        }
    }

    renderPiece(
        element,
        colour,
        player,
        piece,
        pieceIndex,
        occupied,
        width,
        height,
        view,
    ) {
        const position = piecePosition(
            colour,
            {
                ...piece,
                index: pieceIndex,
            },
            width,
            height,
        );

        const key = `${Math.round(position.x)}:${Math.round(position.y)}`;

        let offset = occupied.get(key);

        if (!offset) offset = 0;

        occupied.set(key, offset + 1);

        const dx = (offset % 2) * 8;
        const dy = Math.floor(offset / 2) * 8;

        element.style.transform = `translate(${position.x + dx}px, ${position.y + dy}px) translate(-50%, -50%)`;

        this.updatePieceState(element, player, pieceIndex, view);
    }

    updatePieceState(element, player, pieceIndex, view) {
        element.onclick = null;

        element.classList.remove("legal", "current", "disabled");

        const myTurn = player.isCurrent && this.isLocalPlayer(player);

        if (!myTurn) {
            element.classList.add("disabled");

            return;
        }

        if (view.turnState !== 1) return;

        const legal = view.legalMoves && view.legalMoves.includes(pieceIndex);

        if (!legal) return;

        element.classList.add("legal", "current");

        element.onclick = () => {
            this.send({
                type: "move",

                payload: {
                    piece: pieceIndex,
                },
            });
        };
    }

    isLocalPlayer(player) {
        if (this.localPlayer === null) return true;

        return player.nickname === this.localPlayer;
    }

    waitForTransition(element) {
        return new Promise((resolve) => {
            const handler = () => {
                element.removeEventListener("transitionend", handler);
                resolve();
            };
            element.addEventListener("transitionend", handler);
        });
    }

    async animatePiece(
        element,
        colour,
        player,
        piece,
        pieceIndex,
        occupied,
        width,
        height,
        view,
        fromProgress,
        toProgress,
        stepMs = 300,
    ) {
        element.style.transition = `transform ${stepMs}ms linear`;

        const step = toProgress > fromProgress ? 1 : -1;
        let progress = fromProgress;

        while (progress !== toProgress) {
            progress += step;

            await this.renderPiece(
                element,
                colour,
                player,
                {
                    ...piece,
                    progress,
                },
                pieceIndex,
                occupied,
                width,
                height,
                view,
            );

            await this.waitForTransition(element);
        }

        element.style.transition = "";
    }

    escapeHtml(value) {
        const div = document.createElement("div");

        div.textContent = String(value);

        return div.innerHTML;
    }
}
