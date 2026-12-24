// Screenshots of every screen for looking at: node shots.mjs <url> <folder>
import { chromium, devices } from "@playwright/test";
import { enter, startGame } from "./helpers.js";
import { act } from "./bot.js";

const [url, folder] = process.argv.slice(2);

const browser = await chromium.launch();

const sizes = {
    desktop: { baseURL: url, viewport: { width: 1280, height: 800 } },
    phone: { ...devices["Pixel 7"], baseURL: url, viewport: { width: 393, height: 736 }, deviceScaleFactor: 2 },
    small: { ...devices["Pixel 7"], baseURL: url, viewport: { width: 360, height: 616 }, deviceScaleFactor: 2 },
    side: { ...devices["Pixel 7"], baseURL: url, viewport: { width: 800, height: 360 }, deviceScaleFactor: 2 },
};

const only = process.argv.slice(4);

const games = { ludo: 4, uno: 3, chess: 2, snakes: 4, battleship: 2, connect4: 2, checkers: 2, reversi: 2, dotsboxes: 3, lucky: 4, tilework: 3, realms: 3, gems: 3, temple: 2 };

const errors = [];

await Promise.all(
    Object.entries(sizes).map(async ([size, options]) => {
        const context = await browser.newContext(options);
        const page = await context.newPage();
        await page.goto("/");
        await page.waitForLoadState("networkidle");
        await page.screenshot({ path: `${folder}/${size}-hub.png`, fullPage: true });
        await enter(page, "ludo", "Maya");
        await page.screenshot({ path: `${folder}/${size}-lobby.png` });
        await context.close();

        for (const [game, count] of Object.entries(games).filter(([id]) => !only.length || only.includes(id))) {
            const pages = await startGame(browser, options, game, count, errors);
            if (game === "battleship") await pages[0].screenshot({ path: `${folder}/${size}-battleship-placing.png` });
            for (let i = 0; i < 40; i++) for (const p of pages) await act(p, game);
            const seen = (await Promise.all(pages.map(async (p) => ((await p.locator(".game__panel--mine").count()) ? p : null)))).find(Boolean) ?? pages[0];
            await seen.waitForTimeout(500);
            await seen.screenshot({ path: `${folder}/${size}-${game}.png` });
            for (const p of pages) await p.context().close();
        }
    }),
);

console.log(errors.length ? errors : "no console errors");

await browser.close();
