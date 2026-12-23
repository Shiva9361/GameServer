// renderer.js

import { calm, h, squareGrid } from "../../../dom.js";

export const NAMES = ["red", "ivory"];

const same = (a, row, col) => a?.row === row && a?.col === col;

export class Board {
    constructor(stage, flipped, onMove) {
        this.onMove = onMove;

        const { element, cells } = squareGrid(8, 8, {
            className: "squares ck-board",
            label: (row, col) => `Row ${row + 1}, column ${col + 1}`,
            onPick: (row, col) => this.pick(row, col),
            flipped,
        });

        this.cells = cells;

        cells.forEach((line, row) => line.forEach((cell, col) => cell.classList.toggle("ck-dark", (row + col) % 2 === 1)));

        stage.append(element);
    }

    pick(row, col) {
        const moves = this.view.legalMoves ?? [];

        if (this.selected && moves.some((move) => same(move.from, this.selected.row, this.selected.col) && same(move.to, row, col))) {
            this.onMove(this.selected, { row, col });

            return;
        }

        const movable = moves.some((move) => same(move.from, row, col));

        this.selected = movable && !same(this.selected, row, col) ? { row, col } : null;

        this.paint();
    }

    render(view) {
        const moved = this.view && view.lastMove && JSON.stringify(view.lastMove) !== JSON.stringify(this.view.lastMove);

        this.view = view;

        // in the middle of a jump there is only one piece to pick
        this.selected = view.legalMoves ? (view.chain ?? null) : null;

        this.paint();

        if (moved) this.slide(view.lastMove);
    }

    paint() {
        const { board, legalMoves = [], lastMove } = this.view;

        this.cells.forEach((line, row) =>
            line.forEach((cell, col) => {
                const piece = board[row][col];

                const target = this.selected && legalMoves.some((move) => same(move.from, this.selected.row, this.selected.col) && same(move.to, row, col));

                const movable = legalMoves.some((move) => same(move.from, row, col));

                cell.classList.toggle("ck-target", !!target);
                cell.classList.toggle("ck-movable", movable);
                cell.classList.toggle("cell--can", !!target || movable);
                cell.classList.toggle("ck-selected", same(this.selected, row, col));
                cell.classList.toggle("ck-last", same(lastMove?.from, row, col) || same(lastMove?.to, row, col));

                if (!piece) {
                    cell.replaceChildren();

                    return;
                }

                const name = NAMES[(piece - 1) % 2];

                const king = piece > 2;

                if (!cell.firstChild) cell.append(h("span", {}));

                cell.firstChild.className = `ck-piece ck-piece--${name}${king ? " ck-piece--king" : ""}`;

                cell.setAttribute("aria-label", `Row ${row + 1}, column ${col + 1}, ${name} ${king ? "king" : "man"}`);
            }),
        );
    }

    slide({ from, to }) {
        const piece = this.cells[to.row][to.col].firstChild;

        if (!piece || calm()) return;

        const a = this.cells[from.row][from.col].getBoundingClientRect();
        const b = this.cells[to.row][to.col].getBoundingClientRect();

        piece.animate([{ transform: `translate(${a.left - b.left}px, ${a.top - b.top}px)` }, { transform: "none" }], {
            duration: 220,
            easing: "cubic-bezier(0.22, 1, 0.36, 1)",
        });
    }
}
