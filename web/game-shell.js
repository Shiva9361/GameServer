// game-shell.js
//
// Everything around a board: top bar, players, status, buttons and the result. A game extends GameShell and fills in
//
//   setup(stage)            create the board once
//   draw(view, previous)    show a view, previous is null for the first one
//   status(view)            one line about what is going on
//   controls(view)          buttons and other elements under the status, optional
//   marker(player, view)    a small element next to the nickname, optional
//   stat(player, view)      the number or text at the end of the row, optional
//   reasons                 what the reasons in the view mean, optional
//   extra                   an element shown under the players, optional

import { calm, h } from "./dom.js";
import { wordmark } from "./hub.js";
import { codeTiles } from "./lobby.js";

export const COLOURS = ["red", "green", "yellow", "blue"];

export function dot(colour) {
    return h("span", { class: `dot dot--${colour}` });
}

export class GameShell {
    isGame = true;

    reasons = {};

    extra = null;

    constructor(app, game) {
        this.app = app;
        this.game = game;

        this.me = app.session.nickname;
        this.roomID = app.session.roomID;

        this.view = null;
        this.away = new Map();
        this.timers = new Set();
    }

    mount(root) {
        this.stage = h("section", { class: `game__stage game__stage--${this.game.id}`, "aria-label": "Board" });
        this.panel = h("section", { class: "game__panel" });
        this.players = h("ul", { class: "game__players", "aria-label": "Players" });

        this.setup(this.stage);

        root.replaceChildren(
            h(
                "div",
                { class: "page page--game" },
                h(
                    "header",
                    { class: "topbar" },
                    wordmark(),
                    h("h1", { class: "topbar__game" }, this.game.name),
                    codeTiles(this.roomID),
                    (this.leaveButton = this.armed("Leave", "Give up and leave", () => this.app.leave(), "btn btn--small")),
                ),
                h("div", { class: "game" }, this.players, this.stage, this.panel, this.extra && h("section", { class: "game__extra" }, this.extra)),
            ),
        );

        this.countdown = setInterval(() => {
            if (this.away.size) this.renderPlayers();
        }, 1000);
    }

    destroy() {
        clearInterval(this.countdown);

        for (const timer of this.timers) clearTimeout(timer);

        this.dispose?.();
    }

    later(ms, action) {
        const timer = setTimeout(() => {
            this.timers.delete(timer);

            action();
        }, ms);

        this.timers.add(timer);
    }

    // a button that wants a second click, for everything that cannot be taken back
    armed(label, question, action, className = "btn btn--quiet btn--wide") {
        let ready = false;

        const button = h(
            "button",
            {
                class: className,
                onclick: () => {
                    if (ready || this.isOver()) {
                        action();

                        return;
                    }

                    ready = true;

                    button.textContent = question;
                    button.classList.add("btn--armed");

                    this.later(3000, () => {
                        ready = false;

                        button.textContent = label;
                        button.classList.remove("btn--armed");
                    });
                },
            },
            label,
        );

        return button;
    }

    send(type, payload) {
        return this.app.send({ type, payload });
    }

    isOver() {
        return !!this.view?.gameOver;
    }

    myTurn(view = this.view) {
        return !view.gameOver && view.currentTurn === this.me;
    }

    // the seat of the local player, 0 for somebody who only watches
    seat(view = this.view) {
        return Math.max(0, view.players.findIndex((player) => player.nickname === this.me));
    }

    handleMessage({ view }) {
        const previous = this.view;

        this.view = view;

        this.draw(view, previous);

        if (previous && this.wantsMe(view) && !this.wantsMe(previous)) this.buzz();

        this.renderPlayers();

        this.renderPanel();

        document.title = `${view.gameOver ? "Game over" : this.wantsMe(view) ? "Your turn" : this.game.name} - Playloop`;
    }

    // a short tap on phones that can, browsers only allow it after the page was touched
    buzz() {
        if (navigator.userActivation?.hasBeenActive && !calm()) navigator.vibrate?.(20);
    }

    // the back button of the phone, twice to leave like in other apps
    back() {
        this.leaveButton.click();

        if (this.app.current === this) this.app.showToast("Press back again to give up and leave");
    }

    wantsMe(view) {
        return this.myTurn(view);
    }

    handlePresence({ players }) {
        const now = Date.now();

        this.away = new Map(
            players.filter((player) => !player.connected || player.left).map((player) => [player.nickname, { left: player.left, until: now + player.graceMs }]),
        );

        if (this.view) this.renderPlayers();
    }

    presenceNote(nickname) {
        const away = this.away.get(nickname);

        if (!away) return "";

        if (away.left) return "left";

        if (this.isOver()) return "";

        return `reconnecting, ${Math.max(0, Math.ceil((away.until - Date.now()) / 1000))}s`;
    }

    renderPlayers() {
        this.players.replaceChildren(
            ...this.view.players.map((player) => {
                const isMe = player.nickname === this.me;

                const away = this.presenceNote(player.nickname);

                const note = [isMe && "you", away].filter(Boolean).join(", ");

                return h(
                    "li",
                    {
                        class: `player${player.isCurrent ? " player--current" : ""}${player.left ? " player--left" : ""}${away ? " player--away" : ""}`,
                        "aria-current": player.isCurrent ? "true" : null,
                    },
                    this.marker?.(player, this.view),
                    isMe ? h("span", { class: "player__name" }, h("span", { class: "player__long" }, player.nickname), h("span", { class: "player__short" }, "You")) : h("span", { class: "player__name" }, player.nickname),
                    note && h("span", { class: `player__note${away ? "" : " player__note--you"}` }, note),
                    h("span", { class: "player__stat" }, this.stat?.(player, this.view) ?? ""),
                );
            }),
        );
    }

    renderPanel() {
        const view = this.view;

        if (view.gameOver) {
            this.leaveButton.hidden = true;

            this.panel.className = "game__panel game__panel--over";

            this.panel.replaceChildren(
                h("h2", { class: "result", role: "status" }, this.resultTitle(view)),
                h("p", { class: "result__reason" }, this.resultReason(view)),
                ...(this.controls?.(view) ?? []),
                h("button", { class: "btn btn--primary btn--wide", onclick: () => this.app.leave() }, "Back to games"),
            );

            return;
        }

        this.panel.className = `game__panel${this.wantsMe(view) ? " game__panel--mine" : ""}`;

        this.panel.replaceChildren(
            h("p", { class: "status", role: "status" }, this.status(view)),
            ...(this.controls?.(view) ?? []),
        );
    }

    resultTitle(view) {
        if (!view.winner) return "It is a draw";

        return view.winner === this.me ? "You win" : `${view.winner} wins`;
    }

    resultReason(view) {
        if (view.reason === "forfeit") return "The other side left the game";

        return this.reasons[view.reason] ?? "";
    }

    waiting(view) {
        return `${view.currentTurn} is thinking`;
    }
}
