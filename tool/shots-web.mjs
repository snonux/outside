// Pictures of the web page for the README, and a walk through it that
// fails when something breaks: node tool/shots-web.mjs URL PASSWORD DIR.
// The server has to run against the made-up services (just fake).
import { createRequire } from "node:module";
const { chromium } = createRequire(import.meta.url)("playwright");
const [url, password, dir] = process.argv.slice(2);

const browser = await chromium.launch();
const errors = [];
async function open(options) {
	const page = await (await browser.newContext({ deviceScaleFactor: 2, ...options })).newPage();
	page.on("pageerror", (e) => errors.push(String(e)));
	page.on("console", (m) => { if (m.type() === "error" && !/401/.test(m.text())) errors.push(m.text()); });
	await page.goto(url);
	await page.fill("input[type=password]", password);
	await page.click("text=Sign in");
	return page;
}
// The weather of the place before is on the page until the new one is
// there, so waiting for the weather alone would be too short.
async function shows(page, name) {
	await page.waitForSelector("dialog", { state: "detached" });
	await page.waitForSelector(`.tabs [aria-current=page]:has-text("${name}")`);
	await page.waitForSelector(".now");
}
async function add(page, name) {
	await page.fill("input[type=search]", name);
	await page.click(`.found button:has-text("${name}")`);
	await shows(page, name);
}
const wide = await open({ viewport: { width: 1100, height: 900 } });
await wide.waitForSelector(".top");
if (await wide.locator(".empty").count()) await add(wide, "Sofia");
for (const name of ["London", "Lisbon", "Reykjavik"]) {
	if (await wide.locator(`.tabs >> text=${name}`).count()) continue;
	await wide.keyboard.press("p");
	await add(wide, name);
}
await wide.click(".tabs >> text=Sofia");
await wide.waitForSelector(".alert");
await wide.screenshot({ path: `${dir}/web-page.png` });
await wide.click(".hour >> nth=3");
await wide.click(".day >> nth=2");
await wide.click(".air summary");
await wide.evaluate(() => scrollTo(0, 0)); // the bar on top sticks to where one has scrolled
await wide.screenshot({ path: `${dir}/web-open.png`, fullPage: true });
await wide.click("text=Devices on the map");
await wide.waitForSelector(".sign");
await wide.waitForFunction(() => [...document.querySelectorAll(".ground img")].every((i) => i.complete && i.naturalWidth > 0));
await wide.click('.sign[aria-label^="Sensor 102"]');
await wide.waitForSelector("text=Use it for Sofia");
await wide.screenshot({ path: `${dir}/web-map.png` });
await wide.click("text=Use it for Sofia");
await wide.click("text=Stop using it for Sofia"); // and back, for the other pictures
await wide.keyboard.press("Escape");
await wide.click(".alert");
await wide.waitForSelector("text=Stay away from tall trees");
await wide.keyboard.press("Escape");
await wide.keyboard.press("p");
await wide.click('[aria-label="Remove Lisbon"]');
await wide.click("text=Undo");
await wide.waitForSelector(".places >> text=Lisbon");
await wide.fill("input[type=search]", "lozenets");
await wide.click("text=Search streets and districts");
await wide.waitForSelector("text=OpenStreetMap contributors");
await wide.click('.found button:has-text("Lozenets")');
await shows(wide, "Lozenets");
await wide.keyboard.press("p");
await wide.click('[aria-label="Rename Lozenets"]');
await wide.fill('[aria-label="Name"]', "Home");
await wide.click("text=Save");
await wide.click('[aria-label="Remove Home"]'); // as it was, for the picture
await wide.waitForSelector("text=Home removed");
await wide.keyboard.press("Escape");
await wide.click(".tabs >> text=Sofia");
await shows(wide, "Sofia");
await wide.keyboard.press("p");
await wide.waitForSelector(".places");
await wide.screenshot({ path: `${dir}/web-places.png` });
await wide.keyboard.press("Escape");

const phone = await open({ viewport: { width: 400, height: 860 }, colorScheme: "dark" });
await phone.waitForSelector(".now");
await phone.screenshot({ path: `${dir}/web-phone.png` });
await phone.click('[aria-label="Settings"]');
await phone.click(".themes >> text=Aurora");
await phone.screenshot({ path: `${dir}/web-themes.png` });
await browser.close();
if (errors.length) {
	console.error(errors.join("\n"));
	process.exit(1);
}
