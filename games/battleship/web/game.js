import { GameShell } from "../../../game-shell.js";
import { h } from "../../../dom.js";
import { Sea, fits, randomFleet } from "./renderer.js";

const SHIPS = { 5: "carrier", 4: "battleship", 3: "cruiser", 2: "destroyer" };

export class GameView extends GameShell {
    reasons = { sunk: "The whole fleet is at the bottom" };

    setup(stage) {
        this.fleet = null;
        this.selected = 0;

        this.theirs = new Sea("Their waters", (row, col) => {
            if (this.canFire(row, col)) this.send("fire", { row, col });
        });

        this.mine = new Sea("Your waters", (row, col) => this.pickOrMove(row, col));

        this.layout = h("div", { class: "bs" }, this.theirs.element, this.mine.element);

        stage.append(this.layout);
    }

    myself(view = this.view) {
        return view.players[this.seat(view)];
    }

    placing(view = this.view) {
        return view.phase === "placing" && !view.gameOver && !this.myself(view).placed;
    }

    canFire(row, col) {
        return this.view.phase === "firing" && this.myTurn() && this.view.theirs.shots[row][col] === 0;
    }

    wantsMe(view) {
        return this.placing(view) || (view.phase === "firing" && this.myTurn(view));
    }

    draw(view) {
        if (this.placing(view)) this.fleet ??= randomFleet(view.fleetSizes);

        this.layout.classList.toggle("bs--placing", view.phase === "placing" && !view.gameOver);

        const last = view.lastShot;

        const mySeat = this.seat(view);

        this.theirs.render({
            ...view.theirs,
            last: last?.seat === mySeat ? last.at : null,
            can: (row, col) => this.canFire(row, col),
        });

        this.drawMine(view, last && last.seat !== mySeat ? last.at : null);
    }

    drawMine(view, last) {
        if (this.placing(view)) {
            this.mine.render({
                shots: view.mine.shots,
                ships: this.fleet,
                sunk: [],
                selected: this.selected,
                can: () => true,
            });
        } else {
            this.mine.render({ ...view.mine, last, can: () => false });
        }
    }

    // while placing: a click on a ship picks it, on the picked one turns it, anywhere else moves the picked one there
    pickOrMove(row, col) {
        if (!this.placing()) return;

        const hit = this.fleet.findIndex((ship) => {
            const along = ship.vertical ? row - ship.row : col - ship.col;

            return (ship.vertical ? col === ship.col : row === ship.row) && along >= 0 && along < ship.size;
        });

        if (hit === this.selected) this.turn();
        else if (hit >= 0) this.selected = hit;
        else this.move({ ...this.fleet[this.selected], row, col });

        this.drawMine(this.view);
    }

    // a ship that would stick out is pushed back in, one that would overlap stays where it was
    move(ship) {
        const limit = 10 - ship.size;

        if (ship.vertical) ship.row = Math.min(ship.row, limit);
        else ship.col = Math.min(ship.col, limit);

        const others = this.fleet.filter((_, i) => i !== this.selected);

        if (fits(ship, others)) this.fleet = this.fleet.with(this.selected, ship);
        else this.app.showToast("Another ship is in the way");
    }

    turn() {
        const ship = this.fleet[this.selected];

        this.move({ ...ship, vertical: !ship.vertical });
    }

    marker(player, view) {
        const ready = player.placed && view.phase === "placing";

        return ready ? h("span", { class: "bs-ready", role: "img", "aria-label": "Ready" }) : null;
    }

    stat(player, view) {
        if (view.phase === "placing") return player.placed ? "Ready" : "Placing ships";

        return `${player.afloat} afloat`;
    }

    status(view) {
        if (this.placing(view)) return "Place your fleet";

        if (view.phase === "placing") return `Waiting for ${view.players[1 - this.seat(view)].nickname} to place their fleet`;

        return this.myTurn(view) ? "Your turn, pick a square to fire at" : `${view.currentTurn} is taking aim`;
    }

    shotNote({ lastShot, players }) {
        if (!lastShot) return "";

        const mine = players[lastShot.seat].nickname === this.me;

        const who = mine ? "You" : players[lastShot.seat].nickname;

        if (lastShot.sunk) return `${who} sank ${mine ? "their" : "your"} ${SHIPS[lastShot.sunk]}`;

        return `${who} ${lastShot.hit ? "hit a ship" : "missed"}`;
    }

    controls(view) {
        if (this.placing(view)) {
            const redraw = (action) => () => {
                action();

                this.drawMine(this.view);
            };

            return [
                h("p", { class: "bs-note" }, "Tap a ship to pick it and again to turn it, then tap the water to move it"),
                h(
                    "div",
                    { class: "bs-tools" },
                    h("button", { class: "btn", onclick: redraw(() => this.turn()) }, "Turn"),
                    h("button", { class: "btn", onclick: redraw(() => (this.fleet = randomFleet(view.fleetSizes))) }, "Shuffle"),
                ),
                h(
                    "button",
                    {
                        id: "place-fleet",
                        class: "btn btn--primary btn--wide",
                        onclick: () => this.send("place", { ships: this.fleet.map(({ row, col, vertical }) => ({ row, col, vertical })) }),
                    },
                    "Ready",
                ),
            ];
        }

        return view.lastShot ? [h("p", { class: "bs-note" }, this.shotNote(view))] : [];
    }
}
