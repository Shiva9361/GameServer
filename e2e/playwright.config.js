import { availableParallelism } from "node:os";
import { defineConfig, devices } from "@playwright/test";

const port = process.env.PORT ?? "8197";

// BASE_URL tests a server that is already running, for example the docker image
const baseURL = process.env.BASE_URL ?? `http://127.0.0.1:${port}`;

export default defineConfig({
    testDir: ".",
    fullyParallel: true,
    workers: Math.max(2, Math.min(8, Math.floor(availableParallelism() / 2))),
    timeout: 60_000,
    reporter: [["list"]],
    use: { baseURL, trace: "retain-on-failure", reducedMotion: "no-preference" },
    projects: [
        { name: "desktop", use: { ...devices["Desktop Chrome"], viewport: { width: 1280, height: 800 } } },
        { name: "phone", use: { ...devices["Pixel 7"], viewport: { width: 360, height: 740 } } },
    ],
    webServer: process.env.BASE_URL
        ? undefined
        : { command: "go run .", cwd: "..", env: { SERVER_PORT: port }, url: `${baseURL}/healthz`, timeout: 120_000, reuseExistingServer: false },
});
