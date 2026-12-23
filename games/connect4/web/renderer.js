// renderer.js

import { h } from "../../../dom.js";

const ROWS = 6;
const COLS = 7;

export const COLOURS = ["red", "yellow"];

export class Board {
    constructor(stage, onDrop) {
        this.slots = Array.from({ length: ROWS }, () => []);

        this.columns = Array.from({ length: COLS }, (_, col) => {
            const button = h("button", { class: "c4-column", "aria-label": `Column ${col + 1}`, onclick: () => onDrop(col) });

            button.append(h("span", { class: "c4-ghost" }));

            for (let row = 0; row < ROWS; row++) button.append((this.slots[row][col] = h("span", { class: "c4-hole" })));

            return button;
        });

        stage.append(h("div", { class: "c4-board" }, this.columns));
    }

    render(view, previous, seat) {
        const winning = new Set((view.winningCells ?? []).map(([row, col]) => `${row}:${col}`));

        this.columns.forEach((button, col) => {
            button.disabled = !view.legalMoves?.includes(col);

            button.firstChild.className = `c4-ghost c4-disc c4-disc--${COLOURS[seat]}`;
        });

        for (let row = 0; row < ROWS; row++) {
            for (let col = 0; col < COLS; col++) {
                const slot = this.slots[row][col];

                const owner = view.board[row][col];

                if (!owner) {
                    slot.replaceChildren();

                    continue;
                }

                const disc = slot.firstChild ?? h("span", { style: { "--fall": row + 1 } });

                const isNew = !slot.firstChild && previous;

                disc.className = [
                    `c4-disc c4-disc--${COLOURS[owner - 1]}`,
                    (isNew || disc.classList.contains("c4-disc--drop")) && "c4-disc--drop",
                    view.lastMove?.row === row && view.lastMove?.col === col && "c4-disc--last",
                    winning.has(`${row}:${col}`) && "c4-disc--win",
                    winning.size && !winning.has(`${row}:${col}`) && "c4-disc--faded",
                ]
                    .filter(Boolean)
                    .join(" ");

                if (!slot.firstChild) slot.append(disc);
            }
        }
    }
}
