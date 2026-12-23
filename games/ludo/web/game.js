import { COLOURS, GameShell, dot } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { Board } from "./renderer.js";

const ROLL = 0; // the turn states of the backend
const HOME = 0;

const PLACES = ["1st", "2nd", "3rd"];

export class GameView extends GameShell {
    setup(stage) {
        this.stage = stage;
        this.note = "";
    }

    draw(view, previous) {
        this.board ??= new Board(this.stage, view.players.length, (piece) => this.send("move", { piece }));

        this.note = previous ? this.noteFor(view, previous) : "";

        this.board.render(view, previous, this.seat(view));
    }

    dispose() {
        this.board?.destroy();
    }

    // a roll without a move goes straight to the next player, without a word that looks like a bug
    noteFor(view, previous) {
        if (view.turnState !== ROLL || previous.turnState !== ROLL || view.gameOver) return "";

        if (JSON.stringify(view.players.map((p) => p.pieces)) !== JSON.stringify(previous.players.map((p) => p.pieces))) return "";

        if (!view.dice || previous.currentTurn === view.currentTurn) return "";

        return `${previous.currentTurn === this.me ? "You" : previous.currentTurn} rolled ${view.dice} and could not move`;
    }

    marker(player) {
        return dot(COLOURS[player.seat]);
    }

    stat(player, view) {
        const place = view.finished.indexOf(player.nickname);

        if (place >= 0) return PLACES[place];

        return `${player.finished}/4 home`;
    }

    resultReason(view) {
        return view.finished.length > 1 ? `Then ${view.finished.slice(1).join(", ")}` : "First with all four pieces home";
    }

    status(view) {
        if (!this.myTurn(view)) return view.turnState === ROLL ? `${view.currentTurn} is about to roll` : `${view.currentTurn} picks a piece`;

        if (view.turnState === ROLL) return "Your turn, roll the dice";

        const canEnter = view.dice === 6 && view.players[this.seat(view)].pieces.some((piece) => piece.state === HOME);

        return canEnter ? "Pick a piece to move or bring out" : "Pick a piece to move";
    }

    controls(view) {
        if (view.gameOver) return [];

        const face = view.dice || "blank";

        return [
            h(
                "div",
                { class: "dice-row" },
                h("img", { class: "dice", src: `games/ludo/web/art/dice-${face}.svg`, alt: view.dice ? `Last roll ${view.dice}` : "Not rolled yet", width: 56, height: 56 }),
                h("p", { class: "dice-note" }, this.note),
            ),
            h(
                "button",
                { id: "roll", class: "btn btn--primary btn--wide", disabled: !this.myTurn(view) || view.turnState !== ROLL, onclick: () => this.send("roll") },
                "Roll",
            ),
        ];
    }
}
