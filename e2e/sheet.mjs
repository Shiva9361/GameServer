// Puts screenshots next to each other: node sheet.mjs <out.png> <width of each> <columns> <files...>
import { readFileSync } from "node:fs";
import { chromium } from "@playwright/test";

const [out, width, columns, ...files] = process.argv.slice(2);

const browser = await chromium.launch();

const page = await browser.newPage({ viewport: { width: columns * (Number(width) + 12) + 12, height: 400 } });

const images = files.map((file) => `<img width="${width}" src="data:image/png;base64,${readFileSync(file, "base64")}">`);

await page.setContent(`<body style="margin:12px;display:grid;gap:12px;align-items:start;background:#888;grid-template-columns:repeat(${columns},max-content)">${images.join("")}`);

await page.screenshot({ path: out, fullPage: true });

await browser.close();
