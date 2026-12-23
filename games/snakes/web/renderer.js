// renderer.js
//
// The board is drawn from the snakes and ladders the server sends, a square is 100 units wide

import { calm, h } from "../../../dom.js";
import { COLOURS } from "../../../game-shell.js";

const STEP_MS = 180;

const SKINS = [
    ["#4c8a50", "#35653a"],
    ["#c2603c", "#8f4127"],
    ["#5a7fb0", "#3f5c85"],
    ["#b98a2c", "#8a641a"],
];

// rows go left to right and back, starting at the bottom left
export function centre(square) {
    const row = Math.floor((square - 1) / 10);
    const col = (square - 1) % 10;

    return { x: (row % 2 ? 9 - col : col) * 100 + 50, y: (9 - row) * 100 + 50 };
}

function ladder({ from, to }) {
    const a = centre(from);
    const b = centre(to);

    const length = Math.hypot(b.x - a.x, b.y - a.y);

    const nx = (-(b.y - a.y) / length) * 20;
    const ny = ((b.x - a.x) / length) * 20;

    const count = Math.round(length / 42);

    let rungs = "";

    for (let i = 1; i < count; i++) {
        const x = a.x + ((b.x - a.x) * i) / count;
        const y = a.y + ((b.y - a.y) * i) / count;

        rungs += `M${x - nx} ${y - ny}L${x + nx} ${y + ny}`;
    }

    const rails = `M${a.x - nx} ${a.y - ny}L${b.x - nx} ${b.y - ny}M${a.x + nx} ${a.y + ny}L${b.x + nx} ${b.y + ny}`;

    return `<g fill="none" stroke-linecap="round"><path d="${rungs}" stroke="#a87a43" stroke-width="8"/><path d="${rails}" stroke="#7d5529" stroke-width="10"/></g>`;
}

function snake({ from, to }, index) {
    const head = centre(from);
    const tail = centre(to);

    const dx = tail.x - head.x;
    const dy = tail.y - head.y;

    const length = Math.hypot(dx, dy);

    const nx = -dy / length;
    const ny = dx / length;

    const bends = Math.max(2, Math.round(length / 130));

    const points = [];

    for (let i = 0; i <= bends * 8; i++) {
        const t = i / (bends * 8);

        // no swing at the ends, so that the head and the tail are in the middle of their squares
        const swing = Math.sin(t * bends * Math.PI) * 26 * Math.sin(Math.min(1, t * 4, (1 - t) * 4) * (Math.PI / 2));

        points.push([head.x + dx * t + nx * swing, head.y + dy * t + ny * swing]);
    }

    const path = points.map(([x, y], i) => `${i ? "L" : "M"}${x.toFixed(1)} ${y.toFixed(1)}`).join("");

    const [skin, edge] = SKINS[index % SKINS.length];

    const angle = (Math.atan2(head.y - points[3][1], head.x - points[3][0]) * 180) / Math.PI;

    return `
        <g fill="none" stroke-linecap="round" stroke-linejoin="round">
            <path d="${path}" stroke="${edge}" stroke-width="26"/>
            <path d="${path}" stroke="${skin}" stroke-width="18"/>
            <path d="${path}" stroke="#f0e6d2" stroke-width="5" stroke-dasharray="1 22" opacity="0.8"/>
        </g>
        <g transform="translate(${head.x} ${head.y}) rotate(${angle})">
            <path d="M24 0h14m0 0l8-5m-8 5l8 5" fill="none" stroke="#b03a2e" stroke-width="3" stroke-linecap="round"/>
            <ellipse rx="27" ry="20" fill="${skin}" stroke="${edge}" stroke-width="4"/>
            <g fill="#f7f2e7"><circle cx="9" cy="-9" r="6"/><circle cx="9" cy="9" r="6"/></g>
            <g fill="#2a231a"><circle cx="11" cy="-9" r="3"/><circle cx="11" cy="9" r="3"/></g>
        </g>`;
}

export function boardArt(links) {
    let squares = "";

    for (let square = 1; square <= 100; square++) {
        const { x, y } = centre(square);

        const shade = square === 100 ? "#e0b04c" : ["#f0e6d2", "#e2d3b4"][square % 2];

        squares += `<rect x="${x - 50}" y="${y - 50}" width="100" height="100" fill="${shade}"/>
            <text x="${x - 42}" y="${y - 24}" font-size="24" fill="#6b5d45">${square}</text>`;
    }

    return `<svg viewBox="0 0 1000 1000" aria-hidden="true" font-family="Baloo 2, sans-serif" font-weight="600">
        ${squares}
        ${links.filter((link) => link.to > link.from).map(ladder).join("")}
        ${links.filter((link) => link.to < link.from).map(snake).join("")}
    </svg>`;
}

export class Board {
    constructor(stage, view) {
        this.pawns = view.players.map((player) =>
            h(
                "div",
                { class: "sl-layer" },
                h("span", { class: `sl-pawn sl-pawn--${COLOURS[player.seat]}`, style: { "--seat": player.seat } }, [...player.nickname][0].toUpperCase()),
            ),
        );

        stage.append(h("div", { class: "sl-board" }, h("div", { class: "sl-art", html: boardArt(view.links) }), this.pawns));
    }

    destroy() {
        clearTimeout(this.timer);
    }

    render(view, previous) {
        clearTimeout(this.timer);

        const roll = view.lastRoll;

        const isNew = previous && roll && roll.number !== previous.lastRoll?.number;

        view.players.forEach((player) => {
            this.pawns[player.seat].hidden = player.left;

            if (!isNew || player.seat !== roll.seat) this.place(player.seat, player.position);
        });

        if (!isNew) return;

        if (calm()) {
            this.place(roll.seat, roll.to);

            return;
        }

        // square by square, then the snake or ladder in one go
        const path = [];

        for (let square = roll.from + 1; square <= roll.landed; square++) path.push(square);

        if (roll.to !== roll.landed) path.push(roll.to);

        const walk = () => {
            const next = path.shift();

            if (next === undefined) return;

            const slides = !path.length && roll.to !== roll.landed;

            this.pawns[roll.seat].classList.toggle("sl-layer--slide", slides);

            this.place(roll.seat, next);

            this.timer = setTimeout(walk, STEP_MS);
        };

        walk();
    }

    place(seat, square) {
        const pawn = this.pawns[seat];

        pawn.classList.toggle("sl-layer--start", square === 0);

        const { x, y } = centre(square || 1);

        pawn.style.transform = `translate(${x / 10}%, ${y / 10}%)`;
    }
}
