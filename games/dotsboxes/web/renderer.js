// renderer.js

import { h } from "../../../dom.js";
import { COLOURS } from "../../../game-shell.js";

const SIZE = 5;

// rows and columns alternate between dots with lines (even) and boxes (odd)
export class Board {
    constructor(stage, onDraw) {
        this.lines = [];
        this.boxes = [];

        const board = h("div", { class: "db-board" });

        for (let y = 0; y <= SIZE * 2; y++) {
            for (let x = 0; x <= SIZE * 2; x++) {
                const row = y >> 1;
                const col = x >> 1;

                if (y % 2 === 0 && x % 2 === 0) {
                    board.append(h("span", { class: "db-dot" }));
                } else if (y % 2 === 1 && x % 2 === 1) {
                    const element = h("span", { class: "db-box" });

                    this.boxes.push({ row, col, element });

                    board.append(element);
                } else {
                    const vertical = y % 2 === 1;

                    const element = h("button", {
                        class: `db-line db-line--${vertical ? "v" : "h"}`,
                        "aria-label": `${vertical ? "Vertical" : "Horizontal"} line, row ${row + 1}, column ${col + 1}`,
                        onclick: () => onDraw({ vertical, row, col }),
                    });

                    this.lines.push({ vertical, row, col, element });

                    board.append(element);
                }
            }
        }

        stage.append(board);
    }

    render(view) {
        const last = view.lastLine;

        for (const { vertical, row, col, element } of this.lines) {
            const owner = (vertical ? view.board.vertical : view.board.horizontal)[row][col];

            element.disabled = !!owner || !view.canDraw;

            const isLast = last && last.vertical === vertical && last.row === row && last.col === col;

            element.className = [
                `db-line db-line--${vertical ? "v" : "h"}`,
                owner && `db-line--taken db--${COLOURS[owner - 1]}`,
                isLast && "db-line--last",
            ]
                .filter(Boolean)
                .join(" ");
        }

        for (const { row, col, element } of this.boxes) {
            const owner = view.board.boxes[row][col];

            element.className = `db-box${owner ? ` db-box--taken db--${COLOURS[owner - 1]}` : ""}`;

            // the first letter says whose it is without the colour
            element.textContent = owner ? [...view.players[owner - 1].nickname][0].toUpperCase() : "";
        }
    }
}
