// Plays by clicking on whatever the page offers, so a move the server allows but the page does not show gets a game stuck.
// Returns whether there was something to do.

const pick = (list) => list[Math.floor(Math.random() * list.length)];

async function clickOne(page, selector) {
    // one evaluate instead of a locator, the board may be redrawn between finding and clicking
    return page.evaluate((query) => {
        const list = [...document.querySelectorAll(query)].filter((element) => !element.disabled && element.checkVisibility());

        list[Math.floor(Math.random() * list.length)]?.click();

        return list.length > 0;
    }, selector);
}

export async function act(page, game) {
    if (!(await page.locator(".game__panel--mine").count())) return false;

    switch (game) {
        case "ludo":
            return (await clickOne(page, ".ludo-piece--legal")) || (await clickOne(page, "#roll"));
        case "snakes":
            return clickOne(page, "#roll");
        case "uno":
            if (await clickOne(page, ".uno-card--playable")) {
                await clickOne(page, ".uno-swatch");

                return true;
            }

            return clickOne(page, pick(["#pass", "#draw"]));
        case "connect4":
            return clickOne(page, ".c4-column");
        case "reversi":
            return clickOne(page, ".cell--can");
        case "dotsboxes":
            return clickOne(page, ".db-line:not(.db-line--taken)");
        case "battleship":
            return (await clickOne(page, "#place-fleet")) || (await clickOne(page, ".bs-sea:first-child .cell--can"));
        case "checkers":
            return (await clickOne(page, ".ck-target")) || (await clickOne(page, ".ck-movable"));
        case "lucky":
            return (await clickOne(page, "#deal")) || (await clickOne(page, ".lk-target")) || (await clickOne(page, Math.random() < 0.35 ? "#hit, #stay" : "#hit"));
        case "tilework":
            return (await clickOne(page, "button.tw-line--can")) || (await clickOne(page, "button.tw-floor--can")) || (await clickOne(page, ".tw-pick"));
        case "temple":
            return (await clickOne(page, "button.tp-card--choice")) || (await clickOne(page, ".tp-target")) || (await clickOne(page, ".tp-board .cell--can")) || clickOne(page, "button.tp-card");
        case "realms":
            if (Math.random() < 0.3) await clickOne(page, "#turn");

            return (await clickOne(page, "#place, #discard")) || (await clickOne(page, ".rl-slot--can")) || (await clickOne(page, ".rl-mine .cell--can"));
        case "gems":
            if (await clickOne(page, "#buy, #take, #pass, .gm-own--return")) return true;

            if (await clickOne(page, "button.gm-card--can:not(.gm-card--on)")) return true;

            // what was picked does not lead anywhere, gems that are complete can be taken above
            if (Math.random() < 0.1 && (await clickOne(page, "#reserve"))) return true;

            return clickOne(page, Math.random() < 0.85 ? ".gm-pile:not(.gm-pile--on)" : ".gm-rows button");
        case "chess":
            if (await clickOne(page, ".ch-promotion:not([hidden]) button")) return true;

            return (await clickOne(page, ".ch-takes, .ch-target")) || (await clickOne(page, ".ch-board .cell--can"));
    }

    return false;
}
