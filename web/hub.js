// hub.js

class HubView {
    constructor(app, games) {
        this.games = games;
        this.app = app;
    }

    mount(root) {
        root.innerHTML = `
    <div class="table">
    <header class="topbar">
        <span class="topbar__brand">
            <span class="topbar__dot"></span>
            PlayLoop
        </span>
    </header>
    <section class="hero">
        <p class="hero__eyebrow">Pick a table</p>
        <h1 class="hero__title">What are we playing tonight?</h1>
        <p class="hero__subtitle">
            Choose a game...
        </p>
    </section>

    <section class="game-grid" id="game-grid"></section>
    </div>
`;

        const grid = root.querySelector("#game-grid");

        for (const game of this.games) {
            const card = document.createElement("a");

            card.className = "game-card";

            card.style.setProperty("--accent", game.accent);

            card.innerHTML = `
            <h2 class="game-card__name">${game.name}</h2>
            <p class="game-card__tagline">${game.tagline}</p>
            `;

            card.onclick = () => {
                this.app.showLobby(game);
            };

            grid.appendChild(card);
        }
    }

    destroy() {}
}

export { HubView };
