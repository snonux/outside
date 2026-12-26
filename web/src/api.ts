// The server's requests (docs/API.md) and their answers.

export interface Hour {
	time: number; temp: number; feels: number; humidity: number; dew: number; prob: number; rain: number; snow: number;
	text: string; icon: string; day: boolean; cloud: number; pressure: number; visibility: number;
	wind: number; gust: number; degrees: number; compass: string; uv: number; air: number | null; air_band?: string;
}
export interface Day {
	time: number; date: string; name: string; max: number; min: number; text: string; icon: string; prob: number; rain: number; snow: number;
	wind: number; gust: number; uv: number; uv_text: string; uv_band: string; sunrise: number; sunset: number;
	air: number | null; air_text?: string; air_band?: string;
}
export interface Pollutant { key: string; label: string; about: string; value: number; index: number; band: string; text: string }
export interface Air { scale: string; scale_label: string; index: number; band: string; text: string; main: string; advice: string; cleanest: string; pollutants: Pollutant[] }
export interface Pollen { label: string; value: number; level: number; text: string; band: string }
export interface Alert { id: string; title: string; severity: string; from: number; to: number; area?: string; text?: string; advice?: string; sender?: string; url?: string }
export interface Report {
	fetched: number; now: number; zone: string; clock: number;
	units: { temp: string; wind: string; rain: string; snow: string; visibility: string };
	current: Hour; headline: string; soon: { text: string; rain: number[] }; yesterday: string; best: { from: number; to: number; text: string };
	now_index: number; hours: Hour[]; days: Day[]; air: Air | null; pollen: Pollen[]; moon: { phase: number; text: string };
	alerts: Alert[]; alerts_ok: boolean;
}
export interface Place { id: string; name: string; region?: string; country?: string; lat: number; lon: number; pos: number; updated: number; deleted?: boolean }
export interface Found { name: string; region: string; country: string; lat: number; lon: number }

export class Refused extends Error {
	constructor(readonly status: number, message: string) { super(message); }
}

let password = localStorage.getItem("password") ?? "";

export function setPassword(p: string): void {
	password = p;
	if (p) localStorage.setItem("password", p);
	else localStorage.removeItem("password");
}

async function ask<T>(path: string, body?: unknown): Promise<T> {
	const headers: Record<string, string> = { "X-Outside-Password": encodeHeader(password) };
	if (body !== undefined) headers["Content-Type"] = "application/json";
	let res: Response;
	try {
		res = await fetch(`api/${path}`, { method: body === undefined ? "GET" : "POST", headers, body: body === undefined ? null : JSON.stringify(body) });
	} catch {
		throw new Refused(0, "The server cannot be reached");
	}
	const answer = await res.json().catch(() => null) as (T & { error?: string }) | null;
	if (!res.ok || answer === null) throw new Refused(res.status, answer?.error ?? `The server answered ${res.status}`);
	return answer;
}

// A header takes bytes: a password beyond Latin-1 goes as its UTF-8,
// which is what the other clients send.
export function encodeHeader(s: string): string {
	return String.fromCharCode(...new TextEncoder().encode(s));
}

export const api = {
	info: () => ask<{ name: string; version: string }>("info"),
	report: (p: { lat: number; lon: number }, options: URLSearchParams) => {
		const q = new URLSearchParams(options);
		q.set("lat", String(p.lat));
		q.set("lon", String(p.lon));
		return ask<Report>(`report?${q}`);
	},
	search: async (q: string) => (await ask<{ results: Found[] }>(`search?${new URLSearchParams({ q })}`)).results,
	// Streets and districts, from OpenStreetMap: only when a person asks
	// for it, never as one types (internal/weather/address.go).
	addresses: async (q: string) => (await ask<{ results: Found[] }>(`addresses?${new URLSearchParams({ q })}`)).results,
	// Only what has changed is sent; the answer is the whole list.
	sync: async (changed: Place[]) => (await ask<{ places: Place[] }>("sync", { places: changed })).places,
};
