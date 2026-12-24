import { COLOURS, GameShell, dot } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { Table, domino } from "./renderer.js";

export class GameView extends GameShell {
    reasons = { points: "The most valuable realm" };

    setup(stage) {
        this.dir = 0;
        this.ghost = null;

        this.table = new Table(stage, {
            onSlot: (slot) => this.send("pick", { slot }),
            onCell: (row, col) => this.pickCell(row, col),
        });
    }

    draw(view) {
        this.ghost = null;

        const moves = view.legalMoves ?? [];

        // start with a direction that works, but keep the one of the player when it does
        if (moves.length && !moves.some((move) => move.dir === this.dir)) this.dir = moves[0].dir;

        this.show();
    }

    show() {
        const places = (this.view.legalMoves ?? []).filter((move) => move.dir === this.dir);

        this.table.render(this.view, { seat: this.seat(), places, ghost: this.ghost, dir: this.dir, piece: this.myTurn() && this.view.step === "place" ? this.current() : null, canPick: this.myTurn() && this.view.step === "pick" });

        // every time, because drawing again stops a scroll that is still on its way
        if (this.myTurn()) this.table.show(this.view.step);
    }

    refresh() {
        this.show();

        this.renderPanel();
    }

    // the domino that is played now
    current() {
        return this.view.line.find((slot) => !slot.done && slot.seat === this.seat())?.domino;
    }

    pickCell(row, col) {
        const same = this.ghost?.row === row && this.ghost?.col === col;

        if (same) {
            this.send("place", { row, col, dir: this.dir });

            return;
        }

        this.ghost = { row, col };

        this.refresh();
    }

    turn() {
        const can = (dir) => this.view.legalMoves.some((move) => move.dir === dir);

        do this.dir = (this.dir + 1) % 4;
        while (!can(this.dir));

        // around the first half when that is possible
        if (this.ghost && !this.view.legalMoves.some((move) => move.dir === this.dir && move.row === this.ghost.row && move.col === this.ghost.col)) this.ghost = null;

        this.refresh();
    }

    marker(player) {
        return dot(COLOURS[player.seat]);
    }

    stat(player) {
        return player.score.points;
    }

    status(view) {
        if (!this.myTurn(view)) return view.step === "place" ? `${view.currentTurn} places a domino` : `${view.currentTurn} picks a domino`;

        if (view.mustDiscard) return "This domino does not fit anywhere";

        if (view.step === "pick") return "Pick your next domino";

        return this.ghost ? "Tap it again to place it" : "Your turn, place your domino";
    }

    controls(view) {
        if (view.gameOver) return [];

        if (!this.myTurn(view)) return [];

        if (view.mustDiscard) return [h("button", { id: "discard", class: "btn btn--primary btn--wide", onclick: () => this.send("discard") }, "Discard it")];

        if (view.step === "pick") return [h("p", { class: "hint" }, view.rounds || view.next.length ? "The lower the number, the earlier you go next round" : "")];

        return [
            h("div", { class: "rl-held" }, domino(this.current(), this.dir), h("p", { class: "hint" }, "One half has to touch the castle or the same land")),
            h(
                "div",
                { class: "btn-row" },
                h("button", { id: "turn", class: "btn", disabled: new Set(view.legalMoves.map((move) => move.dir)).size < 2, onclick: () => this.turn() }, "Turn"),
                h("button", { id: "place", class: "btn btn--primary", disabled: !this.ghost, onclick: () => this.send("place", { ...this.ghost, dir: this.dir }) }, "Place"),
            ),
        ];
    }
}
