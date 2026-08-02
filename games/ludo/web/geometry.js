// geometry.js

// Gonna make a svg which has no borders so that it is easy 

const GRID_SIZE = 15;
const TRACK_LENGTH = 52;
const COMMON_TRACK_LENGTH = TRACK_LENGTH - 1; 
const GOAL_LENGTH = 6;

const START_INDEX = {
    red: 0,
    green: 13,
    yellow: 26,
    blue: 39,
};

function cellSize(width, height) {
    return Math.min(width, height) / GRID_SIZE;
}

function origin(width, height) {
    const size = cellSize(width, height);

    return {
        x: (width - GRID_SIZE * size) / 2,
        y: (height - GRID_SIZE * size) / 2,
        size,
    };
}

function cellCenter(col, row, width, height) {
    const { x, y, size } = origin(width, height);

    return {
        x: x + (col + 0.5) * size,
        y: y + (row + 0.5) * size,
    };
}

function cellRect(col, row, width, height) {
    const { x, y, size } = origin(width, height);

    return {
        x: x + col * size,
        y: y + row * size,
        width: size,
        height: size,
    };
}

function rotate90([c, r]) {
    return [14 - r, c];
}

function rotate(point, times) {
    while (times-- > 0)
        point = rotate90(point);

    return point;
}

function rotateList(points, times) {
    return points.map(p => rotate(p, times));
}


function line(col, row, dc, dr, length) {

    const out = [];

    for (let i = 0; i < length; i++)
        out.push([col + dc * i, row + dr * i]);

    return out;
}

const TRACK = [

    ...line(6,13,0,-1,5),

    [5,8],

    ...line(4,8,-1,0,5),

    ...line(0,7,0,-1,2),

    ...line(1,6,1,0,5),

    ...line(6,5,0,-1,6),

    [7,0],

    ...line(8,0,0,1,6),

    ...line(9,6,1,0,6),

    ...line(14,7,0,1,2),

    ...line(13,8,-1,0,5),

    ...line(8,9,0,1,6),

    [7,14],

    [6,14],
];

const RED_HOME = [
    [2,11],
    [3,11],
    [2,12],
    [3,12],
];

const RED_GOAL = [
    [7,13],
    [7,12],
    [7,11],
    [7,10],
    [7,9],
    [7,8],
];

const HOMES = {
    red: RED_HOME,
    green: rotateList(RED_HOME, 1),
    yellow: rotateList(RED_HOME, 2),
    blue: rotateList(RED_HOME, 3),
};

const GOALS = {
    red: RED_GOAL,
    green: rotateList(RED_GOAL, 1),
    yellow: rotateList(RED_GOAL, 2),
    blue: rotateList(RED_GOAL, 3),
};

function trackPosition(index, width, height) {

    const [c, r] = TRACK[index];

    return cellCenter(c, r, width, height);
}

function boardPosition(colour, progress, width, height) {

    return trackPosition(
        (START_INDEX[colour] + progress) % TRACK_LENGTH,
        width,
        height
    );
}

function homePosition(colour, piece, width, height) {

    const [c, r] = HOMES[colour][piece];

    return cellCenter(c, r, width, height);
}

function goalPosition(colour, progress, width, height) {

    const [c, r] = GOALS[colour][progress];

    return cellCenter(c, r, width, height);
}

function piecePosition(colour, piece, width, height) {

    switch (piece.state) {

        case 0:
            return homePosition(
                colour,
                piece.index,
                width,
                height
            );

        case 1:
            if (piece.progress < COMMON_TRACK_LENGTH) {
                return boardPosition(
                    colour,
                    piece.progress,
                    width,
                    height
                );
            }

            return goalPosition(
                colour,
                piece.progress - COMMON_TRACK_LENGTH,
                width,
                height
            );

        case 2:
            return goalPosition(
                colour,
                GOAL_LENGTH - 1,
                width,
                height
            );

        default:
            throw new Error(`Unknown piece state: ${piece.state}`);
    }
}

export {
    cellSize,
    origin,
    cellCenter,
    cellRect,
    rotate,
    rotateList,
    trackPosition,
    boardPosition,
    homePosition,
    goalPosition,
    piecePosition,
    TRACK_LENGTH,
    GOAL_LENGTH,
    START_INDEX,
}