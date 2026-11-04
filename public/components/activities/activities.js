const css = document.createElement("link");
css.rel = "stylesheet";
css.href = new URL("./activities.css", import.meta.url);
document.head.append(css);

// Filter definitions: key in the filter state -> how to read the value off an activity.
const FILTERS = [
	{ key: "target", label: "Doelgroep", get: (a) => a.target_group?.name },
	{ key: "theme", label: "Thema", get: (a) => a.theme?.name },
	{ key: "format", label: "Toepassing", get: (a) => a.format_type?.name },
	{ key: "duration", label: "Duur", get: (a) => a.duration_bucket?.label },
	{ key: "organizer", label: "Organisator", get: (a) => a.organizer?.name },
];

const state = { search: "", ...Object.fromEntries(FILTERS.map((f) => [f.key, null])) };
let all = [];

// Tiny DOM helper. Text is always set via textContent, so API data can't inject HTML.
function h(tag, props = {}, ...children) {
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

const matches = (a, skip) =>
	FILTERS.every((f) => f.key === skip || !state[f.key] || f.get(a) === state[f.key]) &&
	(!state.search ||
		[a.title, a.description, a.organizer?.name, a.theme?.name]
			.filter(Boolean)
			.join(" ")
			.toLowerCase()
			.includes(state.search.toLowerCase()));

const chipRefs = []; // { f, v, btn, count }

function buildFilters() {
	document.querySelector("#filter-groups").replaceChildren(
		...FILTERS.map((f) => {
			const values = [...new Set(all.map(f.get).filter(Boolean))].sort((x, y) => x.localeCompare(y, "nl"));
			return h(
				"fieldset",
				{ class: "filter-group" },
				h("legend", {}, f.label),
				h(
					"div",
					{ class: "chips" },
					values.map((v) => {
						const count = h("small", {});
						const btn = h(
							"button",
							{
								class: "chip",
								type: "button",
								onclick: () => {
									state[f.key] = state[f.key] === v ? null : v;
									render();
								},
							},
							v,
							count,
						);
						chipRefs.push({ f, v, btn, count });
						return btn;
					}),
				),
			);
		}),
	);
}

// counts reflect all *other* active filters, so you can see what a click would give
function updateFilters() {
	const pools = new Map(FILTERS.map((f) => [f.key, all.filter((a) => matches(a, f.key))]));
	for (const { f, v, btn, count } of chipRefs) {
		count.textContent = String(pools.get(f.key).filter((a) => f.get(a) === v).length);
		btn.setAttribute("aria-pressed", String(state[f.key] === v));
	}
}

// SF-Symbols-style chevron: rounded stroke, no text
const icon = (cls, path) => {
	const t = document.createElement("template");
	t.innerHTML = `<span class="${cls}" aria-hidden="true"><svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.6" stroke-linecap="round" stroke-linejoin="round"><path d="${path}"/></svg></span>`;
	return t.content.firstElementChild;
};
const chevron = () => icon("card__more", "M8.5 5l7 7-7 7");
const chevronBack = () => icon("detail__back-icon", "M15.5 5l-7 7 7 7");

function tags(a, accent) {
	return h(
		"div",
		{ class: "tags" },
		[a.target_group?.name, a.sub_target_group?.name, a.theme?.name, a.format_type?.name]
			.filter(Boolean)
			.map((t, i) => h("span", { class: "tag" + (i === 0 && accent ? " tag--accent" : "") }, t)),
	);
}

let shown = new Set();

function renderResults() {
	const list = all.filter((a) => matches(a));
	const fresh = list.filter((a) => !shown.has(a.id));
	shown = new Set(list.map((a) => a.id));
	document.querySelector("#count").textContent = `${list.length} van ${all.length} activiteiten`;
	document.querySelector("#grid").replaceChildren(
		...(list.length
			? list.map((a) =>
					h(
						"a",
						{
							class: "card" + (fresh.includes(a) ? " enter" : ""),
							style: `--i:${Math.min(fresh.indexOf(a), 10)}`,
							href: `#/activiteit/${a.id}`,
						},
						h("h3", {}, a.title),
						a.organizer && h("span", { class: "card__org" }, a.organizer.name),
						tags(a, true),
						h("p", {}, a.description),
						chevron(),
					),
				)
			: [h("div", { class: "empty" }, "Geen activiteiten gevonden. Probeer minder filters.")]),
	);
}

function render() {
	updateFilters();
	renderResults();
}

function detailSection(title, text) {
	return text ? h("section", {}, h("h3", {}, title), h("p", {}, text)) : null;
}

// Location card. The data has no address field yet, so the map searches by organizer name.
function locationCard(name) {
	const q = encodeURIComponent(name);
	return h(
		"section",
		{ class: "location" },
		h("h3", {}, "Locatie"),
		h("p", { class: "location__name" }, name),
		h("iframe", {
			class: "location__map",
			title: `Kaart van ${name}`,
			src: `https://www.google.com/maps?q=${q}&output=embed`,
			loading: "lazy",
			referrerpolicy: "no-referrer",
		}),
		h("a", { class: "btn btn--ghost", href: `https://www.google.com/maps/search/?api=1&query=${q}`, target: "_blank", rel: "noopener" }, "Open in Google Maps"),
	);
}

function renderDetail(a) {
	const facts = [a.duration_bucket?.label, a.language_code && a.language_code.toUpperCase()].filter(Boolean);
	const url = safeUrl(a.url);

	document.querySelector("#detail").replaceChildren(
		h(
			"header",
			{ class: "detail__hero" },
			h("a", { class: "detail__back", href: "#/" }, chevronBack(), "Alle activiteiten"),
			h("h1", {}, a.title),
			a.organizer && h("p", { class: "detail__org" }, a.organizer.name),
			h("div", { class: "tags" }, [...tags(a, true).children, ...facts.map((f) => h("span", { class: "tag" }, f))]),
		),
		h(
			"div",
			{ class: "detail__layout" },
			h(
				"div",
				{ class: "detail__main" },
				detailSection("Beschrijving", a.description),
				detailSection("Benodigdheden", a.requirements),
				detailSection("Voorkennis", a.prerequisites),
			),
			h(
				"div",
				{ class: "detail__side" },
				h(
					"aside",
					{ class: "contact" },
					h("h3", {}, "Contactpersoon"),
					a.contact_person || a.contact_email
						? h("p", { class: "contact__name" }, a.contact_person ?? a.organizer?.name ?? "Contact")
						: h("p", { class: "contact__none" }, "Geen contactpersoon bekend voor deze activiteit."),
					a.contact_email && h("a", { class: "btn", href: `mailto:${a.contact_email}` }, a.contact_email),
					url && h("a", { class: "btn btn--ghost", href: url, target: "_blank", rel: "noopener" }, "Website"),
				),
				a.organizer && locationCard(a.organizer.name),
			),
		),
	);
}

// hash router: "#/activiteit/<id>" shows the full-page detail, anything else the list
let firstRoute = true;

function route() {
	const animate = !firstRoute;
	firstRoute = false;
	const m = location.hash.match(/^#\/activiteit\/(\d+)$/);
	const list = document.querySelector("#list-view");
	const detail = document.querySelector("#detail");
	const act = m && all.find((a) => a.id === Number(m[1]));

	const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
	const useVT = animate && !!document.startViewTransition && !reduce && !list.hidden !== !m;

	const swap = () => {
		list.hidden = !!m;
		detail.hidden = !m;
		if (m) {
			if (act) renderDetail(act);
			else detail.replaceChildren(h("div", { class: "empty" }, "Activiteit niet gevonden. ", h("a", { href: "#/" }, "Terug naar alle activiteiten")));
		}
		detail.classList.toggle("animate", animate && !useVT);
		window.scrollTo(0, 0);
	};

	if (useVT) {
		document.documentElement.dataset.nav = m ? "forward" : "back";
		document.startViewTransition(swap);
	} else swap();
}

// only allow http(s) links from the API
function safeUrl(u) {
	try {
		const p = new URL(u, location.href);
		return p.protocol === "http:" || p.protocol === "https:" ? p.href : null;
	} catch {
		return null;
	}
}

function init() {
	document.querySelector("#search").addEventListener("input", (e) => {
		state.search = e.target.value.trim();
		render();
	});
	document.querySelector("#reset").addEventListener("click", () => {
		for (const k of Object.keys(state)) state[k] = k === "search" ? "" : null;
		document.querySelector("#search").value = "";
		render();
	});

	window.addEventListener("hashchange", route);

	fetch("/api/activities")
		.then((r) => (r.ok ? r.json() : Promise.reject(new Error(r.statusText))))
		.then((data) => {
			all = data;
			buildFilters();
			render();
			route();
		})
		.catch((err) => {
			document.querySelector("#grid").replaceChildren(h("div", { class: "empty" }, `Kon activiteiten niet laden (${err.message}).`));
		});
}

init();
