// dom.js
//
// Text always goes through text nodes, so nicknames never have to be escaped. Only pass html that is written in the code.

export function h(tag, props = {}, ...children) {
    const element = document.createElement(tag);

    for (const [key, value] of Object.entries(props)) {
        if (value === null || value === undefined || value === false) continue;

        if (key === "class") element.className = value;
        else if (key === "html") element.innerHTML = value;
        else if (key.startsWith("on")) element.addEventListener(key.slice(2), value);
        else if (key === "style") {
            for (const [name, style] of Object.entries(value)) element.style.setProperty(name, style);
        } else element.setAttribute(key, value === true ? "" : value);
    }

    if (tag === "button" && !props.type) element.type = "button";

    element.append(...children.flat().filter((child) => child !== null && child !== undefined && child !== false));

    return element;
}

// a board made of buttons, so that it works with a keyboard too. The squares are returned as cells[row][col]
export function squareGrid(rows, cols, { className, label, onPick, flipped = false }) {
    const cells = Array.from({ length: rows }, () => []);

    const order = [...Array(rows * cols).keys()];

    if (flipped) order.reverse();

    const element = h("div", { class: className, style: { "--rows": rows, "--cols": cols } });

    for (const index of order) {
        const row = Math.floor(index / cols);
        const col = index % cols;

        const cell = h("button", { class: "cell", "aria-label": label(row, col), onclick: () => onPick(row, col) });

        cells[row][col] = cell;

        element.append(cell);
    }

    element.addEventListener("keydown", (event) => moveFocus(event, element, cols));

    return { element, cells };
}

function moveFocus(event, grid, cols) {
    const step = { ArrowLeft: -1, ArrowRight: 1, ArrowUp: -cols, ArrowDown: cols }[event.key];

    if (!step) return;

    const cells = [...grid.children];

    const at = cells.indexOf(document.activeElement);

    if (at < 0) return;

    event.preventDefault();

    if (Math.abs(step) === 1 && Math.floor(at / cols) !== Math.floor((at + step) / cols)) return;

    cells[at + step]?.focus();
}

export const calm = () => matchMedia("(prefers-reduced-motion: reduce)").matches;

export const sentence = (text) => (text ? text[0].toUpperCase() + text.slice(1) : "");
