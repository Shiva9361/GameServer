import { GameShell } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { Board, COLOURS } from "./renderer.js";

export class GameView extends GameShell {
    reasons = { connect4: "Four in a row", draw: "The board is full" };

    setup(stage) {
        this.board = new Board(stage, (column) => this.send("drop", { column }));
    }

    draw(view, previous) {
        this.board.render(view, previous, this.seat(view));
    }

    marker(player) {
        return h("span", { class: `c4-disc c4-disc--${COLOURS[player.seat]} c4-disc--marker` });
    }

    status(view) {
        return this.myTurn(view) ? "Your turn, pick a column" : this.waiting(view);
    }
}
