// renderer.js

import { calm, h } from "../../../dom.js";

export const NAMES = ["blue", "yellow", "red", "dark", "green"];

const FLOOR = [-1, -1, -2, -2, -2, -3, -3];

// every colour has its own pattern too
export const ART = [
    `<path d="M20 5L35 20 20 35 5 20z" fill="none" stroke="#dfeaf5" stroke-width="3"/><circle cx="20" cy="20" r="5" fill="#dfeaf5"/>`,
    `<path d="M20 6l4 10 10 4-10 4-4 10-4-10-10-4 10-4z" fill="#fff3d0"/>`,
    `<path d="M5 14c8 0 8 12 15 12s7-12 15-12M5 26c8 0 8-12 15-12s7 12 15 12" fill="none" stroke="#ffe3da" stroke-width="3"/>`,
    `<g fill="none" stroke="#c9bfae" stroke-width="3"><circle cx="20" cy="20" r="13"/><circle cx="20" cy="20" r="5"/></g>`,
    `<path d="M20 7c10 5 10 21 0 26-10-5-10-21 0-26zM7 20h26" fill="none" stroke="#dcf0df" stroke-width="3"/>`,
];

const face = (color) => `<svg viewBox="0 0 40 40" aria-hidden="true">${ART[color]}</svg>`;

const tile = (color, extra = "") => h("span", { class: `tw-tile tw-tile--${NAMES[color]} ${extra}`, html: face(color) });

const marker = () => h("span", { class: "tw-tile tw-tile--marker" }, "1");

export class Workshop {
    constructor(stage, { onTile, onLine }) {
        this.onTile = onTile;
        this.onLine = onLine;

        this.market = h("div", { class: "tw-market" });
        this.mats = h("div", { class: "tw-mats" });

        stage.append(h("div", { class: "tw" }, this.market, this.mats));
    }

    show(part) {
        const target = part === "mats" ? this.mats.firstElementChild : this.market;

        target?.scrollIntoView({ block: "nearest", behavior: calm() ? "auto" : "smooth" });
    }

    render(view, seat, selected) {
        const canPick = !!view.legalLines;

        const source = (tiles, index) => {
            const label = index < 0 ? "the middle" : `plate ${index + 1}`;

            return [...tiles].sort().map((color) =>
                h(
                    "button",
                    {
                        class: `tw-pick${selected?.source === index && selected.color === color ? " tw-pick--on" : ""}`,
                        disabled: !canPick,
                        "aria-label": `${NAMES[color]} from ${label}`,
                        onclick: () => this.onTile(index, color),
                    },
                    tile(color),
                ),
            );
        };

        this.market.replaceChildren(
            h("div", { class: "tw-plates", style: { "--count": view.factories.length } }, view.factories.map((tiles, i) => h("div", { class: `tw-plate${tiles.length ? "" : " tw-plate--empty"}` }, source(tiles, i)))),
            h("div", { class: "tw-centre", "aria-label": "Middle" }, view.marker && marker(), source(view.centre, -1), !view.marker && !view.centre.length && h("span", { class: "tw-centre__empty" }, "Nothing left in the middle")),
        );

        const lines = selected ? view.legalLines?.[selected.color] ?? [] : [];

        const others = view.players.filter((player) => player.seat !== seat);

        this.mats.replaceChildren(
            this.mat(view.players[seat], { lines, floor: !!selected, big: true }),
            h("div", { class: "tw-others" }, others.map((player) => this.mat(player, { lines: [], floor: false }))),
        );
    }

    mat(player, { lines, floor, big = false }) {
        const rows = player.lines.map((line, row) => {
            const can = lines.includes(row);

            const places = Array.from({ length: row + 1 }, (_, i) => (i < line.count ? tile(line.color) : h("span", { class: "tw-hole" })));

            return h(
                "div",
                { class: "tw-row" },
                h(
                    big ? "button" : "div",
                    { class: `tw-line${can ? " tw-line--can" : ""}`, disabled: big && !can, "aria-label": `Line ${row + 1}, ${line.count} of ${row + 1}`, onclick: big ? () => this.onLine(row) : null },
                    places.reverse(),
                ),
                h(
                    "div",
                    { class: "tw-wall" },
                    player.wall[row].map((on, col) => tile((col - row + 5) % 5, on ? "" : "tw-tile--ghost")),
                ),
            );
        });

        const fallen = FLOOR.map((points, i) => {
            const color = player.floor[i];

            return h("span", { class: "tw-fall" }, h("span", { class: "tw-fall__points" }, points), color === undefined ? h("span", { class: "tw-hole" }) : color < 0 ? marker() : tile(color));
        });

        return h(
            "section",
            { class: `tw-mat${big ? " tw-mat--big" : ""}${player.isCurrent ? " tw-mat--current" : ""}${player.left ? " tw-mat--left" : ""}`, "aria-label": `Wall of ${player.nickname}` },
            h("header", { class: "tw-mat__head" }, h("span", { class: "tw-mat__name" }, player.nickname), h("span", {}, `${player.score}`)),
            rows,
            h(big ? "button" : "div", { class: `tw-floor${floor ? " tw-floor--can" : ""}`, disabled: big && !floor, "aria-label": "Floor", onclick: big ? () => this.onLine(-1) : null }, fallen),
        );
    }
}
