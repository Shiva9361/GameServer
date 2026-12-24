// renderer.js

import { h, squareGrid } from "../../../dom.js";

export const SIDES = ["red", "blue"];

const SHADES = { red: ["#cf4f3c", "#9c3526"], blue: ["#4a82c4", "#335f94"] };

export function piece(side, master) {
    const [fill, dark] = SHADES[side];

    const body = master ? "M12 54c0-10 6-14 8-28h20c2 14 8 18 8 28z" : "M15 54c0-9 6-12 8-24h14c2 12 8 15 8 24z";

    const head = master
        ? `<path d="M10 25c8-3 12-6 20-15 8 9 12 12 20 15-6 4-34 4-40 0z" fill="${dark}"/><circle cx="30" cy="9" r="4" fill="#e0b04c"/>`
        : `<circle cx="30" cy="22" r="10" fill="${fill}"/>`;

    return `<svg viewBox="0 0 60 60" aria-hidden="true">
        <ellipse cx="30" cy="54" rx="20" ry="4" fill="#000" opacity="0.25"/>
        <path d="${body}" fill="${fill}" stroke="#f0e6d2" stroke-width="2" stroke-linejoin="round"/>
        <path d="M34 30c1 12 6 15 8 23h6c0-9-8-13-9-24z" fill="${dark}"/>${head}</svg>`;
}

// the squares a card reaches, seen by whoever holds it
function pattern(steps) {
    const marks = steps.map(({ forward, right }) => `<rect x="${(right + 2) * 20 + 2}" y="${(2 - forward) * 20 + 2}" width="16" height="16" rx="3" fill="#8c5a2b"/>`).join("");

    const grid = Array.from({ length: 25 }, (_, i) => `<rect x="${(i % 5) * 20 + 2}" y="${Math.floor(i / 5) * 20 + 2}" width="16" height="16" rx="3" fill="#d9c9a6"/>`).join("");

    return `<svg viewBox="0 0 100 100" aria-hidden="true">${grid}${marks}<rect x="42" y="42" width="16" height="16" rx="3" fill="#2a231a"/></svg>`;
}

function words(steps) {
    const say = (n, plus, minus) => (n ? `${Math.abs(n)} ${n > 0 ? plus : minus}` : "");

    return steps.map(({ forward, right }) => [say(forward, "forward", "back"), say(right, "right", "left")].filter(Boolean).join(" ")).join(", ");
}

export class Board {
    constructor(stage, seat, { onSquare, onCard }) {
        this.seat = seat;
        this.onCard = onCard;

        const { element, cells } = squareGrid(5, 5, { className: "squares tp-board", label: (row, col) => `Row ${row + 1}, column ${col + 1}`, onPick: onSquare, flipped: seat === 1 });

        this.cells = cells;

        cells[4][2].classList.add("tp-temple");
        cells[0][2].classList.add("tp-temple");

        this.theirs = h("div", { class: "tp-hand tp-hand--theirs", "aria-label": "Cards of the other side" });
        this.spare = h("div", { class: "tp-hand tp-hand--spare", "aria-label": "Next card" });
        this.mine = h("div", { class: "tp-hand tp-hand--mine", "aria-label": "Your cards" });

        stage.append(h("div", { class: "tp" }, this.theirs, this.spare, this.mine, element));
    }

    render(view, { moves, card, from, choices, canPick }) {
        const same = (a, row, col) => a && a.row === row && a.col === col;

        this.cells.forEach((line, row) =>
            line.forEach((cell, col) => {
                const value = view.board[row][col];

                const canGo = from && moves.some((move) => same(move.to, row, col) && same(move.from, from.row, from.col));

                cell.classList.toggle("tp-target", !!canGo);
                cell.classList.toggle("tp-from", !!same(from, row, col));
                cell.classList.toggle("tp-last", !!view.lastMove && (same(view.lastMove.from, row, col) || !!same(view.lastMove.to, row, col)));
                cell.classList.toggle("cell--can", !!canGo || moves.some((move) => same(move.from, row, col)));

                if (cell.dataset.piece !== String(value)) {
                    cell.dataset.piece = value;

                    cell.innerHTML = value ? piece(SIDES[value > 2 ? 1 : 0], value % 2 === 0) : "";
                }

                const what = value ? `, ${SIDES[value > 2 ? 1 : 0]} ${value % 2 ? "student" : "master"}` : "";

                cell.setAttribute("aria-label", `Row ${row + 1}, column ${col + 1}${what}`);
            }),
        );

        const show = (item, mine) => {
            const usable = mine && canPick && (view.mustPass || !choices || choices.some((move) => move.card === item.id));

            return h(
                mine ? "button" : "div",
                {
                    class: `tp-card${card === item.id ? " tp-card--on" : ""}${choices && usable ? " tp-card--choice" : ""}`,
                    disabled: mine && !usable,
                    title: words(item.steps),
                    "aria-label": `${item.name}: ${words(item.steps)}`,
                    onclick: mine ? () => this.onCard(item.id) : null,
                },
                h("span", { class: "tp-card__name" }, item.name),
                h("span", { class: "tp-card__steps", html: pattern(item.steps) }),
            );
        };

        this.mine.replaceChildren(...view.players[this.seat].hand.map((item) => show(item, true)));
        this.theirs.replaceChildren(...view.players[1 - this.seat].hand.map((item) => show(item, false)));
        this.spare.replaceChildren(h("span", { class: "tp-spare__label" }, "Next card"), show(view.spare, false));
    }
}
