import assert from "node:assert/strict";
import test from "node:test";
import { age, alertTime, clock, dateOf, hourOf } from "../dist/time.js";

const r = { zone: "Europe/Sofia", clock: 24, now: Date.UTC(2026, 4, 14, 20) / 1000 };

test("times are those of the place", () => {
	assert.equal(clock(r, r.now), "23:00");
	assert.equal(hourOf(r, r.now + 3600), "00");
	assert.equal(dateOf(r, r.now), "2026-05-14");
	assert.equal(dateOf(r, r.now + 3600), "2026-05-15");
	assert.equal(clock({ ...r, clock: 12 }, r.now + 3600), "12:00 am");
	assert.equal(hourOf({ ...r, clock: 12 }, r.now), "11\u00a0pm");
});

test("a warning's time names the day when it is not today", () => {
	assert.equal(alertTime(r, { from: r.now - 60, to: r.now + 1800 }), "until 23:30");
	assert.equal(alertTime(r, { from: r.now + 7200, to: 0 }), "from Fri 01:00");
});

test("age", () => {
	assert.deepEqual([10, 600, 7200, 3 * 86400].map(age), ["just now", "10 min ago", "2 h ago", "3 days ago"]);
});
