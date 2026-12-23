import { COLOURS, GameShell, dot } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { Board } from "./renderer.js";

export class GameView extends GameShell {
    reasons = { finish: "First to reach 100" };

    setup(stage) {
        this.stage = stage;
    }

    draw(view, previous) {
        this.board ??= new Board(this.stage, view);

        this.board.render(view, previous);
    }

    dispose() {
        this.board?.destroy();
    }

    marker(player) {
        return dot(COLOURS[player.seat]);
    }

    stat(player) {
        return player.position || "Start";
    }

    status(view) {
        return this.myTurn(view) ? "Your turn, roll the dice" : `${view.currentTurn} is about to roll`;
    }

    note({ lastRoll, players }) {
        if (!lastRoll) return "";

        const who = players[lastRoll.seat].nickname === this.me ? "You" : players[lastRoll.seat].nickname;

        const rolled = `${who} rolled ${lastRoll.dice}`;

        if (lastRoll.landed === lastRoll.from) return `${rolled}, too much to land on 100`;

        if (lastRoll.to > lastRoll.landed) return `${rolled} and climbed to ${lastRoll.to}`;

        if (lastRoll.to < lastRoll.landed) return `${rolled} and slid down to ${lastRoll.to}`;

        return `${rolled}, now on ${lastRoll.to}`;
    }

    controls(view) {
        const dice = view.lastRoll?.dice;

        const row = h(
            "div",
            { class: "dice-row" },
            // the same dice as ludo
            h("img", { class: "dice", src: `games/ludo/web/art/dice-${dice ?? "blank"}.svg`, alt: dice ? `Last roll ${dice}` : "Not rolled yet", width: 56, height: 56 }),
            h("p", { class: "dice-note" }, this.note(view)),
        );

        if (view.gameOver) return [row];

        return [row, h("button", { id: "roll", class: "btn btn--primary btn--wide", disabled: !view.canRoll, onclick: () => this.send("roll") }, "Roll")];
    }
}
