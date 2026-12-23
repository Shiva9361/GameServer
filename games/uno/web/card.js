// card.js
//
// Cards are drawn from the {color, value} the server sends, there are no image files.

export const COLOURS = ["red", "yellow", "green", "blue", "wild"];

const VALUE_ORDER = [
    "0", "1", "2", "3", "4", "5", "6", "7", "8", "9",
    "skip", "reverse", "draw2", "wild", "wild4",
];

const ICON_ATTRS = `viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="3" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"`;

const ICONS = {
    skip: `<svg class="uno-icon" ${ICON_ATTRS}><circle cx="12" cy="12" r="8.5"/><path d="M6 18 18 6"/></svg>`,

    reverse: `<svg class="uno-icon" ${ICON_ATTRS}><path d="M4 8h14M14 4l4 4-4 4"/><path d="M20 16H6M10 12l-4 4 4 4"/></svg>`,

    // the four colours, in the same order as COLOURS
    wild: `<svg class="uno-icon" viewBox="0 0 24 24" aria-hidden="true">
        <path d="M12 12V2a10 10 0 0 1 10 10Z" fill="#cf4f3c"/>
        <path d="M12 12h10a10 10 0 0 1-10 10Z" fill="#e5b43f"/>
        <path d="M12 12v10A10 10 0 0 1 2 12Z" fill="#4f9457"/>
        <path d="M12 12H2A10 10 0 0 1 12 2Z" fill="#4a82c4"/>
    </svg>`,
};

// what is printed in the middle of the card and in its corners
function symbol(card) {
    switch (card.value) {
        case "skip":
            return ICONS.skip;
        case "reverse":
            return ICONS.reverse;
        case "draw2":
            return "+2";
        case "wild":
            return ICONS.wild;
        case "wild4":
            return `${ICONS.wild}<span class="uno-plus">+4</span>`;
        default:
            return card.value;
    }
}

export function describeCard(card) {
    const names = { skip: "skip", reverse: "reverse", draw2: "draw two", wild: "wild", wild4: "wild draw four" };

    const value = names[card.value] ?? card.value;

    return card.color === "wild" ? value : `${card.color} ${value}`;
}

export function cardElement(card, tag = "div") {
    const element = document.createElement(tag);

    element.className = `uno-card uno-card--${card.color}`;

    if (tag === "button") element.type = "button";

    element.setAttribute("aria-label", describeCard(card));

    element.innerHTML = `
        <span class="uno-card__corner uno-card__corner--top">${symbol(card)}</span>
        <span class="uno-card__symbol">${symbol(card)}</span>
        <span class="uno-card__corner uno-card__corner--bottom">${symbol(card)}</span>
    `;

    return element;
}

export function cardBack() {
    const element = document.createElement("div");

    element.className = "uno-card uno-card--back";

    element.innerHTML = `<span class="uno-card__symbol">UNO</span>`;

    return element;
}

// hand order for display: by colour, then by value
export function compareCards(a, b) {
    const byColour = COLOURS.indexOf(a.color) - COLOURS.indexOf(b.color);

    if (byColour !== 0) return byColour;

    return VALUE_ORDER.indexOf(a.value) - VALUE_ORDER.indexOf(b.value);
}
