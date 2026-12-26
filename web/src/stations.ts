// The devices that measure the air around a place, on a map. One of them
// can be chosen to stand for the place.
import { api, tilePicture, type Place, type Reading } from "./api.js";
import { h, sheet } from "./dom.js";
import { mapView, type Mark } from "./map.js";
import * as settings from "./settings.js";

const NAMES: Record<string, string> = { pm2_5: "PM2.5", pm10: "PM10", nitrogen_dioxide: "NO₂", ozone: "Ozone", sulphur_dioxide: "SO₂" };

function value(r: Reading): string {
	return r.index === null ? "nothing right now" : `${r.text} ${r.index}${r.scale === "us" && settings.get("index") !== "us" ? " (US index)" : ""}`;
}

function mark(r: Reading): Mark {
	return { id: r.id, lat: r.lat, lon: r.lon, band: r.band, text: r.index === null ? "" : String(r.index), label: `${r.name}: ${value(r)}` };
}

// stationsSheet shows them; changed is called when another device, or
// none, is chosen for the place.
export function stationsSheet(place: Place, changed: () => void): void {
	const found = new Map<string, Reading>();
	let network = settings.measures(settings.get("air")) ? settings.get("air") : "sensors", asked = 0, picked = settings.station(place.id);
	const { body } = sheet(`The air around ${place.name}`, () => { map.close(); forget(); });
	const { picture, forget } = tilePicture();
	const about = h("div", { class: "device" }), note = h("p", { class: "muted", role: "status" }, "Asking for the devices…");
	const redraw = () => map.marks([...found.values()].map(mark), picked);

	const load = async () => {
		const mine = ++asked;
		try {
			const stations = await api.stations(network, map.box());
			if (mine !== asked) return;
			found.clear();
			for (const s of stations) found.set(s.id, s);
			note.textContent = stations.length === 0 ? "No device reports from here." : `${stations.length} devices. Tap one to see what it measures.${stations[0]!.scale === "us" && Object.keys(stations[0]!.values ?? {}).length === 0 ? " The numbers on the map are the US index." : ""}`;
		} catch (e) {
			if (mine === asked) note.textContent = e instanceof Error ? e.message : String(e);
		}
		redraw();
	};
	const show = async (id: string) => {
		picked = id;
		redraw();
		// The map of the official stations has only their index.
		const r = Object.keys(found.get(id)?.values ?? {}).length > 0 ? found.get(id)! : await api.station(id).catch(() => found.get(id));
		if (picked === id && r) about.replaceChildren(...details(place, r, () => { changed(); void show(id); }));
	};
	const map = mapView(place, picture, () => void load(), (id) => void show(id));
	const choice = h("select", { "aria-label": "Who measures", onchange: (e) => { network = (e.target as HTMLSelectElement).value; found.clear(); redraw(); void load(); } },
		...settings.networks().map((n) => h("option", { value: n.key, selected: n.key === network }, n.network ?? n.label)));
	body.append(...(settings.networks().length > 1 ? [choice] : []), map.el, note, about);
	void load();
	if (picked) void show(picked);
}

function details(place: Place, r: Reading, changed: () => void): Node[] {
	const mine = settings.station(place.id) === r.id;
	const facts = Object.entries(NAMES).filter(([key]) => r.values?.[key] !== undefined);
	return [h("h3", {}, r.name), h("p", {}, h("b", { class: r.band && `is-${r.band}` }, value(r)), h("span", { class: "muted" }, ` ${age(r.time)}`)),
		h("dl", { class: "facts" }, ...facts.map(([key, name]) => h("div", {}, h("dt", {}, name), h("dd", {}, `${Math.round(r.values![key]! * 10) / 10} µg/m³`)))),
		h("button", { type: "button", class: mine ? "plain" : "primary", onclick: () => { settings.setStation(place.id, mine ? "" : r.id); changed(); } },
			mine ? `Stop using it for ${place.name}` : `Use it for ${place.name}`)];
}

function age(time: number): string {
	const minutes = Math.max(0, Math.round((Date.now() / 1000 - time) / 60));
	return minutes < 90 ? `${minutes} min ago` : minutes < 48 * 60 ? `${Math.round(minutes / 60)} h ago` : "long ago";
}
