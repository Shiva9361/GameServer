class LobbyView {
    constructor(game, app) {
        this.game = game;
        this.app = app;
    }

    async mount(root) {
        this.root = root;
        this.root.innerHTML = `
            Loading lobby...
        `;

        this.style = document.createElement("link");
        this.style.rel = "stylesheet";
        this.style.href = "room.css";

        document.head.appendChild(this.style);

        this.renderEntry();
    }

    destroy() {
        this.style?.remove();
    }

    renderFatal(message, href, label) {
        gameBadge.textContent = "";

        this.root.innerHTML = `
        <div class="table">
        <header class="topbar">
            <span class="topbar__brand">
                <span class="topbar__dot"></span>
                Lobby
            </span>
        </header>
        <div class="panel">

            <h1 class="panel__title">
                Error
            </h1>

            <p class="panel__subtitle">
                ${this.escapeHtml(message)}
            </p>

            <a
                class="btn btn--primary"
                href="${href}"
                style="text-decoration:none;"
            >
                ${this.escapeHtml(label)}
            </a>
        </div>
        </div>
    `;
    }

    renderEntry(errorMessage) {
        const nickname = localStorage.getItem("nickname") || "";

        this.root.innerHTML = `

<div class="table">
<header class="topbar">
<span class="topbar__brand">
<span class="topbar__dot"></span>
    Lobby
</span>
</header>
<div class="panel">

<h1 class="panel__title">
${this.escapeHtml(this.game.name)}
</h1>

<p class="panel__subtitle">
${this.escapeHtml(this.game.tagline)}
</p>

${errorMessage ? `<p class="form-error">${this.escapeHtml(errorMessage)}</p>` : ``}

<div class="entry-tabs">

<button
id="tab-create"
class="entry-tabs__btn">
Create
</button>

<button
id="tab-join"
class="entry-tabs__btn">
Join
</button>

</div>

<form
id="form-create"
class="entry-panel entry-panel--active">

<label class="field">

<span class="field__label">
Nickname
</span>

<input
id="create-name"
class="field__input"
maxlength="18"
required
value="${this.escapeHtml(nickname)}">

</label>

<button
class="btn btn--primary"
type="submit">

Create Room

</button>

</form>

<form
id="form-join"
class="entry-panel">

<label class="field">

<span class="field__label">
Nickname
</span>

<input
id="join-name"
class="field__input"
maxlength="18"
required
value="${this.escapeHtml(nickname)}">

</label>

<label class="field">

<span class="field__label">
Room ID
</span>

<input
id="join-room"
class="field__input field__input--code"
required>

</label>

<button
class="btn btn--primary"
type="submit">

Join Room

</button>

</form>

</div>
</div>

`;

        const createTab = document.getElementById("tab-create");

        const joinTab = document.getElementById("tab-join");

        const createForm = document.getElementById("form-create");

        const joinForm = document.getElementById("form-join");

        createTab.setAttribute("aria-selected", "true");

        createForm.classList.add("entry-panel--active");

        createTab.onclick = () =>
            this.switchTab(createTab, joinTab, createForm, joinForm);

        joinTab.onclick = () =>
            this.switchTab(joinTab, createTab, joinForm, createForm);

        createForm.onsubmit = async (e) => {
            e.preventDefault();

            const nickname = document
                .getElementById("create-name")
                .value.trim();

            if (!nickname) return;

            localStorage.setItem("nickname", nickname);

            this.setFormBusy(createForm, true);

            try {
                await this.app.createRoom(this.game.id, nickname);
            } catch (err) {
                this.renderEntry(err.message);
            }
        };

        joinForm.onsubmit = async (e) => {
            e.preventDefault();

            const nickname = document.getElementById("join-name").value.trim();

            const roomID = document.getElementById("join-room").value.trim();

            if (!nickname || !roomID) return;

            localStorage.setItem("nickname", nickname);

            this.setFormBusy(joinForm, true);

            try {
                await this.app.joinRoom(this.game.id, roomID, nickname);
            } catch (err) {
                this.renderEntry(err.message);
            }
        };
    }

    switchTab(activeTab, inactiveTab, activePanel, inactivePanel) {
        activeTab.setAttribute("aria-selected", "true");

        inactiveTab.setAttribute("aria-selected", "false");

        activePanel.classList.add("entry-panel--active");

        inactivePanel.classList.remove("entry-panel--active");
    }

    setFormBusy(form, busy) {
        for (const element of form.querySelectorAll("button,input")) {
            element.disabled = busy;
        }
    }

    escapeHtml(value) {
        const div = document.createElement("div");

        div.textContent = String(value);

        return div.innerHTML;
    }

    render(view) {
        const session = this.app.loadSession();

        const playerID = session.playerID;

        const nickname = session.nickname;

        // Ik nickname is not unique, for now gonna accept this tradeoff as playerrID cannot be shared as it is the same as socked id
        const you = view.players.find((p) => p.nickname === nickname);

        const isHost = view.host === nickname;

        const seats = [];

        for (let i = 0; i < this.game.maxPlayers; i++) {
            if (i < view.players.length) seats.push(view.players[i]);
            else seats.push(null);
        }

        const rows = seats
            .map((player) => {
                if (!player) return `<li class="empty-seats">Open seat</li>`;

                const isYou = player.ID === playerID;

                const host = player.ID === view.Host;

                return `
<li class="player-row${isYou ? " player-row--you" : ""}">

<span class="player-row__seat"></span>

<span class="player-row__name">
${this.escapeHtml(player.nickname)}
</span>

${isYou ? `<span class="player-row__tag">You</span>` : ``}

${host ? `<span class="player-row__tag">Host</span>` : ``}

<span class="player-row__status ${
                    player.ready
                        ? "player-row__status--ready"
                        : "player-row__status--waiting"
                }">

${player.ready ? "Ready" : "Not Ready"}

</span>

</li>
`;
            })
            .join("");

        const everyoneReady = view.players.every((p) => p.ready);

        console.log(this.game.minPlayers, view.players.length, everyoneReady);

        const canStart = isHost && everyoneReady && view.players.length >= 2;

        this.root.innerHTML = `
<div class="table">
<header class="topbar">
<span class="topbar__brand">
<span class="topbar__dot"></span>
    Lobby
</span>
</header>
<div class="panel">

<h1 class="panel__title">
${this.escapeHtml(this.game.name)}
</h1>

<p class="panel__subtitle">
Waiting for players...
</p>

<div class="room-code">

<div>

<p class="room-code__label">
Room ID
</p>

<p class="room-code__value">
${this.escapeHtml(view.roomID)}
</p>

</div>

<button
id="copy-room"
class="btn btn--ghost btn--small">

Copy

</button>

</div>

<ul class="player-list">

${rows}

</ul>

<p class="lobby-status">

${view.players.length}/${this.game.maxPlayers} players

</p>

<div class="lobby-actions">

${
    isHost
        ? `
<button
id="start-game"
class="btn btn--primary"
${canStart ? "" : "disabled"}>

Start Game

</button>
`
        : `
<button
id="toggle-ready"
class="btn ${you && you.ready ? "btn--ghost" : "btn--primary"}">

${you && you.ready ? "Not Ready" : "I'm Ready"}

</button>
`
}

<button
id="leave-room"
class="btn btn--danger">

Leave

</button>

</div>

</div>
</div>

`;


        document.getElementById("copy-room").onclick = async () => {
            try {
                await navigator.clipboard.writeText(view.roomID);

                this.flashButton(
                    document.getElementById("copy-room"),
                    "Copied!",
                );
            } catch {}
        };

        // TODO: Implement this later in backend :)
        // const readyButton = 
        //     document.getElementById("toggle-ready");

        // if (readyButton) {

        //     readyButton.onclick = () => {

        //         socket.send(JSON.stringify({

        //             Type: "ready"

        //         }));

        //     };

        // }

        const startButton = document.getElementById("start-game");

        if (startButton) {
            startButton.onclick = () => {
                this.app.send({
                    type: "start",
                });
            };
        }

        document.getElementById("leave-room").onclick = () => {
            this.app.send({
                type: "leave",
            });

            this.app.clearSession();

            this.renderEntry();
        };
    }

    flashButton(button, text) {
        const original = button.textContent;

        button.textContent = text;

        setTimeout(() => {
            button.textContent = original;
        }, 1200);
    }
}

export { LobbyView };
