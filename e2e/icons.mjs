// Draws the icons for the home screen of a phone out of web/icon.svg: node icons.mjs
import { readFileSync } from "node:fs";
import { chromium } from "@playwright/test";

const web = new URL("../web/", import.meta.url).pathname;

const svg = readFileSync(`${web}icon.svg`, "utf8");

const browser = await chromium.launch();

// android cuts a maskable icon into its own shape, so the colour goes to the edge and the die stays in the middle
for (const [name, size, maskable] of [["icon-192", 192], ["icon-512", 512], ["icon-maskable", 512, true]]) {
    const page = await browser.newPage({ viewport: { width: size, height: size } });

    const scale = maskable ? 0.8 : 1;

    await page.setContent(`<style>body{margin:0;height:100vh;display:grid;place-items:center;background:${maskable ? "#e0b04c" : "transparent"}}svg{width:${size * scale}px;display:block}</style>${svg}`);

    await page.screenshot({ path: `${web}${name}.png`, omitBackground: true });
}

await browser.close();
