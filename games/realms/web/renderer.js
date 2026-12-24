// renderer.js

import { COLOURS } from "../../../game-shell.js";
import { calm, h } from "../../../dom.js";

export const LANDS = ["", "field", "forest", "lake", "meadow", "marsh", "mine", "castle"];

// the second half of a domino is to the right of, below, left of or above the first one
export const STEPS = [[0, 1], [1, 0], [0, -1], [-1, 0]];

const ART = {
    field: `<rect width="40" height="40" fill="#e0b448"/><g stroke="#b98a24" stroke-width="2.500" stroke-linecap="round"><path d="M8 34V14M16 36V10M24 34V14M32 36V10"/><path d="M4 18l4 4 4-4M12 14l4 4 4-4M20 18l4 4 4-4M28 14l4 4 4-4" fill="none"/></g>`,
    forest: `<rect width="40" height="40" fill="#3f7148"/><g fill="#295034"><path d="M11 5l9 15H2zM29 3l10 17H19z"/><path d="M20 17l11 19H9z" fill="#1f3f29"/></g>`,
    lake: `<rect width="40" height="40" fill="#4a82b8"/><g fill="none" stroke="#a5c8e6" stroke-width="2.500" stroke-linecap="round"><path d="M4 12c4-4 8 4 12 0s8 4 12 0M12 22c4-4 8 4 12 0s8 4 12 0M4 32c4-4 8 4 12 0s8 4 12 0"/></g>`,
    meadow: `<rect width="40" height="40" fill="#8dbb58"/><g stroke="#5f8a34" stroke-width="2" stroke-linecap="round"><path d="M6 32l3-7M11 33l-1-8M27 17l3-7M33 18l-2-8"/></g><g fill="#f7efd9"><circle cx="13" cy="12" r="3"/><circle cx="27" cy="29" r="3"/></g><g fill="#e0b04c"><circle cx="13" cy="12" r="1.200"/><circle cx="27" cy="29" r="1.200"/></g>`,
    marsh: `<rect width="40" height="40" fill="#8b7f61"/><ellipse cx="20" cy="29" rx="16" ry="6" fill="#5f6b55"/><g stroke="#4a4030" stroke-width="2" stroke-linecap="round"><path d="M12 28V10M20 30V14M28 28V9"/></g><g fill="#5b3c22"><rect x="10" y="7" width="4" height="9" rx="2"/><rect x="18" y="11" width="4" height="9" rx="2"/><rect x="26" y="6" width="4" height="9" rx="2"/></g>`,
    mine: `<rect width="40" height="40" fill="#4c4742"/><path d="M3 36L15 9l10 12 5-7 8 22z" fill="#2f2b27"/><path d="M14 36v-9c0-6 12-6 12 0v9z" fill="#14120f"/><path d="M31 27l3 3-3 3-3-3z" fill="#e0b04c"/>`,
    castle: `<rect width="40" height="40" fill="#cbbd9f"/><path d="M7 35V13h5v4h4v-4h8v4h4v-4h5v22z" fill="#8b7d66"/><path d="M16 35v-8c0-5 8-5 8 0v8z" fill="#3a332a"/><path d="M20 13V4l8 3-8 3" fill="var(--flag, #cf4f3c)" stroke="#3a332a" stroke-width="1.500"/>`,
};

const crown = (x) => `<path transform="translate(${x} 2)" d="M0 9V1l3 3 2.500-4L8 4l3-3v8z" fill="#ffdf85" stroke="#3a2b0c" stroke-width="1"/>`;

export const land = ({ land: kind, crowns }) => `<svg viewBox="0 0 40 40" aria-hidden="true">${ART[LANDS[kind]]}${Array.from({ length: crowns }, (_, i) => crown(1 + i * 13)).join("")}</svg>`;

const words = ({ land: kind, crowns }) => `${LANDS[kind]}${crowns ? ` with ${crowns} ${crowns > 1 ? "crowns" : "crown"}` : ""}`;

export function domino(halves, dir = 0) {
    const order = dir > 1 ? [halves[1], halves[0]] : halves;

    return h("span", { class: `rl-domino${dir % 2 ? " rl-domino--tall" : ""}`, role: "img", "aria-label": `${words(halves[0])} and ${words(halves[1])}` }, order.map((half) => h("span", { class: "rl-half", html: land(half) })));
}

export class Table {
    constructor(stage, handlers) {
        Object.assign(this, handlers);

        this.lines = h("div", { class: "rl-lines" });
        this.mine = h("div", { class: "rl-mine" });
        this.others = h("div", { class: "rl-others" });

        stage.append(h("div", { class: "rl" }, this.mine, h("div", { class: "rl-side" }, this.lines, this.others)));
    }

    // on a phone the realm and the dominoes to pick from are not both in sight
    show(part) {
        const target = part === "pick" ? this.lines : this.mine;

        target.scrollIntoView({ block: "nearest", behavior: calm() ? "auto" : "smooth" });
    }

    render(view, { seat, places, ghost, dir, piece, canPick }) {
        const line = (title, slots, pickable) =>
            slots.some((slot) => slot.domino) &&
            h(
                "section",
                { class: "rl-line" },
                h("h2", { class: "rl-line__title" }, title),
                slots.map((slot, i) => {
                    const owner = view.players[slot.seat];

                    const can = pickable && canPick && !owner;

                    return h(
                        pickable ? "button" : "div",
                        { class: `rl-slot${slot.done ? " rl-slot--done" : ""}${can ? " rl-slot--can" : ""}`, disabled: pickable && !can, onclick: pickable ? () => this.onSlot(i) : null },
                        h("span", { class: "rl-slot__number" }, slot.number),
                        domino(slot.domino),
                        h("span", { class: `rl-king${owner ? ` rl-king--${COLOURS[slot.seat]}` : ""}`, "aria-label": owner ? owner.nickname : "Free" }, owner ? [...owner.nickname][0].toUpperCase() : ""),
                    );
                }),
            );

        this.lines.replaceChildren(...[line("This round", view.line, false), line("Next round", view.next, true)].filter(Boolean));

        this.mine.replaceChildren(this.realm(view.players[seat], { places, ghost, dir, piece, last: view.last }));

        this.others.replaceChildren(
            ...view.players
                .filter((player) => player.seat !== seat)
                .map((player) =>
                    h("section", { class: `rl-other${player.left ? " rl-other--left" : ""}` }, h("h2", { class: "rl-line__title" }, player.nickname), this.realm(player, { places: [], last: view.last, small: true })),
                ),
        );
    }

    realm(player, { places, ghost, dir = 0, piece, last, small }) {
        // no more than five across, so what is out of reach is not shown
        const used = [];

        player.grid.forEach((row, r) => row.forEach((half, c) => half.land && used.push([r, c])));

        const range = (axis) => {
            const values = used.map((at) => at[axis]);

            const [low, high] = [Math.min(...values), Math.max(...values)];

            return small ? [Math.min(low, Math.max(0, high - 4)), Math.max(high, Math.min(8, low + 4))] : [high - 4, low + 4];
        };

        let [[top, bottom], [left, right]] = [range(0), range(1)];

        if (small) {
            bottom = top + 4;
            right = left + 4;
        }

        const covered = new Map();

        if (ghost && piece) {
            covered.set(`${ghost.row}:${ghost.col}`, piece[0]);
            covered.set(`${ghost.row + STEPS[dir][0]}:${ghost.col + STEPS[dir][1]}`, piece[1]);
        }

        const isLast = (r, c) => {
            if (last?.seat !== player.seat) return false;

            const { row, col, dir: d } = last.place;

            return (r === row && c === col) || (r === row + STEPS[d][0] && c === col + STEPS[d][1]);
        };

        const cells = [];

        for (let r = top; r <= bottom; r++) {
            for (let c = left; c <= right; c++) {
                const half = player.grid[r]?.[c];

                const over = covered.get(`${r}:${c}`);

                const can = places.some((place) => place.row === r && place.col === c);

                const shown = over ?? (half?.land ? half : null);

                cells.push(
                    h(small ? "span" : "button", {
                        class: `cell rl-cell${can ? " cell--can" : ""}${over ? " rl-cell--ghost" : ""}${isLast(r, c) ? " rl-cell--last" : ""}`,
                        disabled: !small && !can,
                        "data-at": `${r}:${c}`,
                        "aria-label": small ? null : `Row ${r - top + 1}, column ${c - left + 1}${shown ? `, ${words(shown)}` : ""}`,
                        onclick: can ? () => this.onCell(r, c) : null,
                        html: shown ? land(shown) : "",
                    }),
                );
            }
        }

        return h("div", { class: `squares rl-realm${small ? " rl-realm--small" : ""}`, "aria-label": `Realm of ${player.nickname}`, style: { "--rows": bottom - top + 1, "--cols": right - left + 1, "--flag": `var(--${COLOURS[player.seat]})` } }, cells);
    }
}
