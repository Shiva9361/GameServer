// lobby.js

import { h } from "./dom.js";
import { playerCount, wordmark } from "./hub.js";
import { canShare, copyText, roomLink, shareLink } from "./share.js";

const NICKNAME_KEY = "nickname";

// the room code is spelled with tiles everywhere it shows up
export function codeTiles(code) {
    return h(
        "span",
        { class: "tiles", role: "img", "aria-label": `Room code ${[...code].join(" ")}` },
        [...code].map((letter) => h("span", { class: "tile", "aria-hidden": "true" }, letter)),
    );
}

class LobbyView {
    // without a game this is only the form to join a room, whatever it is playing
    constructor(game, app, code) {
        this.game = game;
        this.app = app;
        this.code = code;
        this.mode = game ? "create" : "join";
    }

    mount(root) {
        this.root = root;

        this.panel = h("div", { class: "panel" });

        root.replaceChildren(
            h(
                "div",
                { class: "page page--room" },
                h("header", { class: "topbar" }, wordmark()),
                h(
                    "div",
                    { class: `lobby${this.game ? "" : " lobby--join"}` },
                    h(
                        "div",
                        { class: "lobby__game" },
                        this.game && h("img", { class: "lobby__cover", src: `games/${this.game.id}/web/cover.svg`, alt: "", width: 400, height: 280 }),
                        h("h1", { class: "lobby__title" }, this.game?.name ?? "Join a room"),
                        h("p", { class: "lobby__tagline" }, this.game ? `${this.game.tagline}, ${playerCount(this.game)}` : "The code finds the game by itself"),
                    ),
                    this.panel,
                ),
            ),
        );

        // with a session the server is about to send the lobby
        if (!this.app.session) this.renderEntry();
    }

    // the back button of the phone, a seat is only given up at the second press
    back() {
        if (Date.now() - (this.backAt ?? 0) < 3000) {
            this.app.leave();

            return;
        }

        this.backAt = Date.now();

        this.app.showToast("Press back again to leave the room");
    }

    renderEntry(error) {
        const joining = this.mode === "join";

        const tab = (mode, label) =>
            h(
                "button",
                {
                    class: "tabs__tab",
                    role: "tab",
                    "aria-selected": String(this.mode === mode),
                    onclick: () => {
                        this.mode = mode;

                        this.renderEntry();
                    },
                },
                label,
            );

        const nickname = h("input", {
            id: "nickname",
            class: "field__input",
            maxlength: 18,
            required: true,
            autocomplete: "nickname",
            value: this.nickname ?? localStorage.getItem(NICKNAME_KEY) ?? "",
        });

        const code = h("input", {
            id: "room-code",
            class: "field__input field__input--code",
            maxlength: 6,
            minlength: 6,
            required: true,
            autocomplete: "off",
            autocapitalize: "characters",
            spellcheck: "false",
            value: this.code ?? "",
        });

        const submit = h("button", { class: "btn btn--primary btn--wide", type: "submit", form: "entry" }, joining ? "Join room" : "Create room");

        const form = h(
            "form",
            {
                id: "entry",
                class: "form",
                onsubmit: async (event) => {
                    event.preventDefault();

                    this.nickname = nickname.value.trim();
                    this.code = code.value.trim().toUpperCase();

                    if (!this.nickname) {
                        this.renderEntry("Choose a nickname");

                        return;
                    }

                    localStorage.setItem(NICKNAME_KEY, this.nickname);

                    submit.disabled = true;

                    try {
                        if (joining) await this.app.joinRoom(this.game?.id, this.code, this.nickname);
                        else await this.app.createRoom(this.game.id, this.nickname);
                    } catch (err) {
                        this.renderEntry(err.message);
                    }
                },
            },
            h("label", { class: "field" }, h("span", { class: "field__label" }, "Nickname"), nickname),
            joining && h("label", { class: "field" }, h("span", { class: "field__label" }, "Room code"), code),
            error && h("p", { class: "form__error", role: "alert" }, error),
        );

        this.panel.replaceChildren(
            ...(this.game ? [h("div", { class: "tabs", role: "tablist" }, tab("create", "New room"), tab("join", "Join a room"))] : []),
            form,
            h(
                "div",
                { class: "lobby__actions" },
                submit,
                h("button", { class: "btn btn--quiet btn--wide", onclick: () => this.app.showHub() }, "Back to games"),
            ),
        );

        // on a phone this would open the keyboard over half of the screen
        if (matchMedia("(pointer: coarse)").matches) return;

        if (nickname.value && joining && !code.value) code.focus();
        else nickname.focus();
    }

    render(view) {
        const me = this.app.session.nickname;

        const isHost = view.host === me;

        const missing = this.game.minPlayers - view.players.length;

        const everyoneHere = view.players.every((player) => player.ready);

        const seats = Array.from({ length: this.game.maxPlayers }, (_, i) => {
            const player = view.players[i];

            if (!player) return h("li", { class: "seat seat--open" }, "Open seat");

            const notes = [player.nickname === me && "you", player.nickname === view.host && "host", !player.ready && "connecting"];

            return h(
                "li",
                { class: `seat${player.ready ? "" : " seat--away"}` },
                h("span", { class: "seat__name" }, player.nickname),
                h("span", { class: "seat__note" }, notes.filter(Boolean).join(", ")),
            );
        });

        let status = "";

        if (missing > 0) status = `Waiting for ${missing} more ${missing === 1 ? "player" : "players"}`;
        else if (!everyoneHere) status = "Waiting until everybody is connected";
        else status = isHost ? "Everybody is here" : `Waiting for ${view.host} to start`;

        const copy = h(
            "button",
            {
                class: "btn btn--small",
                onclick: async () => {
                    const copied = await copyText(view.roomID);

                    this.app.showToast(copied ? "Code copied" : "The code could not be copied");
                },
            },
            "Copy",
        );

        const share = h(
            "button",
            {
                class: "btn btn--wide",
                onclick: async () => {
                    const url = roomLink(view.roomID);

                    if (canShare() && (await shareLink("Playloop", `Join me for ${this.game.name}, the room code is ${view.roomID}`, url))) return;

                    this.app.showToast((await copyText(url)) ? "Link copied, send it to your friends" : "The link could not be copied");
                },
            },
            canShare() ? "Share link" : "Copy link",
        );

        this.panel.replaceChildren(
            h(
                "div",
                { class: "code" },
                h("p", { class: "code__label" }, "Room code"),
                h("div", { class: "code__row" }, codeTiles(view.roomID), copy),
                share,
            ),
            h("ul", { class: "seats", "aria-label": "Players" }, seats),
            h("p", { class: "lobby__status", role: "status" }, status),
            h(
                "div",
                { class: "lobby__actions" },
                isHost &&
                    h(
                        "button",
                        {
                            id: "start-game",
                            class: "btn btn--primary btn--wide",
                            disabled: missing > 0 || !everyoneHere,
                            onclick: () => this.app.send({ type: "start" }),
                        },
                        "Start game",
                    ),
                h("button", { id: "leave-room", class: "btn btn--quiet btn--wide", onclick: () => this.app.leave() }, "Leave room"),
            ),
        );
    }
}

export { LobbyView };
