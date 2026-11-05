const css = document.createElement("link");
css.rel = "stylesheet";
css.href = new URL("./activities.css", import.meta.url);
document.head.append(css);

const PAGE = 10;

// Filter definitions: query param (= state key) and the matching list in /api/activities/facets.
const FILTERS = [
	{ key: "target_group_id", facet: "target_groups", label: "Doelgroep" },
	{ key: "theme_id", facet: "themes", label: "Thema" },
	{ key: "format_type_id", facet: "format_types", label: "Toepassing" },
	{ key: "duration_bucket_id", facet: "duration_buckets", label: "Duur" },
	{ key: "organizer_id", facet: "organizers", label: "Organisator" },
];

const state = { search: "", ...Object.fromEntries(FILTERS.map((f) => [f.key, null])) };
let items = []; // activities loaded so far for the current filters
let total = 0; // total matching on the server
let page = 1; // current 1-based page
let ctrl; // aborts in-flight requests when filters change
let pageCtrl; // aborts an in-flight page change
const byId = new Map(); // everything we've seen, for the detail page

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

const chipRefs = []; // { f, id, btn, count }

function buildFilters(facets) {
	document.querySelector("#filter-groups").replaceChildren(
		...FILTERS.map((f) =>
			h(
				"fieldset",
				{ class: "filter-group" },
				h("legend", {}, f.label),
				h(
					"div",
					{ class: "chips" },
					facets[f.facet].map((v) => {
						const count = h("small", {});
						const btn = h(
							"button",
							{
								class: "chip",
								type: "button",
								onclick: () => {
									state[f.key] = state[f.key] === v.id ? null : v.id;
									refresh();
								},
							},
							v.name,
							count,
						);
						chipRefs.push({ f, id: v.id, btn, count });
						return btn;
					}),
				),
			),
		),
	);
}

// counts come from the server: matches per value given the *other* active filters
function updateFilters(facets) {
	const counts = new Map(FILTERS.flatMap((f) => facets[f.facet].map((v) => [`${f.key}:${v.id}`, v.count])));
	for (const { f, id, btn, count } of chipRefs) {
		count.textContent = String(counts.get(`${f.key}:${id}`) ?? 0);
		btn.setAttribute("aria-pressed", String(state[f.key] === id));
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
	const fresh = items.filter((a) => !shown.has(a.id));
	shown = new Set(items.map((a) => a.id));
	const from = total ? (page - 1) * PAGE + 1 : 0;
	document.querySelector("#count").textContent = `${from}–${from + items.length - (total ? 1 : 0)} van ${total} activiteiten`;
	renderPager();
	document.querySelector("#grid").replaceChildren(
		...(items.length
			? items.map((a) =>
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

function showError(err) {
	document.querySelector("#grid").replaceChildren(h("div", { class: "empty" }, `Kon activiteiten niet laden (${err.message}).`));
}

function params(offset) {
	const p = new URLSearchParams();
	for (const f of FILTERS) if (state[f.key] != null) p.set(f.key, state[f.key]);
	if (state.search) p.set("search", state.search);
	if (offset != null) p.set("limit", PAGE), p.set("offset", offset);
	return p;
}

async function api(path, p, signal) {
	const r = await fetch(`/api/${path}?${p}`, { signal });
	if (!r.ok) throw new Error(r.statusText);
	return r.json();
}

function remember(list) {
	for (const a of list) byId.set(a.id, a);
}

// filters changed: first page + facet counts, cancelling anything still in flight
async function refresh() {
	ctrl?.abort();
	pageCtrl?.abort();
	ctrl = new AbortController();
	page = 1;
	try {
		const [list, facets] = await Promise.all([api("activities", params(0), ctrl.signal), api("activities/facets", params(), ctrl.signal)]);
		items = list.items;
		total = list.total;
		remember(items);
		if (!chipRefs.length) buildFilters(facets);
		updateFilters(facets);
		renderResults();
	} catch (err) {
		if (err.name !== "AbortError") showError(err);
	}
}

// Up to MAX numbered slots: first, last, a window around the current page, and "…" gaps.
const MAX_SLOTS = 10;

function pageSlots(current, pages) {
	if (pages <= MAX_SLOTS) return Array.from({ length: pages }, (_, i) => i + 1);
	const range = (a, b) => Array.from({ length: b - a + 1 }, (_, i) => a + i);
	if (current <= MAX_SLOTS - 4) return [...range(1, MAX_SLOTS - 2), "…", pages]; // 1..8 … N
	if (current > pages - (MAX_SLOTS - 4)) return [1, "…", ...range(pages - (MAX_SLOTS - 3), pages)]; // 1 … N-7..N
	return [1, "…", ...range(current - 2, current + 2), "…", pages]; // 1 … c-2..c+2 … N
}

function renderPager() {
	const pager = document.querySelector("#pager");
	const pages = Math.ceil(total / PAGE);
	pager.hidden = pages <= 1;
	if (pages <= 1) return;

	const go = (n) => h("button", { class: "pager__btn", type: "button", "aria-label": `Pagina ${n}`, "aria-current": n === page ? "page" : null, onclick: () => goToPage(n) }, String(n));
	const step = (label, n, ic) => {
		const b = h("button", { class: "pager__btn pager__step", type: "button", "aria-label": label, disabled: n < 1 || n > pages, onclick: () => goToPage(n) });
		b.append(ic);
		return b;
	};
	pager.replaceChildren(
		step("Vorige pagina", page - 1, icon("pager__icon", "M15.5 5l-7 7 7 7")),
		...pageSlots(page, pages).map((s) => (s === "…" ? h("span", { class: "pager__gap", "aria-hidden": "true" }, "…") : go(s))),
		step("Volgende pagina", page + 1, icon("pager__icon", "M8.5 5l7 7-7 7")),
	);
}

// change page only: facets stay as they are
async function goToPage(n) {
	if (n === page) return;
	pageCtrl?.abort();
	pageCtrl = new AbortController();
	try {
		const list = await api("activities", params((n - 1) * PAGE), pageCtrl.signal);
		page = n;
		items = list.items;
		total = list.total;
		remember(items);
		renderResults();
		const reduce = matchMedia("(prefers-reduced-motion: reduce)").matches;
		document.querySelector(".results").scrollIntoView({ behavior: reduce ? "auto" : "smooth", block: "start" });
	} catch (err) {
		if (err.name !== "AbortError") showError(err);
	}
}

function detailSection(title, text) {
	return text ? h("section", {}, h("h3", {}, title), h("p", {}, text)) : null;
}

// Location card. The data has no address field yet, so Google searches by organizer name.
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
			src: `https://www.google.com/maps?q=${q}&hl=nl&output=embed`,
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
async function getActivity(id) {
	if (byId.has(id)) return byId.get(id);
	try {
		const r = await fetch(`/api/activities/${id}`);
		if (!r.ok) return null;
		const a = await r.json();
		byId.set(id, a);
		return a;
	} catch {
		return null;
	}
}

let firstRoute = true;

async function route() {
	const animate = !firstRoute;
	firstRoute = false;
	const hash = location.hash;
	const m = hash.match(/^#\/activiteit\/(\d+)$/);
	const list = document.querySelector("#list-view");
	const detail = document.querySelector("#detail");
	const act = m && (await getActivity(Number(m[1])));
	if (hash !== location.hash) return; // navigated again while loading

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
	let timer;
	document.querySelector("#search").addEventListener("input", (e) => {
		state.search = e.target.value.trim();
		clearTimeout(timer);
		timer = setTimeout(refresh, 250); // debounce: one request per pause in typing
	});
	document.querySelector("#reset").addEventListener("click", () => {
		for (const k of Object.keys(state)) state[k] = k === "search" ? "" : null;
		document.querySelector("#search").value = "";
		refresh();
	});

	window.addEventListener("hashchange", route);
	route();
	refresh();
}

init();
