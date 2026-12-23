// renderer.js

import { calm, h, squareGrid } from "../../../dom.js";

export const ASSETS = "games/chess/web/assets";

const FILES = "abcdefgh";

const PROMOTIONS = { q: "Queen", r: "Rook", b: "Bishop", n: "Knight" };

const PIECES = { K: "king", Q: "queen", R: "rook", B: "bishop", N: "knight", P: "pawn" };

const nameOf = (row, col) => `${FILES[col]}${8 - row}`;

export class Board {
    constructor(stage, flipped, onMove) {
        this.flipped = flipped;
        this.onMove = onMove;
        this.selected = null;

        // row 0 is the eighth rank, black sees the board from the other side
        const { element, cells } = squareGrid(8, 8, {
            className: "squares ch-board",
            label: nameOf,
            onPick: (row, col) => this.pick(nameOf(row, col)),
            flipped,
        });

        this.squares = new Map();

        cells.forEach((line, row) =>
            line.forEach((cell, col) => {
                cell.classList.toggle("ch-dark", (row + col) % 2 === 1);

                if (col === (flipped ? 7 : 0)) cell.dataset.rank = 8 - row;

                if (row === (flipped ? 0 : 7)) cell.dataset.file = FILES[col];

                this.squares.set(nameOf(row, col), { cell, row, col });
            }),
        );

        this.promotion = h("div", { class: "ch-promotion", role: "group", "aria-label": "Promote to", hidden: true });

        stage.append(h("div", { class: "ch-frame" }, element, this.promotion));
    }

    pieceAt(name) {
        const { row, col } = this.squares.get(name);

        return this.view.board[row][col];
    }

    movesFrom(name) {
        return (this.view.legalMoves ?? []).filter((move) => move.from === name);
    }

    render(view, previous) {
        this.view = view;

        this.selected = null;

        this.promotion.hidden = true;

        this.paint();

        if (previous && previous.moves.length !== view.moves.length) this.slide(view.lastMove);
    }

    paint() {
        const view = this.view;

        const targets = new Set(this.movesFrom(this.selected).map((move) => move.to));

        const movable = new Set((view.legalMoves ?? []).map((move) => move.from));

        for (const [name, { cell, row, col }] of this.squares) {
            const piece = view.board[row][col];

            const target = targets.has(name);

            // a pawn that moves diagonally always takes something, en passant too
            const takes = target && (piece !== "" || (this.pieceAt(this.selected)[1] === "P" && this.selected[0] !== name[0]));

            cell.classList.toggle("ch-last", view.lastMove?.from === name || view.lastMove?.to === name);
            cell.classList.toggle("ch-check", view.checkSquare === name);
            cell.classList.toggle("ch-selected", this.selected === name);
            cell.classList.toggle("ch-target", target && !takes);
            cell.classList.toggle("ch-takes", takes);
            cell.classList.toggle("cell--can", target || movable.has(name));

            cell.setAttribute("aria-label", piece ? `${name}, ${piece[0] === "w" ? "white" : "black"} ${PIECES[piece[1]]}` : name);

            if (cell.dataset.piece === piece) continue;

            cell.dataset.piece = piece;

            cell.replaceChildren(...(piece ? [h("img", { class: "ch-piece", src: `${ASSETS}/piece-${piece}.svg`, alt: "", draggable: "false" })] : []));
        }
    }

    pick(name) {
        if (this.view.gameOver) return;

        this.promotion.hidden = true;

        const options = this.selected ? this.movesFrom(this.selected).filter((move) => move.to === name) : [];

        if (options.length) {
            // the server sends one move for every piece a pawn can become
            if (options[0].promotion) this.askPromotion(options[0]);
            else this.onMove({ from: options[0].from, to: name });

            return;
        }

        this.selected = name !== this.selected && this.movesFrom(name).length ? name : null;

        this.paint();
    }

    askPromotion({ from, to }) {
        const colour = this.pieceAt(from)[0];

        this.promotion.replaceChildren(
            ...Object.entries(PROMOTIONS).map(([letter, label]) =>
                h(
                    "button",
                    {
                        class: "ch-promotion__choice",
                        "aria-label": label,
                        onclick: () => {
                            this.promotion.hidden = true;

                            this.onMove({ from, to, promotion: letter });
                        },
                    },
                    h("img", { src: `${ASSETS}/piece-${colour}${letter.toUpperCase()}.svg`, alt: "" }),
                ),
            ),
        );

        this.promotion.hidden = false;

        this.promotion.firstChild.focus();
    }

    slide({ from, to }) {
        const target = this.squares.get(to).cell;

        const piece = target.firstChild;

        if (!piece || calm()) return;

        const a = this.squares.get(from).cell.getBoundingClientRect();
        const b = target.getBoundingClientRect();

        piece.animate([{ transform: `translate(${a.left - b.left}px, ${a.top - b.top}px)` }, { transform: "none" }], {
            duration: 200,
            easing: "cubic-bezier(0.22, 1, 0.36, 1)",
        });
    }
}
