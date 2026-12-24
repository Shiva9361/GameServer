import { GameShell } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { Board, SIDES } from "./renderer.js";

export class GameView extends GameShell {
    reasons = { master: "The master was captured", temple: "The master reached the other temple", draw: "A hundred moves without a capture" };

    setup(stage) {
        this.stage = stage;

        this.card = null;
        this.from = null;
        this.choices = null; // moves with the same squares and different cards
    }

    draw(view) {
        this.board ??= new Board(this.stage, this.seat(view), {
            onSquare: (row, col) => this.pickSquare(row, col),
            onCard: (id) => this.pickCard(id),
        });

        this.card = this.from = this.choices = null;

        this.show();
    }

    show() {
        const moves = (this.view.legalMoves ?? []).filter((move) => this.card === null || move.card === this.card);

        this.board.render(this.view, { moves, card: this.card, from: this.from, choices: this.choices, canPick: this.myTurn() });
    }

    refresh() {
        this.show();

        this.renderPanel();
    }

    pickCard(id) {
        if (!this.myTurn()) return;

        if (this.view.mustPass) {
            this.send("pass", { card: id });

            return;
        }

        const choice = this.choices?.find((move) => move.card === id);

        if (choice) {
            this.send("move", choice);

            return;
        }

        this.choices = null;
        this.card = this.card === id ? null : id;

        // keep the piece when it can go somewhere with this card
        if (this.from && !this.view.legalMoves.some((move) => move.card === id && move.from.row === this.from.row && move.from.col === this.from.col)) this.from = null;

        this.refresh();
    }

    pickSquare(row, col) {
        if (!this.view.legalMoves) return;

        const moves = this.view.legalMoves.filter((move) => this.card === null || move.card === this.card);

        const here = (square) => square.row === row && square.col === col;

        if (this.from) {
            const options = moves.filter((move) => here(move.to) && move.from.row === this.from.row && move.from.col === this.from.col);

            if (options.length === 1) {
                this.send("move", options[0]);

                return;
            }

            if (options.length > 1) {
                this.choices = options;

                this.refresh();

                return;
            }
        }

        this.choices = null;
        this.from = moves.some((move) => here(move.from)) && !(this.from && here(this.from)) ? { row, col } : null;

        this.refresh();
    }

    marker(player) {
        return h("span", { class: `dot dot--${SIDES[player.seat]}` });
    }

    stat(player) {
        return `${player.pieces} pieces`;
    }

    status(view) {
        if (!this.myTurn(view)) return this.waiting(view);

        if (view.mustPass) return "You can not move, pick a card to give away";

        if (this.choices) return "Both cards go there, which one?";

        return this.from ? "Pick where it goes" : "Your turn, pick a piece";
    }

    controls(view) {
        if (view.gameOver) return [];

        return [h("p", { class: "hint" }, "Capture the master, or walk yours into the other temple. The card you use goes to the other side")];
    }
}
