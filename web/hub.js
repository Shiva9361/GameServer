// hub.js

import { h } from "./dom.js";

export function playerCount({ minPlayers, maxPlayers }) {
    return minPlayers === maxPlayers ? `${minPlayers} players` : `${minPlayers} to ${maxPlayers} players`;
}

export function wordmark() {
    return h("span", { class: "wordmark" }, h("img", { src: "icon.svg", alt: "", width: 28, height: 28 }), "Playloop");
}

class HubView {
    constructor(app, games) {
        this.games = games;
        this.app = app;
    }

    mount(root) {
        root.replaceChildren(
            h(
                "div",
                { class: "page page--hub" },
                h(
                    "header",
                    { class: "topbar" },
                    wordmark(),
                    h("button", { class: "btn btn--primary", onclick: () => this.app.showJoin() }, "Join with code"),
                ),
                h(
                    "section",
                    { class: "hero" },
                    h("h1", { class: "hero__title" }, "What are we playing tonight?"),
                    h("p", { class: "hero__subtitle" }, "Pick a game, open a room and read the code out to your friends"),
                ),
                h(
                    "section",
                    { class: "shelf", "aria-label": "Games" },
                    this.games.map((game) => this.box(game)),
                ),
            ),
        );
    }

    box(game) {
        return h(
            "button",
            { class: "box", "data-game": game.id, disabled: game.comingSoon, onclick: () => this.app.showLobby(game) },
            h("img", { class: "box__cover", src: `games/${game.id}/web/cover.svg`, alt: "", width: 400, height: 280 }),
            h(
                "span",
                { class: "box__label" },
                h("span", { class: "box__name" }, game.name),
                h("span", { class: "box__players" }, game.comingSoon ? "Coming soon" : playerCount(game)),
                h("span", { class: "box__tagline" }, game.tagline),
            ),
        );
    }
}

export { HubView };
