// renderer.js

import { h } from "../../../dom.js";

export const GEMS = ["white", "blue", "green", "red", "black", "gold"];

// a cut of its own for every gem, so that the colour is not all there is to tell them apart
const CUTS = [
    ["M20 3L37 20 20 37 3 20z", "M20 3L28 20 20 37 12 20z"],
    ["M12 4h16l9 16-9 16H12L3 20z", "M14 12h12l5 8-5 8H14l-5-8z"],
    ["M10 3h20l6 6v22l-6 6H10l-6-6V9z", "M13 10h14v20H13z"],
    ["M20 4c9 0 16 7 16 16s-7 16-16 16S4 29 4 20 11 4 20 4z", "M20 11l8 5v8l-8 5-8-5v-8z"],
    ["M20 3l17 13-7 20H10L3 16z", "M20 12l8 6-3 10H15l-3-10z"],
    ["M20 3l5 11 12 1-9 8 3 12-11-6-11 6 3-12-9-8 12-1z", "M20 12l3 6 6 1-4 4 1 6-6-3-6 3 1-6-4-4 6-1z"],
];

const FILL = ["#f7f1e4", "#3d6fae", "#3d8a55", "#c04434", "#39332c", "#dba536"];
const FACET = ["#d9cdb4", "#6f9bd0", "#6cb181", "#e07c6c", "#6b6257", "#f3cf7a"];
const EDGE = ["#a99a7c", "#264a78", "#25593a", "#7f2a1f", "#14110e", "#93691a"];

export const cut = (color) => `<svg viewBox="0 0 40 40" aria-hidden="true"><path d="${CUTS[color][0]}" fill="${FILL[color]}" stroke="${EDGE[color]}" stroke-width="2" stroke-linejoin="round"/><path d="${CUTS[color][1]}" fill="${FACET[color]}"/></svg>`;

export const gem = (color) => h("span", { class: "gm-gem", role: "img", "aria-label": GEMS[color], html: cut(color) });

// hills, a mine and a workshop: the deeper the level, the more is built
const SCENES = [
    `<path d="M0 70L25 38 45 60 70 28 100 62V100H0z" fill="var(--b)"/><path d="M0 84l30-20 30 16 40-18v38H0z" fill="var(--c)"/>`,
    `<path d="M0 60L50 18l50 42v40H0z" fill="var(--b)"/><path d="M30 100V70c0-12 40-12 40 0v30z" fill="var(--c)"/><path d="M30 72c0-12 40-12 40 0M38 100V68M62 100V68" fill="none" stroke="var(--a)" stroke-width="4"/>`,
    `<path d="M10 100V50l20-14 20 14 20-14 20 14v50z" fill="var(--b)"/><path d="M44 36V14h12v22" fill="var(--b)"/><path d="M20 64h14v14H20zM43 64h14v14H43zM66 64h14v14H66zM0 90h100v10H0z" fill="var(--c)"/>`,
];

const SCENE_COLOURS = [
    ["#efe6d2", "#cdbf9f", "#a89873"],
    ["#8fb0d6", "#4d7cb5", "#2d5587"],
    ["#93c39f", "#4c935f", "#2c6540"],
    ["#e6a192", "#bd5040", "#84301f"],
    ["#9a8f80", "#575046", "#2f2a24"],
];

const scene = ({ color, level }) => {
    const [a, b, c] = SCENE_COLOURS[color];

    return `<svg viewBox="0 0 100 100" preserveAspectRatio="xMidYMax slice" style="--a:${a};--b:${b};--c:${c};background:${a}" aria-hidden="true">${SCENES[level]}</svg>`;
};

const priceText = (cost) =>
    cost
        .map((n, color) => n && `${n} ${GEMS[color]}`)
        .filter(Boolean)
        .join(", ");

const cost = (list, className = "gm-cost") => h("span", { class: className }, list.map((n, color) => !!n && h("span", { class: "gm-cost__one", style: { "--gem": FILL[color], "--edge": EDGE[color], color: color ? "#fff" : "#2a231a" } }, n)));

export class Market {
    constructor(stage, handlers) {
        Object.assign(this, handlers);

        this.element = h("div", { class: "gm" });

        stage.append(this.element);
    }

    card(card, { active, pick, affordable }) {
        if (!card) return h("div", { class: "gm-card gm-card--none" });

        return h(
            "button",
            {
                class: `gm-card${pick?.card?.id === card.id ? " gm-card--on" : ""}${affordable.includes(card.id) ? " gm-card--can" : ""}`,
                disabled: !active,
                "aria-label": `${GEMS[card.color]} card, ${card.points} points, costs ${priceText(card.cost)}`,
                onclick: () => this.onCard(card),
            },
            h("span", { class: "gm-card__scene", html: scene(card) }),
            h("span", { class: "gm-card__head" }, h("span", { class: "gm-card__points" }, card.points || ""), gem(card.color)),
            cost(card.cost),
        );
    }

    render(view, { seat, gems, pick, active }) {
        const state = { active, pick, affordable: view.affordable ?? [] };

        const patrons = h(
            "div",
            { class: "gm-patrons", "aria-label": "Patrons" },
            view.patrons.map((patron) =>
                h("div", { class: "gm-patron", "aria-label": `Patron, 3 points for ${priceText(patron.needs)} cards` }, h("span", { class: "gm-patron__points" }, 3), cost(patron.needs, "gm-cost gm-cost--cards")),
            ),
        );

        const rows = [2, 1, 0].map((level) =>
            h(
                "div",
                { class: "gm-row" },
                h(
                    "button",
                    {
                        class: `gm-deck gm-deck--${level}${pick?.level === level ? " gm-card--on" : ""}`,
                        disabled: !active || !view.canReserve || !view.decks[level],
                        "aria-label": `Pile of level ${level + 1}, ${view.decks[level]} cards`,
                        onclick: () => this.onDeck(level),
                    },
                    h("span", { class: "gm-deck__dots" }, Array.from({ length: level + 1 }, () => h("span"))),
                    h("span", { class: "gm-deck__count" }, view.decks[level]),
                ),
                view.table[level].map((card) => this.card(card, state)),
            ),
        );

        const bank = h(
            "div",
            { class: "gm-bank", "aria-label": "Bank" },
            view.bank.map((count, color) => {
                const taken = gems.filter((other) => other === color).length;

                return h(
                    "button",
                    {
                        class: `gm-pile${taken ? " gm-pile--on" : ""}`,
                        disabled: !active || color === 5 || !count,
                        "aria-label": `${GEMS[color]}, ${count} in the bank${taken ? `, ${taken} picked` : ""}`,
                        onclick: () => this.onGem(color),
                    },
                    gem(color),
                    h("span", { class: "gm-pile__count" }, count - taken),
                );
            }),
        );

        const order = [view.players[seat], ...view.players.filter((player) => player.seat !== seat)];

        this.element.replaceChildren(
            h("div", { class: "gm-table" }, patrons, h("div", { class: "gm-rows" }, rows), bank),
            h("div", { class: "gm-players" }, order.map((player) => this.player(player, player.seat === seat, view, state))),
        );
    }

    player(player, mine, view, state) {
        const giveBack = mine && view.mustReturn;

        const wealth = GEMS.map((name, color) => {
            const cards = color < 5 ? player.cards[color] : 0;

            const inside = [
                color < 5 && h("span", { class: "gm-own__cards", style: { "--gem": FILL[color], color: color ? "#fff" : "#2a231a" } }, cards),
                gem(color),
                h("span", { class: "gm-own__gems" }, player.gems[color]),
            ];

            const label = `${name}: ${player.gems[color]} gems${color < 5 ? `, ${cards} cards` : ""}`;

            return giveBack
                ? h("button", { class: "gm-own gm-own--return", disabled: !player.gems[color], "aria-label": `Give back ${name}`, onclick: () => this.onReturn(color) }, inside)
                : h("span", { class: `gm-own${player.gems[color] + cards ? "" : " gm-own--none"}`, "aria-label": label }, inside);
        });

        const reserved = player.reserved.map(({ level, card }) =>
            card ? (mine ? this.card(card, state) : h("div", { class: "gm-card gm-card--small", "aria-label": `Reserved: ${GEMS[card.color]} card, ${card.points} points` }, h("span", { class: "gm-card__scene", html: scene(card) }), h("span", { class: "gm-card__head" }, h("span", { class: "gm-card__points" }, card.points || ""), gem(card.color)))) : h("div", { class: `gm-deck gm-deck--${level} gm-card--small` }, h("span", { class: "gm-deck__dots" }, Array.from({ length: level + 1 }, () => h("span")))),
        );

        return h(
            "section",
            { class: `gm-player${mine ? " gm-player--mine" : ""}${player.isCurrent ? " gm-player--current" : ""}${player.left ? " gm-player--left" : ""}`, "aria-label": `Gems of ${player.nickname}` },
            h("header", { class: "gm-player__head" }, h("span", { class: "gm-player__name" }, mine ? "You" : player.nickname), h("span", {}, `${player.points} points`)),
            h("div", { class: "gm-wealth" }, wealth),
            reserved.length ? h("div", { class: "gm-reserved" }, reserved) : null,
        );
    }
}
