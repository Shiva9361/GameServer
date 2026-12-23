import { GameShell } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { Board, NAMES } from "./renderer.js";

export class GameView extends GameShell {
    reasons = { discs: "Neither side can move, most discs wins", draw: "The same number of discs each" };

    setup(stage) {
        this.board = new Board(stage, (at) => this.send("place", at));
    }

    draw(view) {
        this.board.render(view);
    }

    marker(player) {
        return h("span", { class: `rv-marker rv-marker--${NAMES[player.seat]}` });
    }

    stat(player) {
        return player.discs;
    }

    status(view) {
        if (view.passed === this.me) return `You have no move, ${view.currentTurn} goes again`;

        if (view.passed) return `${view.passed} has no move, go again`;

        return this.myTurn(view) ? `Your turn, you play ${NAMES[this.seat(view)]}` : this.waiting(view);
    }
}
