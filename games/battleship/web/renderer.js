// renderer.js

import { h, squareGrid } from "../../../dom.js";

const SIZE = 10;

const LETTERS = "ABCDEFGHIJ";

const squares = ({ row, col, vertical, size }) => Array.from({ length: size }, (_, i) => (vertical ? [row + i, col] : [row, col + i]));

export function fits(ship, others) {
    const taken = new Set(others.flatMap(squares).map(String));

    return squares(ship).every(([row, col]) => row < SIZE && col < SIZE && !taken.has(String([row, col])));
}

export function randomFleet(sizes) {
    const fleet = [];

    for (const size of sizes) {
        let ship;

        do {
            const vertical = Math.random() < 0.5;

            const along = Math.floor(Math.random() * (SIZE - size + 1));
            const across = Math.floor(Math.random() * SIZE);

            ship = { size, vertical, row: vertical ? along : across, col: vertical ? across : along };
        } while (!fits(ship, fleet));

        fleet.push(ship);
    }

    return fleet;
}

// seen from above with the bow on the right, a square is 40 units
export function hull({ size }) {
    const w = size * 40;

    let deck = "";

    for (let i = 0; i < size; i++) {
        const x = i * 40 + 20;

        if (i === Math.floor(size / 2)) deck += `<rect x="${x - 13}" y="12" width="26" height="16" rx="3" fill="#5d6468"/><rect x="${x - 6}" y="15" width="12" height="10" rx="2" fill="#3f4549"/>`;
        else deck += `<circle cx="${x}" cy="20" r="6" fill="#5d6468"/><path d="M${x} 20h12" stroke="#3f4549" stroke-width="3" stroke-linecap="round"/>`;
    }

    return `<svg viewBox="0 0 ${w} 40" preserveAspectRatio="none" aria-hidden="true">
        <path d="M10 6H${w - 26}Q${w - 8} 8 ${w - 3} 20Q${w - 8} 32 ${w - 26} 34H10Q4 34 4 28V12Q4 6 10 6Z" fill="#a9b0b1" stroke="#6d7577" stroke-width="2"/>
        ${deck}
    </svg>`;
}

export class Sea {
    constructor(title, onPick) {
        const { element, cells } = squareGrid(SIZE, SIZE, {
            className: "squares bs-grid",
            label: (row, col) => `${LETTERS[row]}${col + 1}`,
            onPick,
        });

        this.cells = cells;

        this.fleet = h("div", { class: "bs-fleet" });

        this.element = h("section", { class: "bs-sea", "aria-label": title }, h("h2", { class: "bs-title" }, title), h("div", { class: "bs-water" }, element, this.fleet));
    }

    render({ shots, ships, sunk, last, selected, can }) {
        this.fleet.replaceChildren(
            ...ships.map((ship, i) =>
                h("div", {
                    class: `bs-ship${ship.vertical ? " bs-ship--vertical" : ""}${sunk[i] ? " bs-ship--sunk" : ""}${selected === i ? " bs-ship--selected" : ""}`,
                    style: { "--row": ship.row, "--col": ship.col, "--size": ship.size },
                    html: hull(ship),
                }),
            ),
        );

        const occupied = new Set(ships.flatMap(squares).map(String));

        this.cells.forEach((line, row) =>
            line.forEach((cell, col) => {
                const shot = shots[row][col];

                cell.className = [
                    "cell",
                    shot === 1 && "bs-miss",
                    shot === 2 && "bs-hit",
                    last?.row === row && last?.col === col && "bs-last",
                    can(row, col) && "cell--can",
                ]
                    .filter(Boolean)
                    .join(" ");

                const state = ["", ", miss", ", hit"][shot] + (occupied.has(String([row, col])) ? ", ship" : "");

                cell.setAttribute("aria-label", `${LETTERS[row]}${col + 1}${state}`);
            }),
        );
    }
}
