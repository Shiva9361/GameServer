// renderer.js

import { cardElement, cardBack, compareCards } from "./card.js";

const PICKABLE_COLOURS = ["red", "yellow", "green", "blue"];

export class Renderer {
    constructor(root, sendCommand, options = {}) {
        this.root = root;
        this.send = sendCommand;

        this.localPlayer = options.localPlayer ?? null;
        this.onLeave = options.onLeave ?? (() => {});

        this.view = null;

        // index in the hand of a wild card that is waiting for a colour to be chosen
        this.pendingWild = null;

        this.errorTimer = null;

        this.createLayout();

        this.cacheElements();

        // the stylesheet may arrive after the first render and the window can be resized
        if ("ResizeObserver" in window) {
            this.resizeObserver = new ResizeObserver(() => this.updateOverlap());

            this.resizeObserver.observe(this.hand);
        }
    }

    createLayout() {
        this.root.innerHTML = `
<div class="uno">

    <div class="uno-play">

        <section class="uno-table">

            <div class="uno-piles"></div>

            <p class="uno-event"></p>

            <div class="uno-picker"></div>

        </section>

        <section class="uno-hand" aria-label="Your hand"></section>

    </div>

    <aside class="uno-sidebar">

        <section class="uno-players"></section>

        <section class="uno-controls"></section>

    </aside>

</div>
`;
    }

    cacheElements() {
        this.piles = this.root.querySelector(".uno-piles");

        this.event = this.root.querySelector(".uno-event");

        this.picker = this.root.querySelector(".uno-picker");

        this.hand = this.root.querySelector(".uno-hand");

        this.playersPanel = this.root.querySelector(".uno-players");

        this.controls = this.root.querySelector(".uno-controls");
    }

    render(view) {
        const previousView = this.view;

        this.view = view;

        clearTimeout(this.errorTimer);

        if (this.pendingWild !== null && !view.playable?.includes(this.pendingWild))
            this.pendingWild = null;

        this.renderPlayers(view);

        this.renderTable(view, previousView);

        this.renderPicker();

        this.renderHand(view);

        this.renderControls(view);
    }

    showError(message) {
        const status = this.controls.querySelector(".controls__status");

        if (!status) return;

        status.textContent = message;

        status.classList.add("controls__status--error");

        clearTimeout(this.errorTimer);

        this.errorTimer = setTimeout(() => {
            if (this.view) this.renderControls(this.view);
        }, 2500);
    }

    isMyTurn(view) {
        return !view.gameOver && view.currentTurn === this.localPlayer;
    }

    canDraw(view) {
        return this.isMyTurn(view) && view.turnState === 0;
    }

    renderPlayers(view) {
        this.playersPanel.innerHTML = "";

        for (const player of view.players) {
            const card = document.createElement("div");

            card.className = "player-card";

            if (player.isCurrent) card.classList.add("player-card--current");

            if (this.isLocalPlayer(player))
                card.classList.add("player-card--you");

            card.innerHTML = `
                <span class="player-card__swatch"></span>
                <span class="player-card__name">${this.escapeHtml(player.nickname)}</span>
                ${
                    this.isLocalPlayer(player)
                        ? `<span class="player-card__you-tag">You</span>`
                        : ``
                }
                ${
                    player.cardCount === 1 && !view.gameOver
                        ? `<span class="player-card__you-tag">Uno</span>`
                        : ``
                }
                <span class="uno-count" title="Cards in hand">${player.cardCount}</span>
            `;

            this.playersPanel.appendChild(card);
        }
    }

    renderTable(view, previousView) {
        this.piles.innerHTML = "";

        // draw pile
        const draw = document.createElement("button");

        draw.type = "button";

        draw.className = "uno-pile";

        draw.setAttribute("aria-label", "Draw a card");

        draw.appendChild(cardBack());

        draw.insertAdjacentHTML(
            "beforeend",
            `<span class="uno-pile__count">${view.drawPileCount}</span>`,
        );

        if (this.canDraw(view)) {
            draw.classList.add("uno-pile--active");

            draw.onclick = () => this.send({ type: "draw" });
        } else {
            draw.disabled = true;
        }

        this.piles.appendChild(draw);

        // discard pile, the halo shows the colour that has to be matched, which is not always the card's own
        const discard = document.createElement("div");

        discard.className = `uno-discard uno-discard--${view.currentColor}`;

        const top = cardElement(view.topCard);

        const topChanged =
            previousView &&
            JSON.stringify(previousView.topCard) !== JSON.stringify(view.topCard);

        if (topChanged) top.classList.add("uno-card--played");

        discard.appendChild(top);

        this.piles.appendChild(discard);

        // colour and direction of play
        const info = document.createElement("div");

        info.className = "uno-info";

        info.innerHTML = `
            <span class="uno-colour uno-colour--${view.currentColor}">${this.escapeHtml(view.currentColor)}</span>
            <span class="uno-direction${view.direction < 0 ? " uno-direction--ccw" : ""}">
                <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                    <path d="M20 12a8 8 0 1 1-2.6-5.9"/>
                    <path d="M20 4v4h-4"/>
                </svg>
                ${view.direction < 0 ? "Counter-clockwise" : "Clockwise"}
            </span>
        `;

        this.piles.appendChild(info);

        this.event.textContent = view.lastEvent ?? "";
    }

    renderPicker() {
        this.picker.innerHTML = "";

        this.picker.classList.toggle("uno-picker--visible", this.pendingWild !== null);

        if (this.pendingWild === null) return;

        this.picker.innerHTML = `
            <div class="overlay__panel">
                <h2 class="overlay__title">Choose a colour</h2>
                <div class="uno-swatches">
                    ${PICKABLE_COLOURS.map(
                        (colour) =>
                            `<button type="button" class="uno-swatch uno-swatch--${colour}" data-colour="${colour}">${colour}</button>`,
                    ).join("")}
                </div>
                <button type="button" class="btn btn--pass" id="uno-cancel">Cancel</button>
            </div>
        `;

        for (const swatch of this.picker.querySelectorAll(".uno-swatch")) {
            swatch.onclick = () => {
                const card = this.pendingWild;

                this.pendingWild = null;

                this.renderPicker();

                this.send({
                    type: "play",

                    payload: {
                        card,
                        color: swatch.dataset.colour,
                    },
                });
            };
        }

        this.picker.querySelector("#uno-cancel").onclick = () => {
            this.pendingWild = null;

            this.renderPicker();
        };
    }

    renderHand(view) {
        this.hand.innerHTML = "";

        const myTurn = this.isMyTurn(view);

        const playable = new Set(view.playable ?? []);


        // the server refers to cards by their place in the hand, so sort a copy and keep the index around
        const entries = view.hand
            .map((card, index) => ({ card, index }))
            .sort((a, b) => compareCards(a.card, b.card));

        for (const { card, index } of entries) {
            const element = cardElement(card, "button");

            if (playable.has(index)) {
                element.classList.add("uno-card--playable");

                element.onclick = () => this.playCard(index, card);
            } else {
                element.disabled = true;

                if (myTurn) element.classList.add("uno-card--dim");
            }

            this.hand.appendChild(element);
        }

        this.updateOverlap();
    }

    // overlap the cards just enough for the whole hand to fit, down to a point where only the corners show
    updateOverlap() {
        const cards = this.hand.querySelectorAll(".uno-card");

        if (cards.length < 2) return;

        const width = cards[0].offsetWidth;

        if (!width) return;

        const style = getComputedStyle(this.hand);

        const available =
            this.hand.clientWidth -
            parseFloat(style.paddingLeft) -
            parseFloat(style.paddingRight);

        const step = (available - width) / (cards.length - 1);

        const clamped = Math.max(width * 0.3, Math.min(step, width * 1.05));

        this.hand.style.setProperty("--overlap", (clamped - width) / width);
    }

    playCard(index, card) {
        if (card.color === "wild") {
            this.pendingWild = index;

            this.renderPicker();

            return;
        }

        this.send({
            type: "play",

            payload: {
                card: index,
            },
        });
    }

    renderControls(view) {
        this.controls.innerHTML = "";

        const status = document.createElement("p");

        status.className = "controls__status";

        status.textContent = this.statusMessage(view);

        this.controls.appendChild(status);

        if (view.gameOver) {
            const result = document.createElement("div");

            result.className = "overlay__panel";

            result.innerHTML = `
                <h2 class="overlay__title">${this.escapeHtml(view.winner)} wins!</h2>
                <button type="button" class="btn btn--primary">Back to hub</button>
            `;

            result.querySelector("button").onclick = () => this.onLeave();

            this.controls.appendChild(result);

            return;
        }

        if (this.canDraw(view)) {
            const drawButton = document.createElement("button");

            drawButton.type = "button";

            drawButton.className = "btn btn--primary";

            drawButton.textContent = "Draw a card";

            drawButton.onclick = () => this.send({ type: "draw" });

            this.controls.appendChild(drawButton);
        }

        if (this.isMyTurn(view) && view.canPass) {
            const passButton = document.createElement("button");

            passButton.type = "button";

            passButton.className = "btn btn--pass";

            passButton.textContent = "Keep it and pass";

            passButton.onclick = () => this.send({ type: "pass" });

            this.controls.appendChild(passButton);
        }
    }

    statusMessage(view) {
        if (view.gameOver) {
            return view.winner === this.localPlayer
                ? "You played your last card!"
                : `${view.winner} played their last card`;
        }

        if (!this.isMyTurn(view))
            return `Waiting for ${view.currentTurn || "opponent"}...`;

        if (view.turnState === 1) return "Play the card you drew, or keep it";

        if (!view.playable?.length) return "Nothing to play - draw a card";

        return "Your turn - play a card or draw";
    }

    isLocalPlayer(player) {
        if (this.localPlayer === null) return true;

        return player.nickname === this.localPlayer;
    }

    destroy() {
        clearTimeout(this.errorTimer);

        this.resizeObserver?.disconnect();

        this.root.innerHTML = "";
    }

    escapeHtml(value) {
        const div = document.createElement("div");

        div.textContent = String(value);

        return div.innerHTML;
    }
}
