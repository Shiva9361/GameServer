import { GameShell } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { ASSETS, Board } from "./renderer.js";

const VALUES = { P: 1, N: 3, B: 3, R: 5, Q: 9 };

export class GameView extends GameShell {
    reasons = {
        checkmate: "Checkmate",
        stalemate: "Stalemate, there is no legal move",
        resignation: "By resignation",
        agreement: "Agreed by both players",
        "fifty-move": "Fifty moves without a capture or a pawn move",
        repetition: "The same position three times",
        insufficient: "Not enough pieces left for a checkmate",
    };

    setup(stage) {
        this.stage = stage;

        this.extra = h("ol", { class: "ch-moves", "aria-label": "Moves", tabindex: 0 });

        this.resign = this.armed("Resign", "Really resign", () => this.send("resign"));
    }

    draw(view, previous) {
        this.board ??= new Board(this.stage, view.myColor === "black", (move) => this.send("move", move));

        this.board.render(view, previous);

        this.renderMoves(view.moves);
    }

    renderMoves(moves) {
        const rows = [];

        for (let i = 0; i < moves.length; i += 2) {
            rows.push(h("li", {}, h("span", { class: "ch-moves__number" }, i / 2 + 1), h("span", {}, moves[i]), h("span", {}, moves[i + 1] ?? "")));
        }

        this.extra.replaceChildren(...rows);

        this.extra.scrollTo(this.extra.scrollWidth, this.extra.scrollHeight);
    }

    marker(player) {
        return h("img", { class: "ch-marker", src: `${ASSETS}/piece-${player.color[0]}K.svg`, alt: player.color, width: 28, height: 28 });
    }

    // how far ahead in captured pieces, the usual way to count
    stat(player, view) {
        const worth = (p) => p.captured.reduce((sum, piece) => sum + (VALUES[piece[1]] ?? 0), 0);

        const lead = worth(player) - worth(view.players[1 - player.seat]);

        return lead > 0 ? `+${lead}` : "";
    }

    status(view) {
        if (!this.myTurn(view)) return this.waiting(view);

        return view.inCheck ? "You are in check" : `Your turn, you play ${view.myColor}`;
    }

    controls(view) {
        if (view.gameOver || !view.myColor) return [];

        if (view.drawOfferedBy && view.drawOfferedBy !== this.me) {
            return [
                h("p", {}, `${view.drawOfferedBy} offers a draw`),
                h(
                    "div",
                    { class: "ch-buttons" },
                    h("button", { id: "accept-draw", class: "btn btn--primary", onclick: () => this.send("acceptDraw") }, "Accept"),
                    h("button", { class: "btn", onclick: () => this.send("declineDraw") }, "Decline"),
                ),
            ];
        }

        return [
            h(
                "div",
                { class: "ch-buttons" },
                h("button", { class: "btn", disabled: !!view.drawOfferedBy, onclick: () => this.send("offerDraw") }, view.drawOfferedBy ? "Draw offered" : "Offer draw"),
                this.resign,
            ),
        ];
    }
}
