// renderer.js

import { h, squareGrid } from "../../../dom.js";

export const NAMES = ["dark", "light"];

export class Board {
    constructor(stage, onPlace) {
        const { element, cells } = squareGrid(8, 8, {
            className: "squares rv-board",
            label: (row, col) => `Row ${row + 1}, column ${col + 1}`,
            onPick: (row, col) => {
                if (cells[row][col].classList.contains("cell--can")) onPlace({ row, col });
            },
        });

        this.cells = cells;

        stage.append(element);
    }

    render(view) {
        const legal = new Set((view.legalMoves ?? []).map(({ row, col }) => row * 8 + col));

        this.cells.forEach((line, row) =>
            line.forEach((cell, col) => {
                const owner = view.board[row][col];

                cell.classList.toggle("cell--can", legal.has(row * 8 + col));

                cell.classList.toggle("rv-last", view.lastMove?.row === row && view.lastMove?.col === col);

                if (!owner) {
                    cell.replaceChildren();

                    return;
                }

                // the same element turns over, so that the flip can be seen
                if (!cell.firstChild) cell.append(h("span", { class: "rv-disc" }));

                cell.firstChild.className = `rv-disc rv-disc--${NAMES[owner - 1]}`;

                cell.setAttribute("aria-label", `Row ${row + 1}, column ${col + 1}, ${NAMES[owner - 1]}`);
            }),
        );
    }
}
