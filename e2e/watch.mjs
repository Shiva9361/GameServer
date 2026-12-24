// Opens a browser window with a tab for every game and lets bots play them slowly, to look at:
//   node watch.mjs [url] [milliseconds between moves] [only this game]
// Closing the window stops it.
import { chromium } from "@playwright/test";
import { act } from "./bot.js";
import { enter, roomCode } from "./helpers.js";

const [url = "http://127.0.0.1:8080", pace = "1200", only] = process.argv.slice(2);

const games = { ludo: 4, uno: 4, chess: 2, snakes: 4, battleship: 2, connect4: 2, checkers: 2, reversi: 2, dotsboxes: 3, lucky: 4, tilework: 3, realms: 3, gems: 3, temple: 2 };
const names = ["You", "Kofi", "Ines", "Tom"];

const sleep = (ms) => new Promise((done) => setTimeout(done, ms));

const visible = await chromium.launch({ headless: false, args: ["--start-maximized"] });
const hidden = await chromium.launch();

let closing = false;

const stop = async () => {
    closing = true;
    await hidden.close();
    await visible.close();
};

visible.on("disconnected", stop);

// no fixed viewport, the page follows the size of the window
const window = await visible.newContext({ baseURL: url, viewport: null });

window.on("close", stop);

async function play(page, game, count) {
    const others = await hidden.newContext({ baseURL: url });

    try {
        await enter(page, game, names[0]);

        const pages = [page];

        for (let i = 1; i < count; i++) {
            const other = await others.newPage();

            await enter(other, game, names[i], await roomCode(page));

            pages.push(other);
        }

        await page.getByRole("button", { name: "Start game" }).click();
        await page.locator(".game__players .player").first().waitFor();
        await page.evaluate((title) => (document.title = title), game);

        while (!(await page.locator(".result").count())) {
            for (const each of pages) if (await act(each, game)) await sleep(Number(pace));

            await sleep(50);
        }

        console.log(`${game}: ${await page.locator(".result").textContent()}`);

        await sleep(10_000);
        await page.getByRole("button", { name: "Back to games" }).click();
    } finally {
        await others.close().catch(() => {});
    }
}

const tabs = [];

for (const game of Object.keys(games).filter((id) => !only || id === only)) tabs.push([game, await window.newPage()]);

await tabs[0][1].bringToFront();

await Promise.all(
    tabs.map(async ([game, page]) => {
        while (!closing && !page.isClosed()) {
            try {
                await play(page, game, games[game]);
            } catch (err) {
                if (closing || page.isClosed()) return;

                console.log(`${game}: ${err.message.split("\n")[0]}`);

                await sleep(2000);
            }
        }
    }),
);

await stop();
