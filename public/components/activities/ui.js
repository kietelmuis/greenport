import { html } from "../preact.js";

export const ICONS = {
	back: "M15.5 5l-7 7 7 7",
	next: "M8.5 5l7 7-7 7",
	down: "M6 9l6 6 6-6",
	check: "M5 12.5l4.5 4.5L19 7.5",
	external: "M14 4h6v6M20 4l-9 9M18 14v6H4V6h6",
	pencil: "M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z M15 5l4 4",
	eye: "M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6Z",
	eyeOff: "M3 3l18 18 M10.6 5.1A10 10 0 0 1 12 5c6.5 0 10 7 10 7a17 17 0 0 1-3.2 4.2 M6.6 6.6A17 17 0 0 0 2 12s3.5 7 10 7a9.7 9.7 0 0 0 5.4-1.6 M9.9 9.9a3 3 0 0 0 4.2 4.2",
};

export const Icon = ({ cls, name }) => html`
	<span class=${cls} aria-hidden="true">
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round">
			<path d=${ICONS[name]} />
		</svg>
	</span>`;

export function Tags({ a, extra = [] }) {
	const names = [a.target_group?.name, a.sub_target_group?.name, a.theme?.name, a.format_type?.name].filter(Boolean);

	return html`
		<div class="tags">
			${names.map((t, i) => html`<span class=${i === 0 ? "tag tag--accent" : "tag"}>${t}</span>`)}
			${extra.map((t) => html`<span class="tag">${t}</span>`)}
		</div>`;
}

export const Card = ({ a, enter }) => html`
	<a class=${enter == null ? "card" : "card enter"} style=${enter == null ? null : `--i:${Math.min(enter, 10)}`} href=${`#/activiteit/${a.id}`}>
		<h3>${a.title}</h3>
		${a.organizer && html`<span class="card__org">${a.organizer.name}</span>`}
		<${Tags} a=${a} />
		<p>${a.description}</p>
		<${Icon} cls="card__more" name="next" />
	</a>`;

export const BackLink = ({ href, children }) => html`
	<a class="detail__back" href=${href}><${Icon} cls="detail__back-icon" name="back" />${children}</a>`;

export const Switch = ({ label, ...input }) => html`
	<label class="switch">
		<input type="checkbox" class="switch__input" ...${input} />
		<span class="switch__track" aria-hidden="true"><span class="switch__knob"></span></span>
		<span>${label}</span>
	</label>`;

export function safeUrl(u) {
	if (!u) return null;
	try {
		const p = new URL(u, location.href);

		return p.protocol === "http:" || p.protocol === "https:" ? p.href : null;
	} catch {
		return null;
	}
}

export const prefersReducedMotion = () => matchMedia("(prefers-reduced-motion: reduce)").matches;
