// api.js

async function createRoom(game, nickname) {
    const res = await fetch(
        `/api/rooms?nickname=${encodeURIComponent(nickname)}`,
        {
            method: "POST",
            headers: {
                "Content-Type": "application/json",
            },
            body: JSON.stringify({
                game,
            }),
        },
    );

    if (!res.ok) throw new Error(await res.text());

    return await res.json();
}

async function joinRoom(roomID, nickname) {
    const res = await fetch(
        `/api/rooms/${roomID}?nickname=${encodeURIComponent(nickname)}`,
        {
            method: "POST",
        },
    );

    if (!res.ok) throw new Error(await res.text());

    return await res.json();
}

function connect(roomID, playerID, onView) {
    const ws = new WebSocket(
        `ws://${location.host}/ws?room=${roomID}&player=${playerID}`,
    );

    ws.onmessage = (event) => {
        onView(JSON.parse(event.data));
    };

    return ws;
}

function listGames() {
    return fetch("/api/games").then((res) => {
        if (!res.ok) throw new Error("Couldn't load the games list.");

        return res.json();
    });
}

export const API = {
    createRoom,
    joinRoom,
    connect,
    listGames,
};
