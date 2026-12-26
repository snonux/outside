// A map one can move and zoom, made of the pictures the server hands on
// (internal/server/stations.go), with marks on it. Small enough to need
// no library.
import { h, iconButton, link } from "./dom.js";

export interface Point { lat: number; lon: number }
export interface Mark extends Point { id: string; text: string; band: string; label: string }

export const TILE = 256;
export const MIN_ZOOM = 9, MAX_ZOOM = 17; // closer says nothing more, wider is too much to ask for

// project is where a point lies on the world drawn at a zoom, in pixels
// from its north-west corner; unproject is the way back.
export function project(p: Point, zoom: number): [number, number] {
	const size = TILE * 2 ** zoom, lat = Math.max(-85, Math.min(85, p.lat)) * Math.PI / 180;
	return [(p.lon + 180) / 360 * size, (1 - Math.asinh(Math.tan(lat)) / Math.PI) / 2 * size];
}

export function unproject(x: number, y: number, zoom: number): Point {
	const size = TILE * 2 ** zoom;
	return { lat: Math.atan(Math.sinh(Math.PI * (1 - 2 * y / size))) * 180 / Math.PI, lon: x / size * 360 - 180 };
}

// box is what a map of a size shows: south, west, north, east.
export function box(center: Point, zoom: number, width: number, height: number): [number, number, number, number] {
	const [x, y] = project(center, zoom);
	const nw = unproject(x - width / 2, y - height / 2, zoom), se = unproject(x + width / 2, y + height / 2, zoom);
	return [se.lat, nw.lon, nw.lat, se.lon];
}

export interface View { el: HTMLElement; box: () => [number, number, number, number]; marks: (marks: Mark[], chosen: string) => void; close: () => void }

const place = (e: HTMLElement, x: number, y: number) => { e.style.transform = `translate(${Math.round(x)}px, ${Math.round(y)}px)`; };

function sign(m: Mark, chosen: boolean, picked: (id: string) => void): HTMLElement {
	return h("button", { type: "button", class: `sign is-${m.band || "none"}`, title: m.label, "aria-label": m.label, "aria-pressed": String(chosen), onclick: () => picked(m.id) }, h("span", {}, m.text));
}

// tiles lays the pictures that are in sight on the ground, and takes
// away the others.
function tiles(ground: HTMLElement, picture: (z: number, x: number, y: number) => Promise<string>): (left: number, top: number, width: number, height: number, zoom: number) => void {
	const laid = new Map<string, HTMLImageElement>();
	const add = (key: string, zoom: number, x: number, y: number) => {
		const img = h("img", { alt: "", draggable: "false" });
		laid.set(key, img);
		ground.append(img);
		void picture(zoom, x, y).then((src) => { img.src = src; }, () => { /* a hole in the ground; the marks still stand */ });
		return img;
	};
	return (left, top, width, height, zoom) => {
		const n = 2 ** zoom, needed = new Set<string>();
		for (let y = Math.max(0, Math.floor(top / TILE)); y <= Math.min(n - 1, Math.floor((top + height) / TILE)); y++) {
			for (let x = Math.floor(left / TILE); x <= Math.floor((left + width) / TILE); x++) {
				const key = `${zoom}/${x}/${y}`;
				needed.add(key);
				place(laid.get(key) ?? add(key, zoom, ((x % n) + n) % n, y), x * TILE - left, y * TILE - top);
			}
		}
		for (const [key, img] of laid) if (!needed.has(key)) { img.remove(); laid.delete(key); }
	};
}

// mapView draws around a point. picture gives the address of a tile,
// moved is told when the map has come to rest, picked which mark was
// tapped.
export function mapView(start: Point, picture: (z: number, x: number, y: number) => Promise<string>, moved: () => void, picked: (id: string) => void): View {
	let center = start, zoom = 13, timer = 0, marks: Mark[] = [], chosen = "";
	const ground = h("div", { class: "ground" }), signs = h("div", { class: "signs" });
	const el = h("div", { class: "map", tabindex: 0, role: "application", "aria-label": "Map of the devices; arrows move it, plus and minus zoom" }, ground, signs,
		h("div", { class: "zoom" }, iconButton("plus", "Closer", () => zoomTo(zoom + 1)), iconButton("minus", "Further away", () => zoomTo(zoom - 1))),
		h("small", { class: "credit" }, link("https://www.openstreetmap.org/copyright", "© OpenStreetMap contributors")));
	const lay = tiles(ground, picture);

	function draw(): void {
		const w = el.clientWidth, hgt = el.clientHeight, [cx, cy] = project(center, zoom);
		const left = cx - w / 2, top = cy - hgt / 2;
		lay(left, top, w, hgt, zoom);
		signs.classList.toggle("far", zoom < 12); // dots: there is no room for numbers
		const at = (p: Point): [number, number] => { const [x, y] = project(p, zoom); return [x - left, y - top]; };
		signs.replaceChildren(...marks.filter((m) => { const [x, y] = at(m); return x > -20 && y > -20 && x < w + 20 && y < hgt + 20; }).map((m) => {
			const b = sign(m, m.id === chosen, picked);
			place(b, ...at(m));
			return b;
		}));
		const home = h("i", { class: "home" });
		place(home, ...at(start));
		signs.append(home);
	}
	function go(to: Point, z = zoom): void {
		center = { lat: Math.max(-85, Math.min(85, to.lat)), lon: ((to.lon + 540) % 360) - 180 };
		zoom = Math.max(MIN_ZOOM, Math.min(MAX_ZOOM, z));
		draw();
		clearTimeout(timer);
		timer = window.setTimeout(moved, 400);
	}
	const zoomTo = (z: number) => go(center, z);
	const by = (dx: number, dy: number) => { const [x, y] = project(center, zoom); go(unproject(x + dx, y + dy, zoom)); };
	hands(el, by, (step) => zoomTo(zoom + step));
	const seen = new ResizeObserver(draw);
	seen.observe(el);
	return {
		el, box: () => box(center, zoom, el.clientWidth, el.clientHeight),
		marks: (m, c) => { marks = m; chosen = c; draw(); },
		close: () => { clearTimeout(timer); seen.disconnect(); },
	};
}

// hands are the ways to move a map: a finger or the mouse, two fingers,
// the wheel and the keys.
function hands(el: HTMLElement, by: (dx: number, dy: number) => void, zoom: (step: number) => void): void {
	const down = new Map<number, PointerEvent>();
	let apart = 0, turned = 0;
	const width = () => { const [a, b] = [...down.values()]; return a && b ? Math.hypot(a.clientX - b.clientX, a.clientY - b.clientY) : 0; };
	el.addEventListener("pointerdown", (e) => {
		if ((e.target as Element).closest("button, a")) return;
		el.setPointerCapture(e.pointerId);
		down.set(e.pointerId, e);
		apart = width();
	});
	el.addEventListener("pointermove", (e) => {
		const last = down.get(e.pointerId);
		if (!last) return;
		down.set(e.pointerId, e);
		if (down.size === 1) return by(last.clientX - e.clientX, last.clientY - e.clientY);
		const now = width();
		if (apart > 0 && (now > apart * 1.5 || now < apart / 1.5)) {
			zoom(now > apart ? 1 : -1);
			apart = now;
		}
	});
	for (const end of ["pointerup", "pointercancel"] as const) el.addEventListener(end, (e) => { down.delete(e.pointerId); apart = width(); });
	el.addEventListener("wheel", (e) => {
		e.preventDefault();
		turned += e.deltaY;
		if (Math.abs(turned) < 60) return;
		zoom(turned > 0 ? -1 : 1);
		turned = 0;
	}, { passive: false });
	el.addEventListener("keydown", (e) => {
		const move = ({ ArrowLeft: [-80, 0], ArrowRight: [80, 0], ArrowUp: [0, -80], ArrowDown: [0, 80] } as Record<string, [number, number]>)[e.key];
		if (move) by(...move);
		else if (e.key === "+" || e.key === "-") zoom(e.key === "+" ? 1 : -1);
		else return;
		e.preventDefault();
		e.stopPropagation();
	});
}
