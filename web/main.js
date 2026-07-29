// main.js

import {App} from "./app.js";
import {API} from "./api.js";

const root = document.getElementById("app-root");

const app = new App(root,API);

await app.start();