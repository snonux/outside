// The settings of this browser. They stay here: what suits a screen
// says nothing about the others.

export interface Theme { name: string; label: string; base: string; colors: Record<string, string> }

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

export function options(): URLSearchParams {
	const q = new URLSearchParams({ units: get("units"), index: get("index") });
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
