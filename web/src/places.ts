// The list of places as the page sees it. The server merges; here is
// only what a person does to the list. Same rules as internal/places.
import type { Found, Place } from "./api.js";

export function idOf(lat: number, lon: number): string {
	const r = (v: number) => (Math.round(v * 100) / 100 + 0).toFixed(2);
	return `${r(lat)},${r(lon)}`;
}

export function shown(all: Place[]): Place[] {
	return all.filter((p) => !p.deleted).sort((a, b) => a.pos - b.pos || (a.id < b.id ? -1 : 1));
}

export function label(p: { region?: string; country?: string }): string {
	return [p.region, p.country].filter(Boolean).join(", ");
}

// stamp gives a changed entry its time: later than the one it replaces.
function stamp(all: Place[], p: Place, now: number): Place {
	const old = all.find((q) => q.id === p.id);
	return { ...p, updated: old ? Math.max(now, old.updated + 1) : now };
}

export function added(all: Place[], f: Found, now: number): Place {
	const id = idOf(f.lat, f.lon);
	const list = shown(all);
	const there = list.find((p) => p.id === id);
	if (there) return there;
	return stamp(all, { id, name: f.name, region: f.region, country: f.country, lat: f.lat, lon: f.lon, pos: (list.at(-1)?.pos ?? 0) + 1, updated: 0 }, now);
}

// As in internal/places: 200 bytes at most, in any script.
export const MAX_NAME = 50;

// renamed gives a place a name of one's own; null when nothing is left
// of the name, or it is the one it has.
export function renamed(all: Place[], p: Place, name: string, now: number): Place | null {
	name = [...name.replace(/\p{Cc}/gu, " ").trim()].slice(0, MAX_NAME).join("").trim();
	return name === "" || name === p.name ? null : stamp(all, { ...p, name }, now);
}

export function removed(all: Place[], p: Place, now: number): Place {
	return stamp(all, { ...p, deleted: true }, now);
}

export function restored(all: Place[], p: Place, now: number): Place {
	return stamp(all, { ...p, deleted: false }, now);
}

// moved returns the entries that change when one goes elsewhere.
export function moved(all: Place[], from: number, to: number, now: number): Place[] {
	const list = shown(all);
	const p = list[from];
	if (!p || to < 0 || to >= list.length || from === to) return [];
	const rest = list.filter((q) => q !== p);
	const before = rest[to - 1]?.pos ?? rest[0]!.pos - 2;
	const after = rest[to]?.pos ?? before + 2;
	const pos = (before + after) / 2;
	if (pos > before && pos < after) return [stamp(all, { ...p, pos }, now)];
	rest.splice(to, 0, p);
	return rest.map((q, i) => stamp(all, { ...q, pos: i + 1 }, now));
}

export function merged(all: Place[], changed: Place[]): Place[] {
	const ids = new Set(changed.map((p) => p.id));
	return [...all.filter((p) => !ids.has(p.id)), ...changed];
}
