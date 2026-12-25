// Turns the .ansi files `just shots-terminal` writes into pictures:
// node tool/ansi2png.mjs DIR. Needs Playwright.
import { createRequire } from "node:module";
import { readdirSync, readFileSync } from "node:fs";
const { chromium } = createRequire(import.meta.url)("playwright");

const dir = process.argv[2];
const escape = (s) => s.replace(/&/g, "&amp;").replace(/</g, "&lt;");

// Only what lipgloss writes: true colours, bold, reset. Each character
// gets a cell of its own, so that a glyph of another width in the
// browser's font moves nothing.
function html(text) {
	let fg = "", bg = "", bold = false;
	const lines = text.split("\n").map((line) => {
		let out = "";
		for (const m of line.matchAll(/\x1b\[([\d;]*)m|([^\x1b])/gu)) {
			if (m[2] !== undefined) {
				out += `<i style="color:${fg};background:${bg};${bold ? "font-weight:700" : ""}">${escape(m[2])}</i>`;
				continue;
			}
			const n = (m[1] || "0").split(";").map(Number);
			for (let i = 0; i < n.length; i++) {
				if (n[i] === 0) [fg, bg, bold] = ["", "", false];
				if (n[i] === 1) bold = true;
				if (n[i] === 38) { fg = `rgb(${n.slice(i + 2, i + 5)})`; i += 4; }
				else if (n[i] === 48) { bg = `rgb(${n.slice(i + 2, i + 5)})`; i += 4; }
			}
		}
		return `<div>${out}</div>`;
	});
	return `<style>body{margin:0;font:15px/20px "DejaVu Sans Mono",monospace;width:max-content}div{height:20px;white-space:pre;display:flex}i{font-style:normal;width:9px;height:20px;overflow:hidden}</style>${lines.join("")}`;
}

const browser = await chromium.launch();
const page = await browser.newPage({ deviceScaleFactor: 2 });
for (const f of readdirSync(dir).filter((f) => f.endsWith(".ansi"))) {
	await page.setContent(html(readFileSync(`${dir}/${f}`, "utf8")));
	await page.locator("body").screenshot({ path: `${dir}/${f.replace(".ansi", ".png")}` });
}
await browser.close();
