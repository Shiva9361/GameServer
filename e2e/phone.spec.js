import { expect, test } from "@playwright/test";
import { act } from "./bot.js";
import { enter, newPlayer, startGame } from "./helpers.js";

test.beforeEach(({}, info) => test.skip(info.project.name !== "phone", "only for phones"));

const games = { ludo: 4, uno: 3, chess: 2, snakes: 4, battleship: 2, connect4: 2, checkers: 2, reversi: 2, dotsboxes: 4, lucky: 4, tilework: 3, realms: 3, gems: 3, temple: 2 };

// the ones with more on the table than fits, they may scroll inside of the stage
const LONG = ["lucky", "tilework", "realms", "gems"];

// a small phone with the bars of the browser, a usual one, a large one, and lying on the side
const sizes = [[360, 616], [393, 736], [412, 915], [740, 360], [915, 412]];

for (const [game, count] of Object.entries(games)) {
    test(`${game} is a screen of its own on a phone`, async ({ browser, contextOptions }) => {
        const errors = [];
        const pages = await startGame(browser, contextOptions, game, count, errors);

        for (let i = 0; i < 12; i++) for (const page of pages) await act(page, game);

        const [page] = pages;

        for (const [width, height] of sizes) {
            await page.setViewportSize({ width, height });
            await page.waitForTimeout(150);

            const at = await page.evaluate(() => {
                const root = document.documentElement;
                const stage = document.querySelector(".game__stage");
                const box = (selector) => document.querySelector(selector).getBoundingClientRect().toJSON();

                return {
                    page: [root.scrollWidth - root.clientWidth, root.scrollHeight - root.clientHeight],
                    stage: [stage.scrollWidth - stage.clientWidth, stage.scrollHeight - stage.clientHeight],
                    panel: box(".game__panel"),
                    room: box(".game__stage"),
                    buttons: [...document.querySelectorAll(".game__panel button")].map((button) => button.getBoundingClientRect().toJSON()),
                };
            });

            const size = `${width}x${height}`;

            expect(at.page, `${size}, the page does not scroll`).toEqual([0, 0]);
            expect(at.stage[0], `${size}, the board does not scroll sideways`).toBeLessThanOrEqual(0);
            if (!LONG.includes(game)) expect(at.stage[1], `${size}, the whole board is visible`).toBeLessThanOrEqual(0);
            expect(at.panel.bottom, `${size}, the panel is on the screen`).toBeLessThan(height + 1);
            expect(at.room.height, `${size}, there is room for the board`).toBeGreaterThan(height * 0.35);

            for (const button of at.buttons) {
                expect(button.height, `${size}, a button is big enough for a finger`).toBeGreaterThanOrEqual(44);
                expect(button.bottom, `${size}, a button is on the screen`).toBeLessThan(height + 1);
            }
        }

        expect(errors).toEqual([]);
    });
}

test("the board stays where it is from turn to turn", async ({ browser, contextOptions }) => {
    for (const [game, board] of Object.entries({ ludo: ".ludo-board", chess: ".ch-board", reversi: ".rv-board", temple: ".tp-board", snakes: ".sl-board" })) {
        const pages = await startGame(browser, contextOptions, game, 2, []);

        const tops = new Set();

        await pages[0].waitForTimeout(400); // the screen slides in

        for (let i = 0; i < 12; i++) {
            for (const page of pages) await act(page, game);

            if (await pages[0].locator(".result").count()) break;

            tops.add((await pages[0].locator(board).boundingBox()).y);
        }

        expect(Math.max(...tops) - Math.min(...tops), game).toBeLessThan(1.5);

        for (const page of pages) await page.context().close();
    }
});

test("a domino can be placed without scrolling", async ({ browser, contextOptions }) => {
    const pages = await startGame(browser, contextOptions, "realms", 2, []);

    for (const page of pages) await page.setViewportSize({ width: 360, height: 616 });

    for (let i = 0; i < 30; i++) {
        for (const page of pages) {
            await act(page, "realms");

            const cut = await page.locator(".rl-mine .rl-realm").evaluate((realm) => realm.offsetHeight - document.querySelector(".game__stage").clientHeight);

            expect(cut).toBeLessThanOrEqual(0);

            // whatever has to be tapped next is in sight, also after tapping fast
            if (await page.locator("#turn").count()) await expect(page.locator(".rl-mine")).toBeInViewport({ ratio: 0.98 });
            else if (await page.locator(".rl-slot--can").count()) await expect(page.locator(".rl-slot--can").first()).toBeInViewport({ ratio: 0.9 });
        }
    }
});

test("the room fits however the phone is held", async ({ browser, contextOptions }) => {
    const page = await newPlayer(browser, contextOptions, []);

    await enter(page, "uno", "A nickname with 18");

    for (const [width, height] of sizes) {
        await page.setViewportSize({ width, height });

        const outside = await page.locator(".panel").evaluate((panel) => panel.scrollWidth - panel.clientWidth);

        expect(outside, `${width}x${height}`).toBeLessThanOrEqual(0);
    }

    await page.setViewportSize({ width: 360, height: 616 });
    await expect(page.getByRole("button", { name: "Start game" })).toBeInViewport({ ratio: 1 });
});

test("the buttons of the forms are at the bottom, and below the fields when the keyboard is open", async ({ browser, contextOptions }) => {
    const page = await newPlayer(browser, contextOptions, []);

    const open = {
        code: () => page.getByRole("button", { name: "Join with code" }).click(),
        game: async () => {
            await page.locator('[data-game="ludo"]').click();
            await page.getByRole("tab", { name: "Join a room" }).click();
        },
    };

    for (const [name, go] of Object.entries(open)) {
        await page.setViewportSize({ width: 360, height: 616 });
        await page.goto("/");
        await go();
        await page.waitForTimeout(400); // the screen slides in

        const back = await page.getByRole("button", { name: "Back to games" }).boundingBox();

        expect(back.y + back.height, name).toBeGreaterThan(616 - 24);
        expect(back.y + back.height, name).toBeLessThan(617);

        await page.setViewportSize({ width: 360, height: 330 });

        const field = await page.getByLabel("Room code").boundingBox();
        const join = await page.getByRole("button", { name: "Join room" }).boundingBox();

        expect(join.y, name).toBeGreaterThanOrEqual(field.y + field.height);
    }
});

test("the back button goes to the list and does not give up a game by accident", async ({ browser, contextOptions }) => {
    const [one, two] = await startGame(browser, contextOptions, "reversi", 2, []);

    await one.goBack();
    await expect(one.locator("#toast")).toHaveText("Press back again to give up and leave");
    await expect(one.locator(".rv-board")).toBeVisible();
    await expect(two.locator(".result")).toHaveCount(0);

    await one.goBack();
    await expect(one.locator(".box")).toHaveCount(14);
    await expect(two.locator(".result")).toHaveText("You win");

    // a form is just closed, a room asks first
    await one.locator('[data-game="chess"]').click();
    await expect(one.getByLabel("Nickname")).toBeVisible();
    await one.goBack();
    await expect(one.locator(".box")).toHaveCount(14);

    const other = await newPlayer(browser, contextOptions, []);
    await enter(other, "chess", "Ines");
    await other.goBack();
    await expect(other.locator("#toast")).toHaveText("Press back again to leave the room");
    await expect(other.locator(".seats")).toBeVisible();
    await other.goBack();
    await expect(other.locator(".box")).toHaveCount(14);
});

test("it can be put on the home screen", async ({ page }) => {
    await page.goto("/");

    const href = await page.locator('link[rel="manifest"]').getAttribute("href");
    const response = await page.request.get(`/${href}`);

    expect(response.headers()["content-type"]).toBe("application/manifest+json");

    const manifest = await response.json();

    expect(manifest.display).toBe("standalone");

    for (const icon of manifest.icons) expect((await page.request.get(`/${icon.src}`)).headers()["content-type"]).toBe("image/png");
});
