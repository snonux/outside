// The arithmetic of the map (web/src/map.ts).
import test from "node:test";
import assert from "node:assert/strict";

globalThis.localStorage ??= { getItem: () => null };
const { box, project, unproject } = await import("../dist/map.js");

test("a point is where OpenStreetMap has it", () => {
	const [x, y] = project({ lat: 42.7, lon: 23.32 }, 12);
	assert.deepEqual([Math.floor(x / 256), Math.floor(y / 256)], [2313, 1509]);
});

test("there and back is the same point", () => {
	for (const p of [{ lat: 42.7, lon: 23.32 }, { lat: -33.9, lon: 151.2 }, { lat: 64.1, lon: -21.9 }]) {
		const back = unproject(...project(p, 14), 14);
		assert.ok(Math.abs(back.lat - p.lat) < 1e-9 && Math.abs(back.lon - p.lon) < 1e-9);
	}
});

test("what is seen can be asked for at the widest zoom", () => {
	const [south, west, north, east] = box({ lat: 42.7, lon: 23.32 }, 9, 640, 416);
	assert.ok(south < 42.7 && north > 42.7 && west < 23.32 && east > 23.32);
	assert.ok(north - south <= 1 && east - west <= 2, `${north - south} by ${east - west}`);
});
