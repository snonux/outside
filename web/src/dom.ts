// Everything the page shows is built with these from elements and text
// nodes, never from HTML strings: names of places and the text of
// warnings come from other services and must not become markup.

type Child = Node | string | null | undefined | false;
type Attrs = Record<string, string | number | boolean | EventListener | null | undefined>;

// h creates an element. Attributes starting with "on" are listeners,
// those starting with "--" are style variables.
export function h<K extends keyof HTMLElementTagNameMap>(tag: K, attrs: Attrs = {}, ...children: Child[]): HTMLElementTagNameMap[K] {
	const el = document.createElement(tag);
	for (const [key, value] of Object.entries(attrs)) {
		if (value === null || value === undefined || value === false) continue;
		if (key.startsWith("on") && typeof value === "function") el.addEventListener(key.slice(2), value);
		else if (key.startsWith("--")) el.style.setProperty(key, String(value));
		else el.setAttribute(key, value === true ? "" : String(value));
	}
	for (const child of children) if (child) el.append(child);
	return el;
}

// link leads to another site, in a tab of its own.
export function link(href: string, text: string): HTMLAnchorElement {
	return h("a", { href, rel: "noreferrer", target: "_blank" }, text);
}

const SVG = "http://www.w3.org/2000/svg";

function shape(tag: string, attrs: Record<string, string>): SVGElement {
	const el = document.createElementNS(SVG, tag);
	for (const [key, value] of Object.entries(attrs)) el.setAttribute(key, value);
	return el;
}

// A picture is a list of shapes: class (its colour, style.css) and path.
const cloud = "M7 18a4 4 0 0 1-.3-8 5.2 5.2 0 0 1 10-.6A4.3 4.3 0 0 1 16.5 18z";
const small = "M7 14.500a3.6 3.6 0 0 1-.2-7.2 4.8 4.8 0 0 1 9.2-.5 3.9 3.9 0 0 1 .3 7.700z";
const rays = "M12 2.500v2.200M12 19.300v2.200M2.5 12h2.200M19.3 12h2.200M5.3 5.300l1.5 1.500M17.2 17.200l1.5 1.500M5.3 18.700l1.5-1.500M17.2 6.800l1.5-1.5";
const PICTURES: Record<string, [string, string][]> = {
	sun: [["sun", "M12 7.300a4.7 4.7 0 1 0 0 9.4 4.7 4.7 0 0 0 0-9.400z"], ["sun line", rays]],
	moon: [["moon", "M19.5 14.500A8 8 0 0 1 9.5 4.500a8 8 0 1 0 10 10z"]],
	part: [["sun", "M16 4a4.5 4.5 0 1 0 0 9 4.5 4.5 0 0 0 0-9z"], ["cloud", cloud]],
	partmoon: [["moon", "M21 10.500A5.5 5.5 0 0 1 14 3.500a5.5 5.5 0 1 0 7 7z"], ["cloud", cloud]],
	cloud: [["cloud", cloud]],
	fog: [["cloud", small], ["cloud line", "M5 18h14M7.5 21h9"]],
	drizzle: [["cloud", small], ["rain line", "M8.5 18v1.500M12 18v1.500M15.5 18v1.5"]],
	rain: [["cloud", small], ["rain line", "M8.5 17.500l-1.2 3.500M12.5 17.500l-1.2 3.500M16.5 17.500l-1.2 3.5"]],
	ice: [["cloud", small], ["cold line", "M8.5 17.500l-1.2 3.500M16.5 17.500l-1.2 3.500M12 18.500v.01M12 21v.01"]],
	snow: [["cloud", small], ["cold line", "M8 18v.01M12 18v.01M16 18v.01M10 21v.01M14 21v.01"]],
	storm: [["cloud", small], ["sun", "M12.8 15.500h-3l-1.3 4h2.400L10 23l5-5h-2.800z"]],
};
const ICONS: Record<string, string> = {
	places: "M12 21s-6.5-6-6.5-11a6.5 6.5 0 0 1 13 0c0 5-6.5 11-6.5 11zM12 12.500a2.5 2.5 0 1 0 0-5 2.5 2.5 0 0 0 0 5z",
	settings: "M4 7h9M17 7h3M4 17h3M11 17h9M15 4.500v5M9 14.500v5",
	refresh: "M19.5 12a7.5 7.5 0 1 1-2.2-5.300M19.5 4v4h-4",
	close: "M6 6l12 12M18 6L6 18",
	up: "M6 15l6-6 6 6",
	trash: "M5 7h14M10 7V4.500h4V7M7 7l1 13h8l1-13",
	plus: "M12 5v14M5 12h14",
	minus: "M5 12h14",
	pencil: "M4.500 19.500l1-4.500L16 4.500l3.500 3.500L9 18.500zM13.500 7l3.500 3.5",
	here: "M12 3v3M12 18v3M3 12h3M18 12h3M12 16a4 4 0 1 0 0-8 4 4 0 0 0 0 8z",
	alert: "M12 4L2.8 19.500h18.400zM12 10v4.500M12 17v.01",
};

function svg(cls: string): SVGElement {
	return shape("svg", { viewBox: "0 0 24 24", class: cls, "aria-hidden": "true" });
}

// picture is the weather as a drawing; its words always stand beside it.
export function picture(icon: string, day: boolean, cls = ""): SVGElement {
	const name = day ? icon : { sun: "moon", part: "partmoon" }[icon] ?? icon;
	const el = svg(`picture ${cls}`);
	for (const [kind, d] of PICTURES[name] ?? PICTURES.cloud!) el.append(shape("path", { class: kind, d }));
	return el;
}

export function icon(name: string): SVGElement {
	const el = svg("icon");
	el.append(shape("path", { d: ICONS[name] ?? "" }));
	return el;
}

export function iconButton(name: string, label: string, onclick: EventListener): HTMLButtonElement {
	return h("button", { class: "icon-button", type: "button", title: label, "aria-label": label, onclick }, icon(name));
}

// sheet opens a panel over the page. It closes with its button, Esc or
// a click beside it.
export function sheet(title: string, onclose?: () => void): { body: HTMLElement; close: () => void } {
	const body = h("div", { class: "sheet-body" });
	const dialog = h("dialog", { class: "sheet", "aria-label": title },
		h("header", {}, h("h2", {}, title), iconButton("close", "Close", () => dialog.close())), body);
	dialog.addEventListener("close", () => { dialog.remove(); onclose?.(); });
	dialog.addEventListener("click", (e) => { if (e.target === dialog) dialog.close(); });
	document.body.append(dialog);
	dialog.showModal();
	return { body, close: () => dialog.close() };
}

let timer = 0;
// toast says something short at the bottom, with a way back if there is
// one.
export function toast(text: string, action?: { label: string; run: () => void }): void {
	document.querySelector(".toast")?.remove();
	const el = h("div", { class: "toast", role: "status" }, text,
		action && h("button", { type: "button", onclick: () => { el.remove(); action.run(); } }, action.label));
	// In an open sheet, or it would lie below the sheet.
	(document.querySelector("dialog[open]") ?? document.body).append(el);
	clearTimeout(timer);
	timer = window.setTimeout(() => el.remove(), 6000);
}
