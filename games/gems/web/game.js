import { COLOURS, GameShell, dot } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { GEMS, Market, gem } from "./renderer.js";

export class GameView extends GameShell {
    reasons = { points: "Most points after the last round" };

    setup(stage) {
        this.gems = []; // chosen from the bank
        this.pick = null; // { card } or { level }

        this.market = new Market(stage, {
            onGem: (color) => this.pickGem(color),
            onCard: (card) => this.pickCard({ card }),
            onDeck: (level) => this.pickCard({ level }),
            onReturn: (color) => this.send("return", { color }),
        });
    }

    draw() {
        this.gems = [];
        this.pick = null;

        this.show();
    }

    show() {
        this.market.render(this.view, { seat: this.seat(), gems: this.gems, pick: this.pick, active: this.myTurn() && !this.view.mustReturn });
    }

    refresh() {
        this.show();

        this.renderPanel();
    }

    colours() {
        return this.view.bank.slice(0, 5).filter((n) => n > 0).length;
    }

    complete(gems) {
        if (gems.length === 2 && gems[0] === gems[1]) return true;

        return gems.length > 0 && new Set(gems).size === gems.length && gems.length === Math.min(3, this.colours());
    }

    pickGem(color) {
        this.pick = null;

        const count = this.gems.filter((other) => other === color).length;

        if (count === 1 && this.gems.length === 1 && this.view.bank[color] >= 4) this.gems = [color, color];
        else if (count) this.gems = this.gems.filter((other) => other !== color);
        else if (this.gems.length === 2 && this.gems[0] === this.gems[1]) this.gems = [color];
        else if (this.gems.length < 3) this.gems = [...this.gems, color];

        this.refresh();
    }

    pickCard(pick) {
        const same = this.pick && this.pick.card?.id === pick.card?.id && this.pick.level === pick.level;

        this.gems = [];
        this.pick = same ? null : pick;

        this.refresh();
    }

    marker(player) {
        return dot(COLOURS[player.seat]);
    }

    stat(player) {
        return `${player.points}/15`;
    }

    status(view) {
        if (!this.myTurn(view)) return this.waiting(view);

        if (view.mustReturn) return "Ten gems is the limit, give one back";

        if (this.pick) return this.pick.card ? "Buy it or keep it for later" : "Reserve the top card of this pile";

        return this.gems.length ? "Three different gems, or two of a kind" : "Your turn, pick gems or a card";
    }

    note(view) {
        const { last } = view;

        if (!last) return "";

        const who = view.players[last.seat].nickname === this.me ? "You" : view.players[last.seat].nickname;

        const what = {
            take: () => `took ${last.colors.map((color) => GEMS[color]).join(", ")}`,
            reserve: () => (last.card ? "reserved a card" : "reserved a hidden card"),
            buy: () => `bought a ${GEMS[last.card.color]} card${last.card.points ? ` for ${last.card.points} points` : ""}`,
            pass: () => "passed",
        }[last.kind]();

        return `${who} ${what}${last.patron ? " and impressed a patron" : ""}`;
    }

    controls(view) {
        if (view.gameOver) return [];

        const parts = [h("p", { class: "hint" }, `${this.note(view)}${view.lastRound ? ". This is the last round" : ""}` || "The first to 15 points ends the game")];

        if (!this.myTurn(view)) return parts;

        if (view.mustReturn) return parts;

        if (view.canPass) return [...parts, h("button", { id: "pass", class: "btn btn--wide", onclick: () => this.send("pass") }, "Pass")];

        if (this.pick) {
            const { card, level } = this.pick;

            const reserved = card && view.players[this.seat(view)].reserved.some((mine) => mine.card?.id === card.id);

            parts.push(
                h(
                    "div",
                    { class: "btn-row" },
                    card && h("button", { id: "buy", class: "btn btn--primary", disabled: !view.affordable?.includes(card.id), onclick: () => this.send("buy", { card: card.id }) }, "Buy"),
                    !reserved && h("button", { id: "reserve", class: "btn", disabled: !view.canReserve, onclick: () => this.send("reserve", card ? { card: card.id } : { level }) }, "Reserve"),
                ),
            );

            return parts;
        }

        parts.push(
            h(
                "div",
                { class: "gm-take" },
                h("span", { class: "gm-take__gems" }, this.gems.length ? this.gems.map((color) => gem(color)) : h("span", { class: "hint" }, "No gems picked")),
                h("button", { id: "take", class: "btn btn--primary", disabled: !this.complete(this.gems), onclick: () => this.send("take", { colors: this.gems }) }, "Take"),
            ),
        );

        return parts;
    }
}
