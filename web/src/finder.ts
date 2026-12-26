// The search for a place: towns as one types, streets and districts
// when one asks for them, and where the browser is.
import { api, type Found } from "./api.js";
import { h, icon, link, toast } from "./dom.js";
import { label } from "./places.js";

const OSM = "https://www.openstreetmap.org/copyright";

// finder gives the place chosen to take, and what went wrong to failed.
export function finder(take: (f: Found) => void, failed: (e: unknown) => void): HTMLElement {
	const list = h("ul", { class: "found" });
	let timer = 0;
	let results: Found[] = [];
	const fill = (found: Found[], after: Node[]) => {
		results = found;
		list.replaceChildren(...found.map((f) => h("li", {}, h("button", { type: "button", onclick: () => take(f) }, h("b", {}, f.name), h("span", { class: "muted" }, label(f))))),
			...(found.length === 0 ? [h("li", { class: "muted" }, "Nothing by that name.")] : []), ...after);
	};
	// run asks one of the two searches; its answer counts unless more was
	// typed meanwhile.
	const run = async (search: (q: string) => Promise<Found[]>, after: (q: string) => Node[]) => {
		const q = input.value.trim();
		if (q.length < 2) {
			results = [];
			return list.replaceChildren();
		}
		try {
			const found = await search(q);
			if (q === input.value.trim()) fill(found, after(q));
		} catch (e) {
			failed(e);
		}
	};
	// What is typed may be somebody's address: it goes to OpenStreetMap
	// only with this button (internal/weather/address.go).
	const streets = (q: string) => q.length < 3 ? [] : [h("li", {}, h("button", { type: "button", class: "streets", onclick: () => void run(api.addresses, credit) },
		"Search streets and districts", h("span", { class: "muted" }, "Asks OpenStreetMap")))];
	const credit = () => [h("li", { class: "muted" }, "Addresses: ", link(OSM, "© OpenStreetMap contributors"))];
	const input = h("input", { type: "search", placeholder: "Name of a place", "aria-label": "Find a place", autocomplete: "off", oninput: () => {
		clearTimeout(timer);
		timer = window.setTimeout(() => void run(api.search, streets), 250);
	} });
	const form = h("form", { class: "finder", onsubmit: (e) => { e.preventDefault(); if (results[0]) take(results[0]); } }, input, here(take), list);
	setTimeout(() => input.focus());
	return form;
}

function here(take: (f: Found) => void): HTMLElement | false {
	return "geolocation" in navigator && isSecureContext && h("button", { type: "button", class: "plain", onclick: () => navigator.geolocation.getCurrentPosition(
		(p) => take({ name: "Here", region: "", country: "", lat: Math.round(p.coords.latitude * 100) / 100, lon: Math.round(p.coords.longitude * 100) / 100 }),
		() => toast("The browser does not say where you are"), { timeout: 15000, maximumAge: 600000 }) }, icon("here"), "Where I am now");
}
