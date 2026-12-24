import { expect, test } from "@playwright/test";
import { act } from "./bot.js";
import { enter, newPlayer, roomCode, startGame } from "./helpers.js";

const errors = [];

test.beforeEach(() => errors.splice(0));

test("lobby, who is who, who can join and what happens when the host leaves", async ({ browser, contextOptions }) => {
    const host = await newPlayer(browser, contextOptions, errors);
    const guest = await newPlayer(browser, contextOptions, errors);

    await enter(host, "dotsboxes", "Maya");

    const seats = (page) => page.locator(".seat:not(.seat--open)");

    await expect(seats(host)).toHaveText(["Mayayou, host"]);
    await expect(host.getByRole("button", { name: "Start game" })).toBeDisabled();

    const code = await roomCode(host);

    // the same nickname is refused, the form stays filled in
    await guest.goto("/");
    await guest.locator('[data-game="dotsboxes"]').click();
    await guest.getByRole("tab", { name: "Join a room" }).click();
    await guest.getByLabel("Nickname").fill("maya");
    await guest.getByLabel("Room code").fill(code.toLowerCase());
    await guest.getByRole("button", { name: "Join room" }).click();
    await expect(guest.getByRole("alert")).toHaveText("Somebody in this room already has that nickname");

    await guest.getByLabel("Nickname").fill("<b>Kofi</b>");
    await guest.getByRole("button", { name: "Join room" }).click();

    await expect(seats(host)).toHaveText(["Mayayou, host", "<b>Kofi</b>"]);
    await expect(seats(guest)).toHaveText(["Mayahost", "<b>Kofi</b>you"]);
    await expect(guest.getByRole("button", { name: "Start game" })).toHaveCount(0);
    await expect(host.getByRole("button", { name: "Start game" })).toBeEnabled();

    // a refresh keeps the seat
    await guest.reload();
    await expect(seats(guest)).toHaveText(["Mayahost", "<b>Kofi</b>you"]);

    await host.getByRole("button", { name: "Leave room" }).click();
    await expect(host.locator(".box")).toHaveCount(14);
    await expect(seats(guest)).toHaveText(["<b>Kofi</b>you, host"]);

    // expected: the refused join is logged by the browser itself
    expect(errors.filter((text) => !text.includes("409"))).toEqual([]);
});

test("wrong room code and wrong game", async ({ browser, contextOptions }) => {
    const host = await newPlayer(browser, contextOptions, []);
    const guest = await newPlayer(browser, contextOptions, []);

    await enter(host, "chess", "Maya");

    await guest.goto("/");
    await guest.locator('[data-game="ludo"]').click();
    await guest.getByRole("tab", { name: "Join a room" }).click();
    await guest.getByLabel("Nickname").fill("Kofi");

    await guest.getByLabel("Room code").fill("ZZZZZZ");
    await guest.getByRole("button", { name: "Join room" }).click();
    await expect(guest.getByRole("alert")).toHaveText("Room not found");

    await guest.getByLabel("Room code").fill(await roomCode(host));
    await guest.getByRole("button", { name: "Join room" }).click();
    await expect(guest.getByRole("alert")).toHaveText("This room is playing Chess");
});

test("leaving a running game needs a second click and gives the win to the other player", async ({ browser, contextOptions }) => {
    const [one, two] = await startGame(browser, contextOptions, "connect4", 2, errors);

    await one.getByRole("button", { name: "Leave" }).click();
    await expect(two.locator(".result")).toHaveCount(0);
    await one.getByRole("button", { name: "Give up and leave" }).click();

    await expect(one.locator(".box")).toHaveCount(14);
    await expect(two.locator(".result")).toHaveText("You win");
    await expect(two.locator(".result__reason")).toHaveText("The other side left the game");

    // and it does not come back after a refresh
    await one.reload();
    await expect(one.locator(".box")).toHaveCount(14);

    expect(errors).toEqual([]);
});

test("a lost connection comes back by itself and the others see it", async ({ browser, contextOptions }) => {
    const [one, two] = await startGame(browser, contextOptions, "reversi", 2, errors);

    // from here on the sockets of the first player go through the test, so that they can be cut
    const sockets = [];

    let blocked = false;

    await one.routeWebSocket(/\/ws/, (socket) => {
        if (blocked) {
            socket.close({ code: 3001 });

            return;
        }

        sockets.push([socket, socket.connectToServer()]);
    });

    await one.reload();
    await expect(one.locator(".game__players .player")).toHaveCount(2);

    blocked = true;
    for (const ends of sockets) for (const end of ends) await end.close({ code: 3001 });

    await expect(two.locator(".player__note", { hasText: "reconnecting" })).toBeVisible();
    await expect(one.locator("#banner")).toHaveText("Connection lost, reconnecting");

    blocked = false;
    await expect(one.locator("#banner")).toBeHidden({ timeout: 15_000 });
    await expect(two.locator(".player__note", { hasText: "reconnecting" })).toHaveCount(0);

    // and the game goes on
    const before = await two.locator(".rv-disc").count();

    await expect(async () => {
        for (const page of [one, two]) await act(page, "reversi");
        expect(await two.locator(".rv-disc").count()).toBeGreaterThan(before + 3);
    }).toPass();

    expect(errors).toEqual([]);
});

test("a second tab takes over and the first one can take it back", async ({ browser, contextOptions }) => {
    const [one] = await startGame(browser, contextOptions, "checkers", 2, errors);

    const session = await one.evaluate(() => sessionStorage.getItem("session"));

    const tab = await one.context().newPage();

    await tab.addInitScript((value) => sessionStorage.setItem("session", value), session);
    await tab.goto("/");

    await expect(tab.locator(".ck-board")).toBeVisible();
    await expect(one.locator("#banner")).toContainText("open in another tab");

    // the two do not fight over it
    await one.waitForTimeout(1500);
    await expect(tab.locator("#banner")).toBeHidden();

    await one.getByRole("button", { name: "Play here" }).click();
    await expect(tab.locator("#banner")).toContainText("open in another tab");
    await expect(one.locator("#banner")).toBeHidden();
});

// moves that arrive while the code of the game is still loading used to be lost
test("a slow download does not lose moves", async ({ browser, contextOptions }) => {
    const slow = await newPlayer(browser, contextOptions, errors);
    const fast = await newPlayer(browser, contextOptions, errors);

    await slow.route("**/games/snakes/web/game.js", async (route) => {
        await new Promise((done) => setTimeout(done, 1500));
        await route.continue();
    });

    await enter(slow, "snakes", "Slow");
    await enter(fast, "snakes", "Fast", await roomCode(slow));

    // the first roll is random, so try rooms until it belongs to the fast player
    await slow.getByRole("button", { name: "Start game" }).click();
    await expect(fast.locator(".sl-board")).toBeVisible();

    const first = await fast.locator("#roll").isEnabled();

    if (first) {
        while (await fast.locator("#roll").isEnabled()) {
            await act(fast, "snakes");
            await fast.waitForTimeout(60);
        }
    }

    await expect(slow.locator(".sl-board")).toBeVisible();

    const positions = (page) => page.locator(".player__stat").allTextContents();

    await expect.poll(() => positions(slow)).toEqual(await positions(fast));

    if (first) expect((await positions(slow)).some((text) => text !== "Start")).toBe(true);

    expect(errors).toEqual([]);
});

test("the hub and the lobby fit the screen", async ({ browser, contextOptions }) => {
    const page = await newPlayer(browser, contextOptions, errors);

    const extra = () => page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);

    await page.goto("/");
    await expect(page.locator(".box")).toHaveCount(14);
    expect(await extra()).toBeLessThanOrEqual(0);

    await enter(page, "uno", "A nickname with 18");
    await expect(page.locator(".seat")).toHaveCount(10);
    expect(await extra()).toBeLessThanOrEqual(0);

    expect(errors).toEqual([]);
});

for (const file of ["main.js", "dom.js", "main.css"]) {
    test(`a lost ${file} does not leave an empty page`, async ({ browser, contextOptions }) => {
        const page = await newPlayer(browser, contextOptions, []);

        await page.route(`**/${file}`, (route) => route.abort("connectionreset"));
        await page.goto("/");
        await expect(page.getByRole("alert")).toContainText("The page did not load completely");

        await page.unroute(`**/${file}`);
        await page.getByRole("button", { name: "Reload" }).click();
        await expect(page.locator(".box")).toHaveCount(14);
        await expect(page.getByRole("alert")).toBeHidden();
    });
}

test("a game that does not load can be reloaded without losing the seat", async ({ browser, contextOptions }) => {
    const host = await newPlayer(browser, contextOptions, errors);
    const guest = await newPlayer(browser, contextOptions, []);

    await enter(host, "reversi", "Maya");
    await enter(guest, "reversi", "Kofi", await roomCode(host));

    await guest.route("**/games/reversi/web/game.js", (route) => route.abort("connectionreset"));
    await host.getByRole("button", { name: "Start game" }).click();
    await expect(guest.getByRole("alert")).toContainText("The page did not load completely");

    await guest.unroute("**/games/reversi/web/game.js");
    await guest.getByRole("button", { name: "Reload" }).click();
    await expect(guest.locator(".rv-disc")).toHaveCount(4);
    await expect(guest.getByRole("alert")).toBeHidden();

    expect(errors).toEqual([]);
});

test("a code is enough to join, whatever the room is playing", async ({ browser, contextOptions }) => {
    const host = await newPlayer(browser, contextOptions, errors);
    const guest = await newPlayer(browser, contextOptions, errors);

    await enter(host, "reversi", "Maya");

    await guest.goto("/");
    await guest.getByRole("button", { name: "Join with code" }).click();
    await guest.getByLabel("Nickname").fill("Kofi");
    await guest.getByLabel("Room code").fill((await roomCode(host)).toLowerCase());
    await guest.getByLabel("Room code").press("Enter");

    await expect(guest.locator(".lobby__title")).toHaveText("Reversi");
    await expect(guest.locator(".seat:not(.seat--open)")).toHaveText(["Mayahost", "Kofiyou"]);

    await host.getByRole("button", { name: "Start game" }).click();
    await expect(guest.locator(".rv-board")).toBeVisible();

    expect(errors).toEqual([]);
});

test("a wrong code keeps the form, back goes to the games", async ({ browser, contextOptions }) => {
    const page = await newPlayer(browser, contextOptions, []);

    await page.goto("/");
    await page.getByRole("button", { name: "Join with code" }).click();
    await page.getByLabel("Nickname").fill("Kofi");
    await page.getByLabel("Room code").fill("ZZZZZZ");
    await page.getByRole("button", { name: "Join room" }).click();
    await expect(page.getByRole("alert")).toHaveText("Room not found");
    await expect(page.getByLabel("Room code")).toHaveValue("ZZZZZZ");

    await page.goBack();
    await expect(page.locator(".box")).toHaveCount(14);
});

// how: the share menu of a phone, the clipboard, or neither of them like on a plain http address
for (const how of ["share", "clipboard", "plain"]) {
    test(`the link into the room, ${how}`, async ({ browser, contextOptions }) => {
        const host = await newPlayer(browser, contextOptions, errors);
        const guest = await newPlayer(browser, contextOptions, errors);

        await host.addInitScript((how) => {
            const set = (name, value) => Object.defineProperty(navigator, name, { value, configurable: true });

            set("share", how === "share" ? async (data) => { window.sent = data.url; } : undefined);
            set("clipboard", how === "clipboard" ? { writeText: async (text) => { window.sent = text; } } : undefined);

            document.addEventListener("copy", () => { window.sent = document.activeElement.value; });
        }, how);

        await enter(host, "chess", "Maya");

        const code = await roomCode(host);

        await host.getByRole("button", { name: how === "share" ? "Share link" : "Copy link" }).click();
        if (how !== "share") await expect(host.locator("#toast")).toHaveText("Link copied, send it to your friends");

        const link = await host.evaluate(() => window.sent);

        expect(new URL(link).search).toBe(`?room=${code}`);

        await guest.goto(link);
        await expect(guest.getByLabel("Room code")).toHaveValue(code);
        await guest.getByLabel("Nickname").fill("Kofi");
        await guest.getByRole("button", { name: "Join room" }).click();
        await expect(guest.locator(".lobby__title")).toHaveText("Chess");

        // a refresh keeps the seat and does not ask again
        await guest.reload();
        await expect(guest.locator(".seat:not(.seat--open)")).toHaveText(["Mayahost", "Kofiyou"]);
        expect(new URL(guest.url()).search).toBe("");

        expect(errors).toEqual([]);
    });
}

test("a link does not take away a seat, it waits until the player leaves", async ({ browser, contextOptions }) => {
    const host = await newPlayer(browser, contextOptions, errors);
    const guest = await newPlayer(browser, contextOptions, errors);

    await enter(host, "chess", "Maya");
    await enter(guest, "ludo", "Kofi");

    const code = await roomCode(host);

    await guest.goto(`/?room=${code}`);
    await expect(guest.locator(".lobby__title")).toHaveText("Ludo");
    await guest.getByRole("button", { name: "Leave room" }).click();
    await expect(guest.getByLabel("Room code")).toHaveValue(code);

    await guest.goBack();
    await expect(guest.locator(".box")).toHaveCount(14);

    // something that is no code is ignored
    await guest.goto("/?room=<b>nope");
    await expect(guest.locator(".box")).toHaveCount(14);

    expect(errors).toEqual([]);
});
