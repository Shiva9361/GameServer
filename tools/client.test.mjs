// node --test tools/

import assert from "node:assert/strict";
import { test } from "node:test";
import "./resolve.mjs";

const { fits, randomFleet } = await import("../games/battleship/web/renderer.js");
const { centre } = await import("../games/snakes/web/renderer.js");
const { START_INDEX, piecePosition } = await import("../games/ludo/web/geometry.js");
const { compareCards } = await import("../games/uno/web/card.js");

const { STEPS } = await import("../games/realms/web/renderer.js");

test("a domino turns the same way as in board.go", () => {
    assert.deepEqual(STEPS, [[0, 1], [1, 0], [0, -1], [-1, 0]]);
});

test("random fleets are always legal", () => {
    for (let i = 0; i < 500; i++) {
        const fleet = randomFleet([5, 4, 3, 3, 2]);

        fleet.forEach((ship, at) => assert.ok(fits(ship, fleet.slice(0, at))));
    }
});

test("snakes and ladders goes back and forth from the bottom left", () => {
    assert.deepEqual(centre(1), { x: 50, y: 950 });
    assert.deepEqual(centre(10), { x: 950, y: 950 });
    assert.deepEqual(centre(11), { x: 950, y: 850 });
    assert.deepEqual(centre(100), { x: 50, y: 50 });
});

test("a ludo piece walks one square at a time and captures happen on the same square", () => {
    const at = (colour, progress) => piecePosition(colour, { state: 1, progress, index: 0 }, 15, 15);

    for (const colour of Object.keys(START_INDEX)) {
        for (let progress = 1; progress <= 56; progress++) {
            const a = at(colour, progress - 1);
            const b = at(colour, progress);

            // the four inner corners are passed diagonally
            assert.ok(Math.max(Math.abs(a.x - b.x), Math.abs(a.y - b.y)) <= 1.001, `${colour} jumps at ${progress}`);
        }
    }

    // red on 13 is where green starts, the same as in board.go
    const red = at("red", 13);
    const green = at("green", 0);

    assert.ok(Math.abs(red.x - green.x) < 0.001 && Math.abs(red.y - green.y) < 0.001);
});

test("uno hands are sorted by colour, then by value", () => {
    const hand = [{ color: "wild", value: "wild" }, { color: "red", value: "skip" }, { color: "blue", value: "3" }, { color: "red", value: "9" }];

    assert.deepEqual(hand.sort(compareCards).map((card) => `${card.color} ${card.value}`), ["red 9", "red skip", "blue 3", "wild wild"]);
});
