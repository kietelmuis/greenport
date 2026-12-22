import { html } from "../preact.js";

const ICONS = {
    back: "M15.5 5l-7 7 7 7",
    next: "M8.5 5l7 7-7 7",
    down: "M6 9l6 6 6-6",
    check: "M5 12.5l4.5 4.5L19 7.5",
    external: "M14 4h6v6M20 4l-9 9M18 14v6H4V6h6",
    pencil: "M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z M15 5l4 4",
    eye: "M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6Z",
    eyeOff: "M3 3l18 18 M10.6 5.1A10 10 0 0 1 12 5c6.5 0 10 7 10 7a17 17 0 0 1-3.2 4.2 M6.6 6.6A17 17 0 0 0 2 12s3.5 7 10 7a9.7 9.7 0 0 0 5.4-1.6 M9.9 9.9a3 3 0 0 0 4.2 4.2",
};

/** Decorative SVG icon from `ICONS`, hidden from screen readers. */
export const Icon = ({ className, name }) => html`
	<span class=${className} aria-hidden="true">
		<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round">
			<path d=${ICONS[name]} />
		</svg>
	</span>`;

/** An activity's category labels plus any `extra` ones; labels that match a `picked` filter are accented. */
export function Tags({ activity, extra = [], picked = [] }) {
    const tags = [
        { key: "target_group_id", name: activity.target_group?.name },
        { key: "sub_target_group_id", name: activity.sub_target_group?.name },
        { key: "theme_id", name: activity.theme?.name },
        { key: "format_type_id", name: activity.format_type?.name },
    ].filter((tag) => tag.name);

    const isPicked = (key) =>
        picked.some(
            ([pickedKey, id]) => pickedKey === key && id === activity[key],
        );

    return html`
		<div class="tags">
			${tags.map(({ key, name }) =>
                isPicked(key)
                    ? html`<span class="tag tag--accent">✓ ${name}</span>`
                    : html`<span class="tag">${name}</span>`,
            )}
			${extra.map((label) => html`<span class="tag">${label}</span>`)}
		</div>`;
}

/** Link to an activity; `enterIndex` staggers the enter animation, leave it empty for none. */
export const Card = ({ activity, enterIndex, picked }) => html`
	<a class=${enterIndex == null ? "card" : "card enter"} style=${enterIndex == null ? null : `--i:${Math.min(enterIndex, 10)}`} href=${`#/activiteit/${activity.id}`}>
		<h3>${activity.title}</h3>
		${activity.organizer && html`<span class="card__org">${activity.organizer.name}</span>`}
		<${Tags} activity=${activity} picked=${picked} />
		<p>${activity.description}</p>
		<${Icon} className="card__more" name="next" />
	</a>`;

/** Link with a back arrow, shown at the top of a page. */
export const BackLink = ({ href, children }) => html`
	<a class="detail__back" href=${href}><${Icon} className="detail__back-icon" name="back" />${children}</a>`;

/** Checkbox styled as a toggle; props other than `label` go to the input. */
export const Switch = ({ label, ...input }) => html`
	<label class="switch">
		<input type="checkbox" class="switch__input" ...${input} />
		<span class="switch__track" aria-hidden="true"><span class="switch__knob"></span></span>
		<span>${label}</span>
	</label>`;

export const prefersReducedMotion = () =>
    matchMedia("(prefers-reduced-motion: reduce)").matches;
