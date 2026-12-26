// The web version of Outside: the places in a row, one page for each,
// and two buttons.
import { api, Refused, setPassword, type Found, type Place, type Report } from "./api.js";
import { h, iconButton, sheet, toast } from "./dom.js";
import { finder } from "./finder.js";
import { page } from "./page.js";
import { added, label, MAX_NAME, merged, moved, removed, renamed, restored, shown } from "./places.js";
import * as settings from "./settings.js";
import { stationsSheet } from "./stations.js";

const root = document.querySelector<HTMLElement>("#app")!;
let all: Place[] = [];
let at = localStorage.getItem("place") ?? ""; // the id of the place shown
const reports = new Map<string, Report>();
let request = 0;

const current = (): Place | undefined => shown(all).find((p) => p.id === at) ?? shown(all)[0];

function message(e: unknown): string {
	return e instanceof Error ? e.message : String(e);
}

// failed says what went wrong, or asks for the password.
function failed(e: unknown): void {
	if (e instanceof Refused && e.status === 401) signIn(localStorage.getItem("password") ? "That password is not right." : "");
	else toast(message(e));
}

function signIn(problem: string): void {
	const input = h("input", { type: "password", autocomplete: "current-password", "aria-label": "Password", placeholder: "Password", required: true });
	const form = h("form", { class: "sign-in", onsubmit: (e) => { e.preventDefault(); setPassword(input.value); void start(); } },
		h("img", { src: "logo.svg", alt: "", width: 88, height: 88 }), h("h1", {}, "Outside"), problem && h("p", { class: "is-danger" }, problem), input,
		h("button", { type: "submit", class: "primary" }, "Sign in"));
	root.replaceChildren(form);
	input.focus();
}

function draw(problem = ""): void {
	const place = current();
	const tabs = h("nav", { class: "tabs", "aria-label": "Places" }, ...shown(all).map((p) =>
		h("button", { type: "button", "aria-current": p === place ? "page" : null, onclick: () => show(p.id) }, p.name)));
	const report = place && reports.get(place.id);
	const content = report ? page(report, () => stationsSheet(place!, () => { reports.delete(place!.id); void load(); })) : place ? h("main", {}, h("p", { class: "muted wait" }, problem || "Asking for the forecast…"))
		: h("main", { class: "empty" }, h("h1", {}, "Where are you?"), finder((f) => void add(f), failed));
	root.replaceChildren(h("header", { class: "top" }, tabs, iconButton("places", "Places", placesSheet), iconButton("settings", "Settings", settingsSheet)),
		problem && report ? h("p", { class: "problem" }, problem) : "", content);
	tabs.querySelector("[aria-current]")?.scrollIntoView({ block: "nearest", inline: "center" });
}

function show(id: string): void {
	at = id;
	localStorage.setItem("place", id);
	draw();
	scrollTo(0, 0);
	void load();
}

async function load(fresh = false): Promise<void> {
	const place = current();
	if (!place) return;
	const mine = ++request;
	const options = settings.options(place.id);
	if (fresh) options.set("fresh", "1");
	try {
		const r = await api.report(place, options);
		reports.set(place.id, r);
		if (mine === request) draw();
	} catch (e) {
		if (mine !== request) return;
		if (e instanceof Refused && e.status === 401) failed(e);
		else draw(message(e));
	}
}

// change shows an edit of the list at once and takes it back when the
// server does not have it.
async function change(changed: Place[]): Promise<boolean> {
	const before = all;
	all = merged(all, changed);
	try {
		all = await api.sync(changed);
		return true;
	} catch (e) {
		all = before;
		failed(e);
		return false;
	}
}

async function add(f: Found): Promise<void> {
	const p = added(all, f, Date.now());
	if (!await change([p])) return;
	show(p.id);
	// Two streets of one quarter are the same place, and so is the weather.
	if (p.name !== f.name) toast(`${f.name} is within about a kilometre of ${p.name}, which is in the list already`);
}

// nameSheet asks for a name of one's own for a place.
function nameSheet(p: Place, done: () => void): void {
	const { body, close } = sheet(`Rename ${p.name}`);
	const input = h("input", { type: "text", value: p.name, maxlength: MAX_NAME, "aria-label": "Name", autocomplete: "off", required: true });
	body.append(h("form", { class: "finder", onsubmit: (e) => {
		e.preventDefault();
		const q = renamed(all, p, input.value, Date.now());
		close();
		if (q) void change([q]).then(done);
	} }, input, h("button", { type: "submit", class: "primary" }, "Save")));
	input.select();
}

function placesSheet(): void {
	const { body, close } = sheet("Places", draw);
	const list = h("ul", { class: "places" });
	const fill = () => list.replaceChildren(...shown(all).map((p, i) => h("li", {},
		h("button", { type: "button", class: "plain", onclick: () => { close(); show(p.id); } }, h("b", {}, p.name), h("span", { class: "muted" }, label(p))),
		i > 0 && iconButton("up", `Move ${p.name} up`, () => void change(moved(all, i, i - 1, Date.now())).then(fill)),
		iconButton("pencil", `Rename ${p.name}`, () => nameSheet(p, fill)),
		iconButton("trash", `Remove ${p.name}`, () => void change([removed(all, p, Date.now())]).then((ok) => {
			fill();
			if (ok) toast(`${p.name} removed`, { label: "Undo", run: () => void change([restored(all, p, Date.now())]).then(() => { fill(); if (!document.querySelector("dialog[open]")) draw(); }) });
		})))));
	fill();
	body.append(finder((f) => { close(); void add(f); }, failed), list);
}

function settingsSheet(): void {
	const { body, close } = sheet("Settings");
	const changed = () => { reports.clear(); void load(); };
	const choice = (key: string) => h("label", { class: "setting" }, settings.CHOICES[key]!.label, h("select", { onchange: (e) => {
		settings.set(key, (e.target as HTMLSelectElement).value);
		changed();
	} }, ...settings.CHOICES[key]!.options.map(([value, text]) => h("option", { value, selected: settings.get(key) === value }, text))));
	const sensitive = h("label", { class: "setting" }, h("span", {}, "Careful air advice", h("small", { class: "muted" }, "For asthma, heart or lung disease, children and older people")),
		h("input", { type: "checkbox", checked: settings.get("sensitive") === "1", onchange: (e) => { settings.set("sensitive", (e.target as HTMLInputElement).checked ? "1" : "0"); changed(); } }));
	const swatches = h("div", { class: "themes", role: "group", "aria-label": "Theme" });
	const fill = () => swatches.replaceChildren(...[{ name: "", label: "System", colors: null }, ...settings.allThemes()].map((t) => {
		const c = t.colors;
		return h("button", { type: "button", "aria-pressed": String(settings.get("theme") === t.name), "--ground": c?.background, "--ink": c?.text, onclick: () => {
			settings.set("theme", t.name);
			settings.applyTheme();
			fill();
		} }, t.label, h("span", { class: "dots" }, ...(c ? [c.accent, c.good, c.moderate, c.very_poor] : []).map((color) => h("i", { "--dot": color }))));
	}));
	fill();
	const sources = ["model", "air", "pick"].filter((key) => settings.CHOICES[key]).map(choice);
	body.append(choice("units"), choice("index"), sensitive, ...sources, h("h3", {}, "Theme"), swatches,
		h("button", { type: "button", class: "plain", onclick: () => { setPassword(""); all = []; reports.clear(); close(); signIn(""); } }, "Sign out"));
}

// The keys of the terminal client that make sense here.
document.addEventListener("keydown", (e) => {
	const target = e.target as HTMLElement;
	if (e.ctrlKey || e.metaKey || e.altKey || target.closest("input, select, dialog") || !current()) return;
	const list = shown(all);
	const i = list.indexOf(current()!);
	const go = (n: number) => show(list[(i + n + list.length) % list.length]!.id);
	const keys: Record<string, () => void> = {
		H: () => go(-1), L: () => go(1), h: () => scrollHours(-1), l: () => scrollHours(1), j: () => scrollBy({ top: 120, behavior: "smooth" }), k: () => scrollBy({ top: -120, behavior: "smooth" }),
		"/": placesSheet, p: placesSheet, s: settingsSheet, r: () => void load(true),
	};
	const run = keys[e.key];
	if (run) {
		e.preventDefault();
		run();
	}
});

function scrollHours(n: number): void {
	document.querySelector(".hours")?.scrollBy({ left: n * 160, behavior: "smooth" });
}

async function start(): Promise<void> {
	try {
		all = await api.sync([]);
	} catch (e) {
		if (e instanceof Refused && e.status === 401) return signIn(localStorage.getItem("password") ? "That password is not right." : "");
		root.replaceChildren(h("main", {}, h("p", { class: "wait" }, message(e)), h("button", { type: "button", class: "primary", onclick: () => void start() }, "Try again")));
		return;
	}
	try {
		await settings.loadSources((await api.info()).official);
	} catch { /* then the sources are the automatic ones, and not to be chosen */ }
	draw();
	await load();
}

// Back at the page after a while: what it shows is old.
document.addEventListener("visibilitychange", () => {
	const r = current() && reports.get(current()!.id);
	if (!document.hidden && r && Date.now() / 1000 - r.now > 600) void api.sync([]).then((list) => { all = list; return load(); }).catch(failed);
});

void settings.loadThemes().then(start);
