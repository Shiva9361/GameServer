import { COLOURS, GameShell, dot } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { Workshop } from "./renderer.js";

export class GameView extends GameShell {
    reasons = { points: "Most points after somebody finished a row" };

    setup(stage) {
        this.selected = null;

        this.workshop = new Workshop(stage, {
            onTile: (source, color) => {
                if (!this.myTurn()) return;

                const same = this.selected?.source === source && this.selected?.color === color;

                this.selected = same ? null : { source, color };

                this.refresh();
            },
            onLine: (line) => {
                if (!this.selected) return;

                this.send("take", { ...this.selected, line });
            },
        });
    }

    draw(view, previous) {
        this.selected = null;

        // on a small screen the plates and the wall are not both in sight, show what is needed next
        if (previous && this.myTurn(view) && !this.myTurn(previous)) this.workshop.show("market");

        this.workshop.render(view, this.seat(view), null);
    }

    refresh() {
        this.workshop.render(this.view, this.seat(), this.selected);

        this.renderPanel();

        this.workshop.show(this.selected ? "mats" : "market");
    }

    marker(player) {
        return dot(COLOURS[player.seat]);
    }

    stat(player) {
        return player.score;
    }

    status(view) {
        if (!this.myTurn(view)) return this.waiting(view);

        return this.selected ? "Pick a line for them" : "Your turn, pick tiles of one colour";
    }

    controls(view) {
        const player = view.players[this.seat(view)];

        if (view.gameOver) return [h("p", { class: "hint" }, `Your wall was worth ${player.bonus} extra points`)];

        if (view.round > 1 && !this.selected) {
            const sign = player.gained > 0 ? `+${player.gained}` : player.gained;

            return [h("p", { class: "hint" }, `Round ${view.round}. The last one gave you ${sign} points`)];
        }

        return [h("p", { class: "hint" }, this.selected ? "What does not fit falls on the floor and costs points" : "All of that colour come along, the rest goes to the middle")];
    }
}
