import assert from "node:assert/strict";
import test from "node:test";
import { added, idOf, merged, moved, removed, renamed, restored, shown } from "../dist/places.js";

const list = () => ["A", "B", "C", "D"].map((name, i) => ({ id: idOf(i, 0), name, lat: i, lon: 0, pos: i + 1, updated: 100 }));
const names = (all) => shown(all).map((p) => p.name).join("");

test("an id is the coordinates to two decimals, without a minus nought", () => {
	assert.equal(idOf(-0.001, 23.324), "0.00,23.32");
	assert.equal(idOf(42.7, -5), "42.70,-5.00");
});

test("moving", () => {
	for (const [from, to, want] of [[0, 3, "BCDA"], [3, 0, "DABC"], [1, 2, "ACBD"], [2, 1, "ACBD"], [1, 9, "ABCD"], [2, 2, "ABCD"]]) {
		assert.equal(names(merged(list(), moved(list(), from, to, 200))), want);
	}
	let all = list(); // the numbers between two neighbours run out
	for (let i = 0; i < 200; i++) {
		const before = names(all);
		all = merged(all, moved(all, 2, 1, 200 + i));
		assert.notEqual(names(all), before);
	}
});

test("removing, bringing back, adding", () => {
	let all = list();
	const a = all[0];
	all = merged(all, [removed(all, a, 50)]); // a clock that is behind
	assert.equal(names(all), "BCD");
	assert.equal(all.find((p) => p.id === a.id).updated, 101);
	all = merged(all, [restored(all, a, 50)]);
	assert.equal(names(all), "ABCD");
	const e = added(all, { name: "E", region: "", country: "", lat: 9, lon: 9 }, 300);
	assert.equal(names(merged(all, [e])), "ABCDE");
	assert.equal(added(all, { name: "again", lat: 1.001, lon: 0 }, 300), all.find((p) => p.name === "B"));
});

test("renaming keeps the place and fits what the server takes", () => {
	const all = list();
	const p = renamed(all, all[1], "  My\nhome ", 50);
	assert.deepEqual([p.name, p.id, p.updated], ["My home", all[1].id, 101]);
	assert.equal(renamed(all, all[1], " \n", 200), null);
	assert.equal(renamed(all, all[1], "B", 200), null);
	assert.ok(new TextEncoder().encode(renamed(all, all[1], "𓀀".repeat(99), 200).name).length <= 200);
});
