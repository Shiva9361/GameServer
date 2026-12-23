// Draws the box covers: node tools/covers.mjs
//
// Every cover is a close-up of its game, 400 x 280, flat colours with one direction of light from the top left.

import { writeFileSync } from "node:fs";
import "./resolve.mjs";

const { hull } = await import("../games/battleship/web/renderer.js");
const { boardArt } = await import("../games/snakes/web/renderer.js");

const C = {
    red: "#cf4f3c", redDark: "#9c3526", green: "#4f9457", greenDark: "#39703f", yellow: "#e5b43f", yellowDark: "#b98a24", blue: "#4a82c4", blueDark: "#335f94",
    ivory: "#f0e6d2", ivoryDark: "#cbbd9f", ink: "#2a231a",
};

const FONT = `font-family="Baloo 2, Trebuchet MS, sans-serif" font-weight="600"`;

const range = (n) => [...Array(n).keys()];

const pip = (x, y) => `<circle cx="${x}" cy="${y}" r="7" fill="${C.ink}"/>`;

function die(x, y, turn, pips) {
    const at = { 1: [[0, 0]], 5: [[-20, -20], [20, -20], [0, 0], [-20, 20], [20, 20]], 6: [[-20, -22], [-20, 0], [-20, 22], [20, -22], [20, 0], [20, 22]] }[pips];

    return `<g transform="translate(${x} ${y}) rotate(${turn})">
        <rect x="-38" y="-32" width="76" height="76" rx="14" fill="${C.ivoryDark}"/>
        <rect x="-38" y="-38" width="76" height="76" rx="14" fill="${C.ivory}"/>
        ${at.map(([px, py]) => pip(px, py)).join("")}</g>`;
}

function pawn(x, y, colour, dark, scale = 1) {
    return `<g transform="translate(${x} ${y}) scale(${scale})">
        <ellipse cy="4" rx="40" ry="13" fill="#000" opacity="0.22"/>
        <path d="M-34 0C-34-14-14-22-11-64H11C14-22 34-14 34 0C34 12-34 12-34 0Z" fill="${colour}"/>
        <path d="M11-64C14-22 34-14 34 0C34 7 14 9 0 9C10-10 6-40 4-64Z" fill="${dark}"/>
        <circle cy="-82" r="25" fill="${colour}"/><path d="M8-106A25 25 0 0 1 4-57A36 36 0 0 0 8-106Z" fill="${dark}"/></g>`;
}

const covers = {
    ludo() {
        const cells = range(6).flatMap((row) =>
            range(3).map((col) => {
                const home = col === 1 && row > 0;

                return `<rect x="${col * 46}" y="${row * 46}" width="46" height="46" fill="${home ? C.yellow : C.ivory}" stroke="#b9a988" stroke-width="2"/>`;
            }),
        );

        return `<rect width="400" height="280" fill="${C.ivoryDark}"/>
            <g transform="translate(118 -34) rotate(12)">
                <rect x="-300" y="-60" width="290" height="330" rx="10" fill="${C.green}"/><rect x="-190" y="40" width="130" height="150" rx="16" fill="${C.ivory}"/>
                <rect x="148" y="-90" width="330" height="360" rx="10" fill="${C.yellow}"/><rect x="200" y="20" width="190" height="180" rx="20" fill="${C.ivory}"/>
                ${cells.join("")}
                <path d="M0 276L69 345L138 276Z" fill="${C.yellowDark}"/>
            </g>
            ${pawn(92, 216, C.green, C.greenDark, 1.15)}${pawn(186, 190, C.red, C.redDark, 1.15)}${die(312, 176, -14, 6)}`;
    },

    uno() {
        const card = (turn, colour, dark, text) => `<g transform="translate(200 390) rotate(${turn}) translate(0 -230)">
            <rect x="-62" y="-93" width="130" height="192" rx="18" fill="#000" opacity="0.18"/>
            <rect x="-65" y="-97" width="130" height="194" rx="18" fill="${C.ivory}"/><rect x="-56" y="-88" width="112" height="176" rx="11" fill="${colour}"/>
            <ellipse rx="44" ry="74" transform="rotate(24)" fill="${C.ivory}"/>
            <text ${FONT} font-size="84" text-anchor="middle" y="29" fill="${dark}">${text}</text>
            <text ${FONT} font-size="28" x="-46" y="-60" fill="#fff">${text}</text></g>`;

        return `<rect width="400" height="280" fill="#2f5a4a"/>
            ${card(-34, C.blue, C.blueDark, "7")}${card(-11, C.green, C.greenDark, "2")}${card(12, C.yellow, "#9a6e0c", "+2")}${card(35, C.red, C.redDark, "4")}`;
    },

    chess() {
        const squares = range(4).flatMap((row) => range(7).map((col) => ((row + col) % 2 ? `<path d="M${col * 80 - 80} ${row * 80}h80v80h-80z"/>` : "")));

        const knight = "M13.5 35c0-6.5 1.8-10.5 5.6-13.4-2.4.8-6.2.5-8.6-2.4-.9-1.1-.6-2.3.2-3.3 1.6-2 3.5-4.6 4.5-7.9l.5-2.1 2.9 1.9c1.8-1.1 4-1.7 6.4-1.1 5.4 1.3 9.6 7 9.6 14.6 0 4.7.3 8.3 1.1 13.7z";

        const piece = (x, y, scale, fill, edge) => `<g transform="translate(${x} ${y}) scale(${scale})">
            <ellipse cx="23" cy="40" rx="17" ry="4" fill="#000" opacity="0.25"/>
            <g fill="${fill}" stroke="${edge}" stroke-width="1.4" stroke-linejoin="round"><path d="${knight}"/><rect x="9" y="35" width="27" height="5" rx="2"/></g>
            <circle cx="18" cy="14" r="1.3" fill="${edge}"/><path d="M29 11c3 3 4 8 3.600 14" fill="none" stroke="${edge}" stroke-width="1.2" stroke-linecap="round"/></g>`;

        return `<rect width="400" height="280" fill="#d9c19a"/><g transform="translate(20 -20) rotate(-8 200 140)" fill="#94714f">${squares.join("")}</g>
            <g transform="translate(400 0) scale(-1 1)">${piece(6, 50, 4.2, "#332c25", "#171310")}</g>${piece(4, 6, 6.2, C.ivory, C.ink)}`;
    },

    snakes() {
        const art = boardArt([{ from: 62, to: 37 }, { from: 53, to: 33 }, { from: 41, to: 79 }]).replace("<svg ", `<svg x="0" y="0" width="400" height="280" preserveAspectRatio="xMidYMid slice" `);

        return art.replace('viewBox="0 0 1000 1000"', 'viewBox="0 190 700 490"') + pawn(214, 246, C.red, C.redDark, 0.8);
    },

    battleship() {
        const ship = (x, y, size, turn, scale) =>
            `<g transform="translate(${x} ${y}) rotate(${turn}) scale(${scale})"><path d="M-8 24H${size * 40 - 30}l24-6-20 22H4z" fill="#000" opacity="0.18"/>${hull({ size }).replace("<svg ", `<svg width="${size * 40}" height="40" `)}</g>`;

        const lines = range(8).map((i) => `M${i * 56} 0V280M0 ${i * 56}H400`).join("");

        return `<rect width="400" height="280" fill="#2f6079"/><path d="${lines}" stroke="#4b7f98" stroke-width="2"/>
            ${ship(36, 52, 5, 0, 1.4)}${ship(292, 118, 3, 90, 1.4)}${ship(68, 220, 2, 0, 1.4)}
            <g fill="none" stroke="${C.ivory}" stroke-width="4"><circle cx="196" cy="140" r="12"/><circle cx="196" cy="252" r="12"/><circle cx="364" cy="28" r="12"/></g>
            <g><circle cx="140" cy="80" r="26" fill="${C.yellow}"/><path d="M140 44l9 20 20-9-9 20 20 9-20 7 8 21-20-10-8 20-8-20-21 9 9-20-20-8 20-8-9-20 20 9z" fill="${C.red}"/><circle cx="140" cy="82" r="11" fill="${C.yellow}"/></g>`;
    },

    connect4() {
        const discs = ["..r.y..", ".yyr...", "ryryr..", "yrryy.r"];

        const holes = range(4).flatMap((row) =>
            range(7).map((col) => {
                const x = col * 66 + 2;
                const y = row * 66 + 46;
                const kind = discs[row][col];

                if (kind === ".") return `<circle cx="${x}" cy="${y}" r="26" fill="#1f1c18"/>`;

                const [colour, dark] = kind === "r" ? [C.red, C.redDark] : [C.yellow, C.yellowDark];

                return `<circle cx="${x}" cy="${y}" r="26" fill="${colour}"/>${kind === "r" ? `<circle cx="${x}" cy="${y}" r="16" fill="none" stroke="${dark}" stroke-width="4"/>` : `<circle cx="${x}" cy="${y}" r="8" fill="${dark}"/>`}`;
            }),
        );

        return `<rect width="400" height="280" fill="#1f1c18"/><rect y="6" width="400" height="280" fill="#3b6ca8"/>
            <g fill="none" stroke="#315b8f" stroke-width="5">${range(4).flatMap((row) => range(7).map((col) => `<circle cx="${col * 66 + 2}" cy="${row * 66 + 46}" r="28"/>`)).join("")}</g>${holes.join("")}`;
    },

    checkers() {
        const squares = range(4).flatMap((row) => range(6).map((col) => ((row + col) % 2 ? `<path d="M${col * 90 - 70} ${row * 90 - 40}h90v90h-90z"/>` : "")));

        const piece = (x, y, colour, dark, king) => `<g transform="translate(${x} ${y})">
            <ellipse cx="6" cy="14" rx="46" ry="44" fill="#000" opacity="0.25"/><circle cy="8" r="42" fill="${dark}"/><circle r="42" fill="${colour}"/>
            <circle r="31" fill="none" stroke="${dark}" stroke-width="4"/>
            ${king ? `<path d="M-20-10l10 9 10-17 10 17 10-9-4 25h-32z" fill="${C.ivory}"/>` : ""}</g>`;

        return `<rect width="400" height="280" fill="#d9c19a"/><g fill="#7c5a40">${squares.join("")}</g>
            ${piece(65, 185, C.red, C.redDark)}${piece(155, 95, C.ivory, C.ivoryDark)}${piece(245, 185, C.ivory, C.ivoryDark)}${piece(335, 95, C.red, C.redDark, true)}${piece(335, 275, C.red, C.redDark)}`;
    },

    reversi() {
        const lines = range(6).map((i) => `M${i * 90 - 25} 0V280M0 ${i * 90 + 5}H400`).join("");

        const disc = (col, row, light) => {
            const x = col * 90 + 20;
            const y = row * 90 + 50;

            return `<circle cx="${x + 3}" cy="${y + 7}" r="36" fill="#000" opacity="0.25"/><circle cx="${x}" cy="${y + 4}" r="36" fill="${light ? C.ivoryDark : "#0f0e0c"}"/><circle cx="${x}" cy="${y}" r="36" fill="${light ? C.ivory : "#2b2824"}"/>`;
        };

        // one of them is just turning over
        const turning = `<g transform="translate(200 140) rotate(-24)"><ellipse cx="4" cy="26" rx="38" ry="10" fill="#000" opacity="0.2"/><ellipse cy="7" rx="37" ry="15" fill="#2b2824"/><ellipse rx="37" ry="15" fill="${C.ivory}"/></g>`;

        return `<rect width="400" height="280" fill="#3b7d63"/><path d="${lines}" stroke="#2c6650" stroke-width="4"/>
            ${disc(0, 1, false)}${disc(1, 1, true)}${turning}${disc(3, 1, true)}${disc(4, 1, false)}${disc(1, 0, true)}${disc(2, 0, false)}${disc(3, 2, false)}${disc(2, 2, true)}`;
    },

    dotsboxes() {
        const at = (col, row) => [col * 80 + 40, row * 80 + 20];

        const box = (col, row, colour, letter) => {
            const [x, y] = at(col, row);

            return `<rect x="${x + 8}" y="${y + 8}" width="64" height="64" rx="4" fill="${colour}"/><text ${FONT} font-size="44" text-anchor="middle" x="${x + 40}" y="${y + 56}" fill="${C.ivory}">${letter}</text>`;
        };

        const line = (col, row, vertical, colour) => {
            const [x, y] = at(col, row);

            return `<path d="M${x} ${y}${vertical ? "v80" : "h80"}" stroke="${colour}" stroke-width="9" stroke-linecap="round"/>`;
        };

        return `<rect width="400" height="280" fill="${C.ivory}"/>
            ${box(0, 0, C.blue, "M")}${box(1, 0, C.red, "K")}${box(1, 1, C.red, "K")}
            ${line(0, 0, false, C.red)}${line(1, 0, false, C.blue)}${line(0, 1, false, C.blue)}${line(1, 1, false, C.red)}${line(1, 2, false, C.red)}
            ${line(0, 0, true, C.blue)}${line(1, 0, true, C.red)}${line(2, 0, true, C.red)}${line(1, 1, true, C.blue)}${line(2, 1, true, C.red)}${line(2, 2, false, C.blue)}${line(3, 0, true, C.red)}${line(0, 2, true, C.blue)}
            <g fill="${C.ink}">${range(4).flatMap((row) => range(5).map((col) => `<circle cx="${at(col, row)[0]}" cy="${at(col, row)[1]}" r="9"/>`)).join("")}</g>
            <g transform="translate(284 184) rotate(-38)"><path d="M4 8H190V32H34z" fill="#000" opacity="0.15"/><path d="M0 0L34-13V13Z" fill="#e2c698"/><path d="M0 0L12-4.600V4.600Z" fill="${C.ink}"/><rect x="34" y="-13" width="150" height="26" fill="${C.yellow}"/><rect x="34" y="4" width="150" height="9" fill="${C.yellowDark}"/></g>`;
    },
};

for (const [id, draw] of Object.entries(covers)) {
    const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 400 280">${draw()}</svg>\n`.replace(/\s*\n\s*/g, "\n");

    writeFileSync(new URL(`../games/${id}/web/cover.svg`, import.meta.url), svg);
}
