// Text is always set via textContent, so API data can't inject HTML.
export function h(tag, props = {}, ...children) {
	const el = document.createElement(tag);
	for (const [k, v] of Object.entries(props)) {
		if (v == null || v === false) continue;
		if (k === "class") el.className = v;
		else if (k.startsWith("on")) el.addEventListener(k.slice(2), v);
		else el.setAttribute(k, v === true ? "" : v);
	}
	el.append(...children.flat().filter((c) => c != null && c !== false));
	return el;
}

export const icon = (cls, path) => {
	const t = document.createElement("template");
	t.innerHTML = `<span class="${cls}" aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"><path d="${path}"/></svg></span>`;
	return t.content.firstElementChild;
};
export const chevron = () => icon("card__more", "M8.5 5l7 7-7 7");
export const chevronBack = () => icon("detail__back-icon", "M15.5 5l-7 7 7 7");
export const pencil = () => icon("detail__edit-icon", "M17 3a2.85 2.83 0 1 1 4 4L7.5 20.5 2 22l1.5-5.5Z M15 5l4 4");

export function tags(a, accent) {
	return h(
		"div",
		{ class: "tags" },
		[a.target_group?.name, a.sub_target_group?.name, a.theme?.name, a.format_type?.name]
			.filter(Boolean)
			.map((t, i) => h("span", { class: "tag" + (i === 0 && accent ? " tag--accent" : "") }, t)),
	);
}

// activity card linking to its detail page; props are merged onto the <a>
export function card(a, props = {}) {
	return h(
		"a",
		{ ...props, class: "card" + (props.class ? " " + props.class : ""), href: `#/activiteit/${a.id}` },
		h("h3", {}, a.title),
		a.organizer && h("span", { class: "card__org" }, a.organizer.name),
		tags(a, true),
		h("p", {}, a.description),
		chevron(),
	);
}

// only allow http(s) links from the API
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
