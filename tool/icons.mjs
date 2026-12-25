// The Android launcher icons and the store icon from assets/logo.svg:
// node tool/icons.mjs. The launcher cuts its own shape out of the blue,
// so the adaptive icon's foreground is the drawing without its square,
// inside the middle two thirds that every launcher shows.
import { readFileSync, mkdirSync } from "node:fs";
import { createRequire } from "node:module";
import { fileURLToPath } from "node:url";
const { chromium } = createRequire(import.meta.url)("playwright");

const root = fileURLToPath(new URL("..", import.meta.url));
const logo = readFileSync(`${root}/assets/logo.svg`, "utf8");
const square = /<rect[^>]*fill="#2f7fd6"\/>/;
if (!square.test(logo)) throw new Error("assets/logo.svg has no blue square any more");
const foreground = logo.replace(square, "").replace('viewBox="0 0 64 64"', 'viewBox="-14 -15 92 92"');
const store = logo.replace('viewBox="0 0 64 64"', 'viewBox="4 4 56 56"');

const browser = await chromium.launch();
const page = await browser.newPage();
async function draw(svg, size, file) {
	mkdirSync(file.slice(0, file.lastIndexOf("/")), { recursive: true });
	await page.setViewportSize({ width: size, height: size });
	await page.setContent(`<style>body{margin:0}svg{display:block;width:${size}px;height:${size}px}</style>${svg}`);
	await page.screenshot({ path: file, omitBackground: true });
}
const res = `${root}/outside-android/android/app/src/main/res`;
for (const [name, scale] of [["mdpi", 1], ["hdpi", 1.5], ["xhdpi", 2], ["xxhdpi", 3], ["xxxhdpi", 4]]) {
	await draw(logo, 48 * scale, `${res}/mipmap-${name}/ic_launcher.png`);
	await draw(foreground, 108 * scale, `${res}/mipmap-${name}/ic_launcher_foreground.png`);
}
await draw(store, 512, `${root}/outside-android/fastlane/metadata/android/en-US/images/icon.png`);
await browser.close();
