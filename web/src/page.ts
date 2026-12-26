// The page of one place, from its report. First what one wants to know,
// then the hours, the days and the air; what is behind each opens with a
// tap on it.
import type { Air, Day, Hour, Report } from "./api.js";
import { h, icon, picture, sheet, link } from "./dom.js";
import { age, alertTime, clock, dateOf, hourOf, weekday } from "./time.js";

const deg = (v: number) => `${Math.round(v) + 0}°`;
const amount = (v: number) => (v >= 10 ? v.toFixed(0) : String(Math.round(v * 100) / 100));

function warmth(r: Report, t: number): string {
	const c = r.units.temp === "°F" ? (t - 32) * 5 / 9 : t;
	return c < 8 ? "cold" : c < 22 ? "mild" : "warm";
}

function fact(name: string, value: string, band = ""): HTMLElement {
	return h("div", { class: "fact" }, h("dt", {}, name), h("dd", { class: band && `is-${band}` }, value));
}

// page is all of it; devices opens the map of what measures the air.
export function page(r: Report, devices: () => void): HTMLElement {
	return h("main", {}, alerts(r), now(r), hoursCard(r), daysCard(r), airCard(r, devices), pollenCard(r), foot(r));
}

function alerts(r: Report): HTMLElement | null {
	if (r.alerts.length === 0) return null;
	const first = r.alerts[0]!;
	const more = r.alerts.length > 1 ? ` (and ${r.alerts.length - 1} more)` : "";
	return h("button", { class: `alert ${first.severity}`, type: "button", onclick: () => alertSheet(r) }, icon("alert"),
		h("span", {}, h("b", {}, first.title + more), h("small", {}, alertTime(r, first))));
}

function alertSheet(r: Report): void {
	const { body } = sheet("Official warnings");
	for (const a of r.alerts) {
		body.append(h("article", {}, h("h3", {}, a.title), h("p", { class: "muted" }, [a.severity, alertTime(r, a), a.area].filter(Boolean).join(", ")),
			a.text && h("p", {}, a.text), a.advice && h("p", {}, h("b", {}, a.advice)),
			h("p", { class: "muted" }, a.sender ?? "", " ", a.url && h("a", { href: a.url, rel: "noreferrer", target: "_blank" }, "More"))));
	}
}

function now(r: Report): HTMLElement {
	const c = r.current;
	const today = r.days[0];
	const best = r.best.text && h("p", { class: "line" }, h("span", { class: "muted" }, "Best time outside "), h("b", {}, r.best.text));
	return h("section", { class: "now" },
		h("div", { class: "big" }, picture(c.icon, c.day, "large"), h("span", { class: "temp" }, deg(c.temp)),
			h("div", {}, h("b", {}, c.text), h("span", { class: "muted" }, `Feels like ${deg(c.feels)}`),
				today && h("span", { class: "muted" }, `High ${deg(today.max)}, low ${deg(today.min)}`))),
		r.soon.text && h("p", { class: "line soon" }, h("b", {}, r.soon.text), quarters(r)),
		h("p", { class: "line" }, h("b", {}, r.headline)), best,
		r.yesterday && h("p", { class: "line muted" }, r.yesterday));
}

// quarters are the next two hours of rain, a bar for each 15 minutes.
function quarters(r: Report): HTMLElement {
	const top = Math.max(...r.soon.rain, r.units.rain === "in" ? 0.04 : 1);
	return h("span", { class: "quarters", "aria-hidden": "true" }, ...r.soon.rain.map((v) => h("i", { "--h": v / top })));
}

function hourColumns(r: Report, hours: Hour[], pick: (hour: Hour) => void): HTMLElement {
	const temps = hours.map((x) => x.temp);
	const low = Math.min(...temps), span = Math.max(...temps) - low || 1;
	const top = Math.max(...hours.map((x) => x.rain), r.units.rain === "in" ? 0.08 : 2);
	return h("div", { class: "hours", tabindex: 0 }, ...hours.map((x) => {
		const midnight = hourOf(r, x.time) === hourOf(r, r.days[0]!.time) && x !== hours[0];
		const name = x.time <= r.now && r.now < x.time + 3600 ? "Now" : midnight ? weekday(r, x.time) : hourOf(r, x.time);
		const button = h("button", { type: "button", class: "hour", "aria-pressed": "false",
			"aria-label": `${name}: ${deg(x.temp)}, ${x.text}, rain ${x.prob}%`,
			onclick: () => {
				button.parentElement?.querySelectorAll(".hour").forEach((b) => b.setAttribute("aria-pressed", String(b === button)));
				pick(x);
			} },
			h("span", { class: midnight ? "accent" : "muted" }, name), picture(x.icon, x.day),
			h("span", { class: "column" }, h("b", { class: `is-${warmth(r, x.temp)}`, "--at": (x.temp - low) / span }, deg(x.temp))),
			h("span", { class: "drop", "--h": Math.min(1, x.rain / top) }),
			h("span", { class: "chance" }, x.prob >= 10 ? `${x.prob}%` : "\u00a0"),
			x.air !== null && h("span", { class: `dot is-${x.air_band}` }, String(x.air)));
		return button;
	}));
}

function hourFacts(r: Report, x: Hour): HTMLElement {
	const u = r.units;
	return h("div", { class: "more" }, h("h3", {}, `${dateOf(r, x.time) === dateOf(r, r.now) ? "" : `${weekday(r, x.time)} `}${clock(r, x.time)}: ${x.text}`),
		h("dl", { class: "facts" }, fact("Feels like", deg(x.feels)), fact("Rain", `${x.prob}%, ${amount(x.rain)} ${u.rain}`), x.snow > 0 && fact("Snow", `${amount(x.snow)} ${u.snow}`),
			fact("Wind", `${x.wind} ${u.wind} ${x.compass}`), fact("Gusts", `${x.gust} ${u.wind}`), fact("Humidity", `${x.humidity}%`), fact("Dew point", deg(x.dew)),
			fact("Clouds", `${x.cloud}%`), fact("Visibility", `${x.visibility} ${u.visibility}`), fact("Pressure", `${x.pressure} hPa`), fact("UV index", String(x.uv))));
}

// strip is a row of hours with the facts of the one tapped below it.
function strip(r: Report, hours: Hour[]): HTMLElement {
	const more = h("div", {});
	let open: Hour | null = null;
	return h("div", {}, hourColumns(r, hours, (x) => {
		open = open === x ? null : x;
		more.replaceChildren(...(open ? [hourFacts(r, open)] : []));
	}), more);
}

function hoursCard(r: Report): HTMLElement {
	return h("section", { class: "card" }, h("h2", {}, "Hours"), strip(r, r.hours.slice(r.now_index, r.now_index + 30)));
}

function daysCard(r: Report): HTMLElement {
	const low = Math.min(...r.days.map((d) => d.min)), high = Math.max(...r.days.map((d) => d.max));
	return h("section", { class: "card" }, h("h2", {}, "Days"), ...r.days.map((d) => dayRow(r, d, low, high - low || 1)));
}

function dayRow(r: Report, d: Day, low: number, span: number): HTMLElement {
	const row = h("details", { class: "day" }, h("summary", {},
		h("span", { class: "name" }, d.name === "Today" ? "Today" : `${weekday(r, d.time + 3 * 3600)} ${Number(d.date.slice(8))}`), picture(d.icon, true),
		h("span", { class: "chance" }, d.prob >= 10 ? `${d.prob}%` : ""), h("span", { class: `low is-${warmth(r, d.min)}` }, deg(d.min)),
		h("span", { class: "span" }, h("i", { "--from": (d.min - low) / span, "--to": (d.max - low) / span })),
		h("span", { class: `is-${warmth(r, d.max)}` }, h("b", {}, deg(d.max))),
		h("span", { class: `dot is-${d.air_band ?? "none"}`, title: d.air_text ? `Air: ${d.air_text}` : "" })));
	// Made when it is opened: ten days of hours are a lot of elements.
	row.addEventListener("toggle", () => {
		if (!row.open || row.children.length > 1) return;
		const u = r.units;
		row.append(h("div", { class: "more" }, h("h3", {}, d.text), h("dl", { class: "facts" },
			fact("Rain", `${d.prob}%, ${amount(d.rain)} ${u.rain}`), d.snow > 0 && fact("Snow", `${amount(d.snow)} ${u.snow}`),
			fact("Wind", `${d.wind} ${u.wind}`), fact("Gusts", `${d.gust} ${u.wind}`), fact("UV index", `${d.uv}, ${d.uv_text.toLowerCase()}`, d.uv_band),
			d.sunrise > 0 && fact("Sunrise", clock(r, d.sunrise)), d.sunset > 0 && fact("Sunset", clock(r, d.sunset)),
			d.name === "Today" && fact("Moon", r.moon.text), d.air_text && fact("Air, worst", d.air_text, d.air_band)),
			strip(r, r.hours.filter((x) => dateOf(r, x.time) === d.date))));
	});
	return row;
}

// bar is a value on its scale.
function bar(share: number, band: string): HTMLElement {
	return h("span", { class: `bar is-${band}`, "aria-hidden": "true" }, h("i", { "--w": Math.max(0.03, Math.min(1, share)) }));
}

function airCard(r: Report, devices: () => void): HTMLElement {
	const a = r.air;
	if (!a) return h("section", { class: "card" }, h("h2", {}, "Air"), h("p", { class: "muted" }, "There is no air data for this place right now."));
	return h("details", { class: "card air" }, h("summary", {}, h("h2", {}, "Air"),
		h("p", {}, h("b", { class: `is-${a.band} mark` }, `${a.text} ${a.index}`), a.main && h("span", { class: "muted" }, `mostly ${a.main}`)),
		h("p", {}, a.advice), a.cleanest && h("p", { class: "muted" }, `Cleanest ${a.cleanest}`)), airMore(a, devices));
}

function airMore(a: Air, devices: () => void): HTMLElement {
	const top = a.scale === "us" ? 300 : 100;
	return h("div", { class: "more" }, ...a.pollutants.map((p) => h("div", { class: "pollutant" }, h("b", {}, p.label), bar(p.index / top, p.band),
		h("span", {}, h("span", { class: `is-${p.band}` }, p.text), h("span", { class: "muted" }, ` ${amount(p.value)} µg/m³`)), h("small", { class: "muted" }, p.about))),
	h("p", { class: "muted" }, `${a.scale_label}. ${a.source}${a.calculated === null ? "" : ` The model says ${a.calculated}.`}`),
	h("button", { type: "button", class: "plain", onclick: devices }, icon("places"), "Devices on the map"));
}

function pollenCard(r: Report): HTMLElement | null {
	const there = r.pollen.filter((p) => p.level !== 0);
	if (r.pollen.length === 0) return null;
	return h("section", { class: "card" }, h("h2", {}, "Pollen"), there.length === 0 && h("p", { class: "muted" }, "None today."),
		...there.map((p) => h("div", { class: "pollen" }, h("b", {}, p.label), p.level > 0 && bar(p.level / 4, p.band),
			h("span", { class: p.band && `is-${p.band}` }, p.text || `${p.value} grains/m³`))));
}

function foot(r: Report): HTMLElement {
	return h("footer", { class: "muted" }, `Updated ${age(r.now - r.fetched)}. `, !r.alerts_ok && "Official warnings could not be asked for. ",
		r.model && `Forecast: ${r.model}. `, "Data: ", link("https://open-meteo.com/", "Open-Meteo.com"), " (CC BY 4.0), ", link("https://atmosphere.copernicus.eu/", "CAMS ENSEMBLE"), ", ", link("https://sensor.community/", "Sensor.Community"), ", GeoNames, ", link("https://www.openstreetmap.org/copyright", "© OpenStreetMap"), ".");
}
