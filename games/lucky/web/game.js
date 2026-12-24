import { GameShell } from "../../../game-shell.js";
import { h, sentence } from "../../../dom.js";
import { Table } from "./renderer.js";

const ACTIONS = {
    freeze: ["Freeze", "That player keeps their points and is out of the round"],
    flip3: ["Flip three", "That player has to take three cards"],
    chance: ["Second chance", "You have one already, somebody else gets this one"],
};

export class GameView extends GameShell {
    reasons = { points: "The most points after somebody reached 200" };

    setup(stage) {
        this.table = new Table(stage);
    }

    draw(view, previous) {
        this.table.render(view, previous, this.me);
    }

    stat(player) {
        return `${player.total}`;
    }

    status(view) {
        const mine = this.myTurn(view);

        if (view.phase === "scored") return mine ? "Round over, deal the next one" : `Round over, ${view.currentTurn} deals`;

        if (view.phase === "target") return mine ? `${ACTIONS[view.action][0]}, who gets it?` : `${view.currentTurn} picks who gets a ${ACTIONS[view.action][0].toLowerCase()}`;

        if (!mine) return this.waiting(view);

        return view.canStay ? "Another card, or keep what you have?" : "Your turn, take a card";
    }

    // the interesting part of what just happened, the cards themselves are on the table
    note(view) {
        const name = (seat) => (view.players[seat].nickname === this.me ? "you" : view.players[seat].nickname);

        const lines = view.events.map((event) => {
            const who = name(event.seat);
            const was = who === "you" ? "were" : "was";

            switch (event.kind) {
                case "bust":
                    return `${who} drew a second ${event.card} and went bust`;
                case "saved":
                    return `a second chance took care of the ${event.card}, ${who} ${was} lucky`;
                case "seven":
                    return `${who} flipped seven different numbers, 15 extra points`;
                case "stay":
                    return `${who} stayed`;
                case "freeze":
                    return `${who} froze ${event.target === event.seat ? (who === "you" ? "yourself" : "themselves") : name(event.target)}`;
                case "flip3":
                    return `${who} made ${event.target === event.seat ? (who === "you" ? "yourself" : "themselves") : name(event.target)} take three cards`;
                case "chance":
                    return `${name(event.target)} got a second chance from ${who}`;
            }

            return "";
        });

        return lines.filter(Boolean).slice(-2).map(sentence).join(". ");
    }

    controls(view) {
        const note = this.note(view);

        const parts = [h("p", { class: "hint lk-note" }, note)];

        if (view.gameOver || !this.myTurn(view)) return parts;

        if (view.phase === "scored") parts.push(h("button", { id: "deal", class: "btn btn--primary btn--wide", onclick: () => this.send("deal") }, "Deal"));
        else if (view.phase === "target") {
            parts.push(
                h("p", { class: "hint" }, ACTIONS[view.action][1]),
                h(
                    "div",
                    { class: "lk-targets" },
                    view.targets.map((seat) =>
                        h("button", { class: "btn lk-target", onclick: () => this.send("target", { seat }) }, view.players[seat].nickname === this.me ? "Yourself" : view.players[seat].nickname),
                    ),
                ),
            );
        } else {
            const points = view.players[this.seat(view)].points;

            parts.push(
                h(
                    "div",
                    { class: "btn-row" },
                    h("button", { id: "hit", class: "btn btn--primary", onclick: () => this.send("hit") }, "Take a card"),
                    h("button", { id: "stay", class: "btn", disabled: !view.canStay, onclick: () => this.send("stay") }, view.canStay ? `Keep ${points}` : "Keep"),
                ),
            );
        }

        return parts;
    }
}
