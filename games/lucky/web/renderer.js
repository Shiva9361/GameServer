// renderer.js

import { h } from "../../../dom.js";

const STATUS = { stayed: "Stayed", frozen: "Frozen", bust: "Bust", seven: "Seven", left: "Left" };

const ACTION_ART = {
    freeze: `<path d="M20 6v28M8 13l24 14M32 13L8 27" stroke="currentColor" stroke-width="3" stroke-linecap="round"/>`,
    flip3: `<g fill="none" stroke="currentColor" stroke-width="3" stroke-linejoin="round"><rect x="7" y="12" width="13" height="19" rx="3"/><path d="M15 8h11v19M21 4h11v19"/></g>`,
    chance: `<path d="M20 33C8 24 6 18 6 14a7 7 0 0 1 14-2 7 7 0 0 1 14 2c0 4-2 10-14 19z" fill="currentColor"/>`,
};

const NAMES = { freeze: "Freeze", flip3: "Flip three", chance: "Second chance" };

// the colour goes around with the number, so that a pair can be found quickly
export function card(value, isNew = false) {
    const kind = NAMES[value] ? value : /^\d+$/.test(value) ? "number" : "extra";

    return h(
        "li",
        {
            class: `lk-card lk-card--${kind}${isNew ? " lk-card--new" : ""}`,
            "aria-label": NAMES[value] ?? value,
            style: kind === "number" ? { "--hue": `var(--lk-${Number(value) % 6})` } : {},
        },
        NAMES[value] ? h("span", { class: "lk-card__art", html: `<svg viewBox="0 0 40 40" aria-hidden="true">${ACTION_ART[value]}</svg>` }) : value.replace("x", "×"),
    );
}

export class Table {
    constructor(stage) {
        this.element = h("div", { class: "lk-table" });

        stage.append(this.element);
    }

    render(view, previous, me) {
        // the own cards first, the others in the order they play
        const mine = Math.max(0, view.players.findIndex((player) => player.nickname === me));

        const order = view.players.map((_, i) => view.players[(mine + i) % view.players.length]);

        this.element.replaceChildren(
            ...order.map((player) => {
                const before = previous?.round === view.round ? previous.players[player.seat] : null;

                const isNew = (list, i) => !!previous && i >= (before?.[list].length ?? 0);

                const cards = [
                    ...player.numbers.map((value, i) => card(value, isNew("numbers", i))),
                    ...player.extras.map((value, i) => card(value, isNew("extras", i))),
                    ...(player.chance ? [card("chance", !!previous && !before?.chance)] : []),
                ];

                const done = STATUS[player.status];

                const scored = view.phase === "scored" || view.gameOver;

                return h(
                    "section",
                    {
                        class: `lk-row${player.isCurrent ? " lk-row--current" : ""}${player.nickname === me ? " lk-row--mine" : ""} lk-row--${player.status}`,
                        "aria-label": `Cards of ${player.nickname}`,
                    },
                    h(
                        "header",
                        { class: "lk-row__head" },
                        h("span", { class: "lk-row__name" }, player.nickname === me ? "You" : player.nickname),
                        done && h("span", { class: "lk-row__status" }, done),
                        h("span", { class: "lk-row__points" }, scored ? `+${player.gained}` : player.status === "bust" ? "0" : player.points),
                    ),
                    h("ul", { class: "lk-cards" }, cards.length ? cards : h("li", { class: "lk-empty" }, "No cards yet")),
                    // seven places, that is what everybody is after
                    h(
                        "div",
                        { class: "lk-seven", role: "img", "aria-label": `${Math.min(7, new Set(player.numbers).size)} of 7 numbers` },
                        Array.from({ length: 7 }, (_, i) => h("span", { class: i < new Set(player.numbers).size ? "lk-seven__on" : "" })),
                    ),
                );
            }),
        );
    }
}
