import { GameShell } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { Board, NAMES } from "./renderer.js";

export class GameView extends GameShell {
    reasons = {
        "no-pieces": "Every piece was captured",
        blocked: "There was no move left",
        draw: "80 turns without a capture or a man moving",
    };

    setup(stage) {
        this.stage = stage;
    }

    draw(view) {
        // seat 1 looks at the board from the other side, which is only known now
        this.board ??= new Board(this.stage, this.seat(view) === 1, (from, to) => this.send("move", { from, to }));

        this.board.render(view);
    }

    marker(player) {
        return h("span", { class: `ck-piece ck-piece--${NAMES[player.seat]} ck-piece--marker` });
    }

    stat(player) {
        return player.pieces;
    }

    status(view) {
        if (!this.myTurn(view)) return this.waiting(view);

        if (view.chain) return "Keep jumping with the same piece";

        return view.legalMoves?.[0]?.capture ? "Your turn, you have to capture" : "Your turn";
    }
}
