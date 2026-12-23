import { COLOURS, GameShell, dot } from "../../../game-shell.js";
import { Board } from "./renderer.js";

export class GameView extends GameShell {
    reasons = { boxes: "Most boxes closed", draw: "A tie for the most boxes" };

    setup(stage) {
        this.board = new Board(stage, (line) => this.send("draw", line));
    }

    draw(view) {
        this.board.render(view);
    }

    marker(player) {
        return dot(COLOURS[player.seat]);
    }

    stat(player) {
        return player.score;
    }

    status(view) {
        return this.myTurn(view) ? "Your turn, draw a line" : this.waiting(view);
    }
}
