// Times are shown as the clocks of the place say, not those of the
// reader.
import type { Alert, Report } from "./api.js";

const formats = new Map<string, Intl.DateTimeFormat>();

function format(zone: string, options: Intl.DateTimeFormatOptions): Intl.DateTimeFormat {
	const key = zone + JSON.stringify(options);
	let f = formats.get(key);
	if (!f) {
		f = new Intl.DateTimeFormat("en-GB", { ...options, timeZone: zone });
		formats.set(key, f);
	}
	return f;
}

export function clock(r: Report, unix: number): string {
	const [hour, minute] = format(r.zone, { hour: "2-digit", minute: "2-digit", hourCycle: "h23" }).format(unix * 1000).split(":").map(Number) as [number, number];
	const mm = String(minute).padStart(2, "0");
	if (r.clock === 24) return `${String(hour).padStart(2, "0")}:${mm}`;
	return `${hour % 12 || 12}:${mm} ${hour < 12 ? "am" : "pm"}`;
}

export function hourOf(r: Report, unix: number): string {
	const t = clock(r, unix);
	return r.clock === 24 ? t.slice(0, 2) : t.replace(/:\d\d /, "\u00a0");
}

export function dateOf(r: Report, unix: number): string {
	return format(r.zone, { year: "numeric", month: "2-digit", day: "2-digit" }).format(unix * 1000).split("/").reverse().join("-");
}

export function weekday(r: Report, unix: number): string {
	return format(r.zone, { weekday: "short" }).format(unix * 1000);
}

export function stamp(r: Report, unix: number): string {
	return dateOf(r, unix) === dateOf(r, r.now) ? clock(r, unix) : `${weekday(r, unix)} ${clock(r, unix)}`;
}

export function alertTime(r: Report, a: Alert): string {
	return [a.from > r.now && `from ${stamp(r, a.from)}`, a.to > 0 && `until ${stamp(r, a.to)}`].filter(Boolean).join(", ");
}

export function age(seconds: number): string {
	if (seconds < 90) return "just now";
	if (seconds < 3600) return `${Math.floor(seconds / 60)} min ago`;
	if (seconds < 48 * 3600) return `${Math.floor(seconds / 3600)} h ago`;
	return `${Math.floor(seconds / 86400)} days ago`;
}
