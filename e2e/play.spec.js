import { expect, test } from "@playwright/test";
import { act } from "./bot.js";
import { startGame } from "./helpers.js";

const errors = [];

test.beforeEach(() => errors.splice(0));

async function fitsTheScreen(page) {
    const extra = await page.evaluate(() => document.documentElement.scrollWidth - document.documentElement.clientWidth);

    expect(extra, "the page scrolls sideways").toBeLessThanOrEqual(0);
}

async function playOut(pages, game, until = async () => false) {
    const over = pages[0].locator(".result");

    let idle = 0;

    while (!(await over.count()) && !(await until())) {
        let acted = false;

        for (const page of pages) acted = (await act(page, game)) || acted;

        idle = acted ? 0 : idle + 1;

        // a view can be on its way, but not for this long
        expect(idle, "nobody can do anything").toBeLessThan(60);

        if (!acted) await pages[0].waitForTimeout(50);
    }
}

const games = { ludo: 2, uno: 3, snakes: 4, battleship: 2, connect4: 2, checkers: 2, reversi: 2, dotsboxes: 3, lucky: 4, tilework: 3, realms: 3, gems: 3, temple: 2 };

for (const [game, count] of Object.entries(games)) {
    test(`${game} from start to finish`, async ({ browser, contextOptions }) => {
        test.setTimeout(120_000);

        const pages = await startGame(browser, contextOptions, game, count, errors);

        for (const page of pages) await fitsTheScreen(page);

        // everybody loses the page once along the way
        let turns = 0;

        await playOut(pages, game, async () => {
            if (++turns === 5) {
                for (const page of pages) {
                    await page.reload();
                    await expect(page.locator(".game__players .player")).toHaveCount(count);
                }
            }

            return false;
        });

        const results = [];

        for (const page of pages) {
            await expect(page.locator(".result")).toBeVisible();
            await fitsTheScreen(page);
            results.push(await page.locator(".result").textContent());
        }

        // one winner and the others know who it is, or a draw for everybody
        const winners = results.filter((text) => text === "You win").length;
        const others = new Set(results.filter((text) => text !== "You win"));

        expect(others.size).toBe(1);
        expect(winners).toBe([...others][0] === "It is a draw" ? 0 : 1);

        await pages[0].getByRole("button", { name: "Back to games" }).click();
        await expect(pages[0].locator(".box")).toHaveCount(14);

        expect(errors).toEqual([]);

        for (const page of pages) await page.context().close();
    });
}

test("chess, the fastest checkmate", async ({ browser, contextOptions }) => {
    const pages = await startGame(browser, contextOptions, "chess", 2, errors);

    const isWhite = (await pages[0].locator(".status").textContent()).includes("white");

    const [white, black] = isWhite ? pages : [pages[1], pages[0]];

    const move = async (page, from, to) => {
        await expect(page.locator(".game__panel--mine")).toBeVisible();
        await page.locator(`.ch-board .cell[aria-label^="${from}"]`).click();
        await page.locator(`.ch-board .cell[aria-label^="${to}"]`).click();
        await expect(page.locator(".game__panel--mine")).toHaveCount(0);
    };

    await move(white, "f2", "f3");
    await move(black, "e7", "e5");
    await move(white, "g2", "g4");
    await move(black, "d8", "h4");

    await expect(black.locator(".result")).toHaveText("You win");
    await expect(white.locator(".result__reason")).toHaveText("Checkmate");
    await expect(white.locator(".ch-check")).toHaveAttribute("aria-label", "e1, white king");

    expect(errors).toEqual([]);
});

test("chess, many random moves and then a draw by agreement", async ({ browser, contextOptions }) => {
    const pages = await startGame(browser, contextOptions, "chess", 2, errors);

    let turns = 0;

    await playOut(pages, "chess", async () => ++turns > 60);

    for (const page of pages) await fitsTheScreen(page);

    if (await pages[0].locator(".result").count()) return; // it happens

    await pages[0].getByRole("button", { name: "Offer draw" }).click();
    await pages[1].getByRole("button", { name: "Accept" }).click();

    for (const page of pages) await expect(page.locator(".result")).toHaveText("It is a draw");

    expect(errors).toEqual([]);
});

test("battleship, a fleet can be moved and turned before it is placed", async ({ browser, contextOptions }) => {
    const [page, other] = await startGame(browser, contextOptions, "battleship", 2, errors);

    const mine = page.locator(".bs-sea").last();
    const ship = mine.locator(".bs-ship--selected");

    const place = async () => ship.evaluate((e) => [e.style.getPropertyValue("--row"), e.style.getPropertyValue("--col"), e.classList.contains("bs-ship--vertical")].join());

    // shuffle until the top left corner is free for the carrier either way
    await expect(async () => {
        await page.getByRole("button", { name: "Shuffle" }).click();
        if (!(await ship.getAttribute("class")).includes("vertical")) await page.getByRole("button", { name: "Turn" }).click();
        await mine.getByRole("button", { name: "A1", exact: true }).click({ timeout: 500 });
        expect(await place()).toBe("0,0,true");
        await page.getByRole("button", { name: "Turn" }).click();
        expect(await place()).toBe("0,0,false");
    }).toPass({ intervals: [10], timeout: 30_000 });

    await page.getByRole("button", { name: "Ready" }).click();

    // the ships that were sent are the ships that are shown, and the opponent does not get to see them
    await expect(mine.locator(".bs-ship")).toHaveCount(5);
    await expect(mine.getByRole("button", { name: "A5, ship" })).toBeVisible();

    await act(other, "battleship");

    await expect(other.locator(".bs-sea").first().locator(".cell")).toHaveCount(100);
    await expect(other.locator(".bs-sea").first().locator(".bs-ship")).toHaveCount(0);

    expect(errors).toEqual([]);
});
