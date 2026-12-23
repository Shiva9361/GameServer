// Draws the board, the pieces and the dice of Ludo: node tools/ludo.mjs
// They go to games/ludo/web/art, the handmade originals stay in games/ludo/web/assets.

import { mkdirSync, writeFileSync } from "node:fs";
import "./resolve.mjs";

const { START_INDEX, goalPosition, homePosition, trackPosition } = await import("../games/ludo/web/geometry.js");

const IVORY = "#f0e6d2";
const IVORY_DARK = "#cbbd9f";
const INK = "#2a231a";

const COLOURS = {
    red: ["#cf4f3c", "#9c3526"],
    green: ["#4f9457", "#39703f"],
    yellow: ["#e5b43f", "#b98a24"],
    blue: ["#4a82c4", "#335f94"],
};

// the same as SafeSquares in board.go
const SAFE = [0, 8, 13, 21, 26, 34, 39, 47];

const SIZE = 1500; // a square is 100 units

const range = (n) => [...Array(n).keys()];

const square = ({ x, y }, fill) => `<rect x="${x - 47}" y="${y - 47}" width="94" height="94" rx="10" fill="${fill}"/>`;

function star({ x, y }, fill) {
    const points = range(10).map((i) => {
        const radius = i % 2 ? 14 : 31;
        const angle = (i * Math.PI) / 5 - Math.PI / 2;

        return `${(x + radius * Math.cos(angle)).toFixed(1)} ${(y + 2 + radius * Math.sin(angle)).toFixed(1)}`;
    });

    return `<path d="M${points.join("L")}Z" fill="${fill}" stroke="${fill}" stroke-width="6" stroke-linejoin="round"/>`;
}

function yard(colour) {
    const [fill, dark] = COLOURS[colour];

    const spots = range(4).map((piece) => homePosition(colour, piece, SIZE, SIZE));

    // the middle of the four spots is the middle of the yard
    const x = spots.reduce((sum, spot) => sum + spot.x, 0) / 4;
    const y = spots.reduce((sum, spot) => sum + spot.y, 0) / 4;

    return `
        <rect x="${x - 288}" y="${y - 288}" width="576" height="576" rx="36" fill="${fill}"/>
        <rect x="${x - 160}" y="${y - 160}" width="320" height="320" rx="44" fill="${dark}"/>
        <rect x="${x - 160}" y="${y - 152}" width="320" height="312" rx="44" fill="${IVORY}"/>
        ${spots.map((spot) => `<circle cx="${spot.x}" cy="${spot.y}" r="43" fill="${fill}" opacity="0.32"/>`).join("")}`;
}

function board() {
    const starts = new Map(Object.entries(START_INDEX).map(([colour, index]) => [index, colour]));

    const track = range(52).map((index) => {
        const at = trackPosition(index, SIZE, SIZE);
        const start = starts.get(index);

        return square(at, start ? COLOURS[start][0] : IVORY) + (SAFE.includes(index) ? star(at, start ? IVORY : IVORY_DARK) : "");
    });

    // the last square of every goal is inside of the middle
    const goals = Object.keys(COLOURS).flatMap((colour) => range(5).map((i) => square(goalPosition(colour, i, SIZE, SIZE), COLOURS[colour][0])));

    const corners = { red: "M603 897H897", green: "M603 603V897", yellow: "M603 603H897", blue: "M897 603V897" };

    const middle = Object.entries(corners).map(([colour, side]) => `<path d="${side}L750 750Z" fill="${COLOURS[colour][0]}"/>`);

    return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 ${SIZE} ${SIZE}">
        <defs><clipPath id="middle"><rect x="603" y="603" width="294" height="294" rx="14"/></clipPath></defs>
        <rect width="${SIZE}" height="${SIZE}" fill="${IVORY_DARK}"/>
        ${Object.keys(COLOURS).map(yard).join("")}${track.join("")}${goals.join("")}
        <g clip-path="url(#middle)">${middle.join("")}</g>
        <path d="M603 603L897 897M897 603L603 897" stroke="${IVORY_DARK}" stroke-width="6"/>
    </svg>`;
}

// the pawn from the cover, with an ivory rim because it often stands on its own colour
function piece([fill, dark]) {
    const body = `M-34 0C-34-14-14-22-11-64H11C14-22 34-14 34 0C34 12-34 12-34 0Z`;

    return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="-42 -114 84 132" width="84" height="132">
        <ellipse cy="7" rx="41" ry="11" fill="#000" opacity="0.3"/>
        <g fill="${IVORY}" stroke="${IVORY}" stroke-width="11" stroke-linejoin="round"><path d="${body}"/><circle cy="-82" r="25"/></g>
        <path d="${body}" fill="${fill}"/>
        <path d="M11-64C14-22 34-14 34 0C34 7 14 9 0 9C10-10 6-40 4-64Z" fill="${dark}"/>
        <circle cy="-82" r="25" fill="${fill}"/>
        <path d="M8-105.700A25 25 0 0 1 4-57.300A36 36 0 0 0 8-105.700Z" fill="${dark}"/>
    </svg>`;
}

function dice(value) {
    const [l, m, r] = [18, 32, 46];
    const [t, c, b] = [16, 30, 44];

    const pips = {
        blank: [],
        1: [[m, c]],
        2: [[l, t], [r, b]],
        3: [[l, t], [m, c], [r, b]],
        4: [[l, t], [r, t], [l, b], [r, b]],
        5: [[l, t], [r, t], [m, c], [l, b], [r, b]],
        6: [[l, t], [l, c], [l, b], [r, t], [r, c], [r, b]],
    };

    return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="64" height="64">
        <rect x="2" y="6" width="60" height="58" rx="12" fill="${IVORY_DARK}"/>
        <rect x="2" y="0" width="60" height="59" rx="12" fill="${IVORY}"/>
        <g fill="${INK}">${pips[value].map(([x, y]) => `<circle cx="${x}" cy="${y}" r="5.500"/>`).join("")}</g>
    </svg>`;
}

const folder = new URL("../games/ludo/web/art/", import.meta.url);

mkdirSync(folder, { recursive: true });

const save = (name, svg) => writeFileSync(new URL(name, folder), `${svg.replace(/\s*\n\s*/g, "\n")}\n`);

save("board.svg", board());

for (const [colour, shades] of Object.entries(COLOURS)) save(`piece-${colour}.svg`, piece(shades));

for (const value of ["blank", 1, 2, 3, 4, 5, 6]) save(`dice-${value}.svg`, dice(value));
