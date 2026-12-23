import { expect } from "@playwright/test";

const NAMES = ["Maya", "Kofi", "Ines", "Tom", "Ada", "Ben", "Cleo", "Dan", "Eve", "Finn"];

// a player is a browser of their own, everything that lands in the console as an error fails the test
export async function newPlayer(browser, options, errors) {
    const context = await browser.newContext(options);

    const page = await context.newPage();

    page.on("pageerror", (err) => errors.push(`${err}`));
    page.on("console", (message) => message.type() === "error" && errors.push(message.text()));

    return page;
}

export async function enter(page, game, nickname, code) {
    await page.goto("/");

    await page.locator(`[data-game="${game}"]`).click();

    if (code) {
        await page.getByRole("tab", { name: "Join a room" }).click();
        await page.getByLabel("Room code").fill(code);
    }

    await page.getByLabel("Nickname").fill(nickname);

    await page.getByRole("button", { name: code ? "Join room" : "Create room" }).click();

    await expect(page.getByRole("button", { name: "Leave room" })).toBeVisible();
}

export async function roomCode(page) {
    return (await page.locator(".tiles").getAttribute("aria-label")).replace("Room code ", "").replaceAll(" ", "");
}

export async function startGame(browser, options, game, count, errors) {
    const pages = [];

    for (let i = 0; i < count; i++) {
        const page = await newPlayer(browser, options, errors);

        await enter(page, game, NAMES[i], i ? await roomCode(pages[0]) : undefined);

        pages.push(page);
    }

    await pages[0].getByRole("button", { name: "Start game" }).click();

    for (const page of pages) await expect(page.locator(".game__players .player")).toHaveCount(count);

    return pages;
}
