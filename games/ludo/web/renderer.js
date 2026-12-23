// renderer.js

import { calm, h } from "../../../dom.js";
import { COLOURS } from "../../../game-shell.js";
import { piecePosition } from "./geometry.js";

const ACTIVE = 1;

const STEP_MS = 160;

export class Board {
    constructor(stage, numPlayers, onMove) {
        this.pieces = COLOURS.slice(0, numPlayers).map((colour, seat) =>
            Array.from({ length: 4 }, (_, index) => {
                const button = h(
                    "button",
                    { class: "ludo-piece", "aria-label": `${colour} piece ${index + 1}`, disabled: true, onclick: () => onMove(index) },
                    h("img", { src: `games/ludo/web/art/piece-${colour}.svg`, alt: "", draggable: "false" }),
                );

                return { colour, seat, index, button, layer: h("div", { class: "ludo-layer" }, button), timer: null };
            }),
        );

        stage.append(
            h(
                "div",
                { class: "ludo-board" },
                h("img", { class: "ludo-track", src: "games/ludo/web/art/board.svg", alt: "", draggable: "false" }),
                this.pieces.flat().map((piece) => piece.layer),
            ),
        );
    }

    destroy() {
        for (const piece of this.pieces.flat()) clearTimeout(piece.timer);
    }

    render(view, previous, seat) {
        this.view = view;

        for (const piece of this.pieces.flat()) {
            const state = view.players[piece.seat].pieces[piece.index];

            const before = previous?.players[piece.seat].pieces[piece.index];

            const legal = piece.seat === seat && !!view.legalMoves?.includes(piece.index);

            piece.button.disabled = !legal;

            piece.button.classList.toggle("ludo-piece--legal", legal);

            if (before && JSON.stringify(before) === JSON.stringify(state)) continue; // may still be walking there

            // a newer view always wins over a walk that is not done yet
            clearTimeout(piece.timer);

            if (before?.state === ACTIVE && state.state !== 0 && state.progress > before.progress && !calm()) this.walk(piece, before.progress, state);
            else this.place(piece, state);
        }

        this.spread();
    }

    walk(piece, progress, state) {
        if (progress >= state.progress) {
            this.place(piece, state);

            this.spread();

            return;
        }

        this.place(piece, { state: ACTIVE, progress: progress + 1 });

        piece.timer = setTimeout(() => this.walk(piece, progress + 1, state), STEP_MS);
    }

    // the layer is as big as the board, so percentages of it are percentages of the board and nothing depends on pixels
    place(piece, state) {
        const { x, y } = piecePosition(piece.colour, { ...state, index: piece.index }, 100, 100);

        piece.x = x;
        piece.y = y;

        piece.layer.style.transform = `translate(${x}%, ${y}%)`;

        piece.layer.style.zIndex = Math.round(y);
    }

    // pieces on the same square stand next to each other
    spread() {
        const squares = new Map();

        for (const piece of this.pieces.flat()) {
            const key = `${Math.round(piece.x)}:${Math.round(piece.y)}`;

            squares.set(key, [...(squares.get(key) ?? []), piece]);
        }

        for (const together of squares.values()) {
            together.forEach((piece, i) => {
                piece.button.style.setProperty("--shift", together.length > 1 ? (i - (together.length - 1) / 2) * (together.length > 2 ? 0.28 : 0.45) : 0);
            });
        }
    }
}
