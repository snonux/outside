import assert from "node:assert/strict";
import { readFileSync, readdirSync } from "node:fs";
import test from "node:test";

const root = new URL("../../", import.meta.url);
const themes = JSON.parse(readFileSync(new URL("shared/themes.json", root)));

test("every colour the styles use is a role of the themes", () => {
	const css = readFileSync(new URL("web/static/style.css", root), "utf8");
	const own = ["h", "at", "from", "to", "w", "ground", "ink", "dot"];
	for (const [, name] of css.matchAll(/var\(--([a-z_]+)/g)) {
		assert.ok(own.includes(name) || themes.roles.includes(name), name);
	}
	assert.deepEqual(new Set(themes.roles), new Set(Object.keys(themes.themes[0].colors)));
});

test("no HTML is built from strings", () => {
	const src = new URL("web/src/", root);
	for (const f of readdirSync(src)) assert.doesNotMatch(readFileSync(new URL(f, src), "utf8"), /innerHTML|insertAdjacentHTML|outerHTML/, f);
});
