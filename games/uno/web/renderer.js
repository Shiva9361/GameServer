// renderer.js

import { h } from "../../../dom.js";
import { cardBack, cardElement, compareCards } from "./card.js";

const PICKABLE = ["red", "yellow", "green", "blue"];

export class Table {
    constructor(stage, { play, draw }) {
        this.play = play;

        this.pile = h("button", { class: "uno-pile", "aria-label": "Draw a card", onclick: draw }, cardBack(), (this.pileCount = h("span", { class: "uno-pile__count" })));

        this.discard = h("div", { class: "uno-discard" });

        this.colour = h("p", { class: "uno-colour" });

        this.direction = h("p", { class: "uno-direction" });

        this.picker = h("div", { class: "uno-picker", role: "group", "aria-label": "Choose a colour", hidden: true });

        this.hand = h("section", { class: "uno-hand", "aria-label": "Your hand" });

        stage.append(
            h(
                "div",
                { class: "uno" },
                h("div", { class: "uno-table" }, this.pile, this.discard, h("div", { class: "uno-info" }, this.colour, this.direction), this.picker),
                this.hand,
            ),
        );

        this.observer = new ResizeObserver(() => this.fit());

        this.observer.observe(this.hand);
    }

    destroy() {
        this.observer.disconnect();
    }

    render(view, previous, myTurn) {
        this.view = view;

        this.closePicker();

        this.pile.disabled = !myTurn || view.turnState !== 0;

        this.pileCount.textContent = view.drawPileCount;

        this.colour.textContent = `Play ${view.currentColor}`;
        this.colour.className = `uno-colour uno-colour--${view.currentColor}`;

        this.direction.textContent = view.direction < 0 ? "Going up the list" : "Going down the list";
        this.direction.hidden = view.players.filter((player) => !player.left).length < 3;

        const changed = previous && JSON.stringify(previous.topCard) !== JSON.stringify(view.topCard);

        const top = cardElement(view.topCard);

        top.classList.toggle("uno-card--played", !!changed);

        this.discard.replaceChildren(top);

        this.renderHand(view, myTurn);
    }

    renderHand(view, myTurn) {
        const playable = new Set(view.playable ?? []);

        // the server refers to cards by their place in the hand, so sort a copy and keep the index around
        const entries = view.hand.map((card, index) => ({ card, index })).sort((a, b) => compareCards(a.card, b.card));

        this.hand.replaceChildren(
            ...entries.map(({ card, index }) => {
                const element = cardElement(card, "button");

                const can = playable.has(index);

                element.disabled = !can;

                element.classList.toggle("uno-card--playable", can);

                element.classList.toggle("uno-card--dim", myTurn && !can);

                element.addEventListener("click", () => (card.color === "wild" ? this.openPicker(index) : this.play(index)));

                return element;
            }),
        );

        this.fit();
    }

    openPicker(index) {
        this.picker.replaceChildren(
            h("p", { class: "uno-picker__title" }, "Choose a colour"),
            ...PICKABLE.map((colour) =>
                h(
                    "button",
                    {
                        class: `uno-swatch uno-swatch--${colour}`,
                        onclick: () => {
                            this.closePicker();

                            this.play(index, colour);
                        },
                    },
                    colour,
                ),
            ),
            h("button", { class: "btn btn--small", onclick: () => this.closePicker() }, "Cancel"),
        );

        this.picker.hidden = false;

        this.picker.querySelector("button").focus();
    }

    closePicker() {
        this.picker.hidden = true;
    }

    // overlaps the cards just enough for the whole hand to fit, down to a point where only the corners show
    fit() {
        const cards = this.hand.children;

        if (cards.length < 2) return;

        const width = cards[0].offsetWidth;

        const available = this.hand.clientWidth - 2 * parseFloat(getComputedStyle(this.hand).paddingLeft) - width;

        const step = Math.max(width * 0.32, Math.min(available / (cards.length - 1), width + 8));

        this.hand.style.setProperty("--step", `${step - width}px`);
    }
}
