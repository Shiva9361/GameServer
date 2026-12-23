import { GameShell } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { Table } from "./renderer.js";

export class GameView extends GameShell {
    setup(stage) {
        this.table = new Table(stage, {
            play: (card, color) => this.send("play", { card, color }),
            draw: () => this.send("draw"),
        });
    }

    draw(view, previous) {
        this.table.render(view, previous, this.myTurn(view));
    }

    dispose() {
        this.table.destroy();
    }

    stat(player) {
        if (player.left) return "";

        return player.cardCount === 1 ? "Uno, 1 card" : `${player.cardCount} cards`;
    }

    resultReason(view) {
        return view.players.filter((player) => !player.left).length === 1 ? "Everybody else left" : "Played their last card";
    }

    status(view) {
        if (!this.myTurn(view)) return this.waiting(view);

        if (view.canPass) return "Play the card you drew or keep it";

        return view.playable?.length ? "Your turn, play a card" : "Nothing fits, draw a card";
    }

    controls(view) {
        if (view.gameOver) return [];

        const note = h("p", { class: "uno-note" }, view.lastEvent ?? "");

        // one place for both, so that the button does not jump around
        const button = view.canPass
            ? h("button", { id: "pass", class: "btn btn--wide", onclick: () => this.send("pass") }, "Keep the card")
            : h("button", { id: "draw", class: "btn btn--wide", disabled: !this.myTurn(view), onclick: () => this.send("draw") }, "Draw a card");

        return [note, button];
    }
}
