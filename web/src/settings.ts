// The settings of this browser. They stay here: what suits a screen
// says nothing about the others.

export interface Theme { name: string; label: string; base: string; colors: Record<string, string> }

// Source is one of the things the numbers can come from
// (shared/sources.json); network: it measures.
export interface Source { key: string; label: string; about: string; network?: string }

export const CHOICES: Record<string, { label: string; options: [string, string][] }> = {
	units: { label: "Units", options: [["metric", "°C, km/h"], ["metric-ms", "°C, m/s"], ["uk", "°C, mph"], ["us", "°F, mph"]] },
	index: { label: "Air index", options: [["auto", "Automatic"], ["eu", "European"], ["us", "US"]] },
};

export function get(key: string): string {
	return localStorage.getItem(key) ?? CHOICES[key]?.options[0]?.[0] ?? "";
}

export function set(key: string, value: string): void {
	localStorage.setItem(key, value);
}

let air: Source[] = [];

// loadSources adds what there is to choose from. The official stations
// need a token, which is the server's.
export async function loadSources(official: boolean): Promise<void> {
	const file = await (await fetch("shared/sources.json")).json() as { models: Source[]; air: Source[]; picks: Source[] };
	air = file.air.filter((s) => s.key !== "official" || official);
	const options = (list: Source[]) => list.map((s): [string, string] => [s.key, s.label]);
	CHOICES.model = { label: "Weather from", options: options(file.models) };
	CHOICES.air = { label: "Air from", options: options(air) };
	CHOICES.pick = { label: "Which device counts", options: options(file.picks) };
}

export const measures = (key: string): boolean => air.some((s) => s.key === key && s.network !== undefined);
export const networks = (): Source[] => air.filter((s) => s.network !== undefined);

// The device chosen for a place.
export const station = (place: string): string => localStorage.getItem(`station:${place}`) ?? "";
export function setStation(place: string, id: string): void {
	if (id) localStorage.setItem(`station:${place}`, id);
	else localStorage.removeItem(`station:${place}`);
}

export function options(place: string): URLSearchParams {
	const q = new URLSearchParams({ units: get("units"), index: get("index"), model: get("model"), air: get("air"), pick: get("pick"), station: station(place) });
	if (get("sensitive") === "1") q.set("sensitive", "1");
	return q;
}

let themes: Theme[] = [];
let defaults = { light: "light", dark: "dark" };
const dark = matchMedia("(prefers-color-scheme: dark)");

export function allThemes(): Theme[] { return themes; }

export async function loadThemes(): Promise<void> {
	const file = await (await fetch("shared/themes.json")).json() as { themes: Theme[]; default_light: string; default_dark: string };
	themes = file.themes;
	defaults = { light: file.default_light, dark: file.default_dark };
	applyTheme();
	dark.addEventListener("change", applyTheme);
}

export function applyTheme(): void {
	const system = dark.matches ? defaults.dark : defaults.light;
	const theme = themes.find((t) => t.name === get("theme")) ?? themes.find((t) => t.name === system);
	if (!theme) return;
	const root = document.documentElement.style;
	for (const [role, color] of Object.entries(theme.colors)) root.setProperty(`--${role}`, color);
	root.setProperty("color-scheme", theme.base);
	document.querySelector("meta[name=theme-color]")?.setAttribute("content", theme.colors.background ?? "");
}
