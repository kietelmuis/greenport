import { FILTERS, PAGE, api, params, remember, resetState, results, state } from "./data.js";
import { chevron, h, icon, prefersReducedMotion, tags } from "./dom.js";

let ctrl; // aborts in-flight requests when filters change
let pageCtrl; // aborts an in-flight page change

const chipRefs = []; // { f, id, btn, count }

// chips are built once and updated in place, so they keep focus and animate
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

// cards that weren't on screen before fade in
let shown = new Set();

function renderResults() {
	const { items, total, page } = results;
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

// filters changed: first page + facet counts, cancelling anything still in flight
export async function refresh() {
	ctrl?.abort();
	pageCtrl?.abort();
	ctrl = new AbortController();
	results.page = 1;
	try {
		const [list, facets] = await Promise.all([api("activities", params(0), ctrl.signal), api("activities/facets", params(), ctrl.signal)]);
		results.items = list.items;
		results.total = list.total;
		remember(results.items);
		if (!chipRefs.length) buildFilters(facets);
		updateFilters(facets);
		renderResults();
	} catch (err) {
		if (err.name !== "AbortError") showError(err);
	}
}

async function fetchPage(n) {
	pageCtrl?.abort();
	pageCtrl = new AbortController();
	const list = await api("activities", params((n - 1) * PAGE), pageCtrl.signal);
	results.page = n;
	results.items = list.items;
	results.total = list.total;
	remember(results.items);
	renderResults();
}

// change page only: facets stay as they are
async function goToPage(n) {
	if (n === results.page) return;
	try {
		await fetchPage(n);
		document.querySelector(".results").scrollIntoView({ behavior: prefersReducedMotion() ? "auto" : "smooth", block: "start" });
	} catch (err) {
		if (err.name !== "AbortError") showError(err);
	}
}

// re-fetch the page on screen, e.g. after an activity was edited
export async function reloadPage() {
	try {
		await fetchPage(results.page);
	} catch (err) {
		if (err.name !== "AbortError") showError(err);
	}
}

// up to MAX_SLOTS numbered slots: first, last, a window around the current page, and "…" gaps
const MAX_SLOTS = 10;

function pageSlots(current, pages) {
	if (pages <= MAX_SLOTS) return Array.from({ length: pages }, (_, i) => i + 1);
	const range = (a, b) => Array.from({ length: b - a + 1 }, (_, i) => a + i);
	if (current <= MAX_SLOTS - 4) return [...range(1, MAX_SLOTS - 2), "…", pages]; // 1..8 … N
	if (current > pages - (MAX_SLOTS - 4)) return [1, "…", ...range(pages - (MAX_SLOTS - 3), pages)]; // 1 … N-7..N
	return [1, "…", ...range(current - 2, current + 2), "…", pages]; // 1 … c-2..c+2 … N
}

function renderPager() {
	const { page, total } = results;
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

export function initFilters() {
	let timer;
	document.querySelector("#search").addEventListener("input", (e) => {
		state.search = e.target.value.trim();
		clearTimeout(timer);
		timer = setTimeout(refresh, 250); // one request per pause in typing
	});
	document.querySelector("#reset").addEventListener("click", () => {
		resetState();
		document.querySelector("#search").value = "";
		refresh();
	});
}
