// api.js

// what the server says when a connection is not worth retrying, see gameserver/client.go
export const CLOSE = {
    REPLACED: 4001,
    ROOM_GONE: 4002,
    NO_ROOM: 4004,
};

async function post(path, params, body) {
    const query = new URLSearchParams(params);

    let res;

    try {
        res = await fetch(`${path}?${query}`, {
            method: "POST",
            headers: { "Content-Type": "application/json" },
            body: body && JSON.stringify(body),
        });
    } catch {
        throw new Error("The server cannot be reached");
    }

    if (!res.ok) throw new Error((await res.text()).trim() || "Something went wrong");

    return await res.json();
}

function createRoom(game, nickname) {
    return post("/api/rooms", { nickname }, { game });
}

// without a game the room can be playing anything
function joinRoom(roomID, nickname, game) {
    return post(`/api/rooms/${encodeURIComponent(roomID)}`, game ? { nickname, game } : { nickname });
}

// connect opens a socket, onClose is called once with the close code, also when it never opened
function connect(roomID, playerID, { onOpen, onMessage, onClose }) {
    const protocol = location.protocol === "https:" ? "wss:" : "ws:";

    const query = new URLSearchParams({ room: roomID, player: playerID });

    const ws = new WebSocket(`${protocol}//${location.host}/ws?${query}`);

    ws.onopen = onOpen;

    ws.onmessage = (event) => onMessage(JSON.parse(event.data));

    ws.onclose = (event) => onClose(event.code);

    return ws;
}

async function listGames() {
    const res = await fetch("/api/games");

    if (!res.ok) throw new Error("The list of games could not be loaded");

    return await res.json();
}

export const API = {
    createRoom,
    joinRoom,
    connect,
    listGames,
};
