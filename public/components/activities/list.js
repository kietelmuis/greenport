import { html, useEffect, useRef, useState } from "../preact.js";
import { PAGE, api, remember } from "./data.js";
import { Card, Icon, prefersReducedMotion } from "./ui.js";

const FILTERS = [
	{ key: "target_group_id", facet: "target_groups", label: "Doelgroep" },
	{ key: "theme_id", facet: "themes", label: "Thema" },
	{ key: "format_type_id", facet: "format_types", label: "Toepassing" },
	{ key: "duration_bucket_id", facet: "duration_buckets", label: "Duur" },
	{ key: "organizer_id", facet: "organizers", label: "Organisator" },
];

const EMPTY = { search: "", picked: [], page: 1 };

function toParams({ search, picked }) {
	const p = new URLSearchParams(picked);

	if (search) p.set("search", search);

	return p;
}

const MAX_SLOTS = 10;

function pageSlots(current, pages) {
	if (pages <= MAX_SLOTS) return Array.from({ length: pages }, (_, i) => i + 1);
	const range = (a, b) => Array.from({ length: b - a + 1 }, (_, i) => a + i);

	if (current <= MAX_SLOTS - 4) return [...range(1, MAX_SLOTS - 2), "…", pages];
	if (current > pages - (MAX_SLOTS - 4)) return [1, "…", ...range(pages - (MAX_SLOTS - 3), pages)];

	return [1, "…", ...range(current - 2, current + 2), "…", pages];
}

function Pager({ page, total, onPage }) {
	const pages = Math.ceil(total / PAGE);
	const step = (label, n, name) => html`
		<button class="pager__btn pager__step" type="button" aria-label=${label} disabled=${n < 1 || n > pages} onClick=${() => onPage(n)}>
			<${Icon} cls="pager__icon" name=${name} />
		</button>`;
	return html`
		<nav class="pager" aria-label="Paginering" hidden=${pages <= 1}>
			${step("Vorige pagina", page - 1, "back")}
			${pageSlots(page, pages).map((n) =>
				n === "…"
					? html`<span class="pager__gap" aria-hidden="true">…</span>`
					: html`<button class="pager__btn" type="button" aria-label=${`Pagina ${n}`} aria-current=${n === page ? "page" : null} onClick=${() => onPage(n)}>${n}</button>`,
			)}
			${step("Volgende pagina", page + 1, "next")}
		</nav>`;
}

function FilterGroups({ facets, picked, onToggle }) {
	return FILTERS.map(
		({ key, facet, label }) => html`
			<fieldset class="filter-group">
				<legend>${label}</legend>
				<div class="chips">
					${facets[facet].map(
						(v) => html`
							<button key=${v.id} class="chip" type="button" aria-pressed=${String(picked.some(([k, id]) => k === key && id === v.id))} onClick=${() => onToggle(key, v.id)}>
								${v.name}<small>${v.count}</small>
							</button>`,
					)}
				</div>
			</fieldset>`,
	);
}

export function List({ hidden, visit }) {
	const [text, setText] = useState("");
	const [query, setQuery] = useState(EMPTY);
	const [data, setData] = useState(null);
	const [error, setError] = useState(null);
	const resultsRef = useRef();
	const scroll = useRef(false);

	useEffect(() => {
		const search = text.trim();

		if (search === query.search) return;
		const timer = setTimeout(() => setQuery((q) => ({ ...q, search, page: 1 })), 250);

		return () => clearTimeout(timer);
	}, [text, query.search]);

	useEffect(() => {
		const ctrl = new AbortController();
		const params = toParams(query);
		const paged = new URLSearchParams(params);
		paged.set("limit", PAGE);
		paged.set("offset", (query.page - 1) * PAGE);
		Promise.all([api("activities", { params: paged, signal: ctrl.signal }), api("activities/facets", { params, signal: ctrl.signal })])
			.then(([list, facets]) => {
				remember(list.items);
				setError(null);
				setData((old) => {
					const seen = new Set(old?.items.map((a) => a.id));
					const fresh = list.items.filter((a) => !seen.has(a.id)).map((a) => a.id);

					return { ...list, page: query.page, facets, fresh };
				});
			})
			.catch((err) => err.name !== "AbortError" && setError(err.message));
		return () => ctrl.abort();
	}, [query, visit]);

	useEffect(() => {
		if (!scroll.current) return;
		scroll.current = false;
		resultsRef.current.scrollIntoView({ behavior: prefersReducedMotion() ? "auto" : "smooth", block: "start" });
	}, [data]);

	const toggle = (key, id) =>
		setQuery((q) => {
			const rest = q.picked.filter(([k, v]) => k !== key || v !== id);

			return { ...q, page: 1, picked: rest.length < q.picked.length ? rest : [...rest, [key, id]] };
		});

	const goTo = (page) => {
		scroll.current = page !== data.page;
		setQuery((q) => ({ ...q, page }));
	};

	const reset = () => {
		setText("");
		setQuery({ ...EMPTY });
	};

	let count = "";

	if (data) {
		const from = data.total ? (data.page - 1) * PAGE + 1 : 0;
		count = `${from}–${data.total ? from + data.items.length - 1 : 0} van ${data.total} activiteiten`;
	}

	let cards = null;
	if (error) cards = html`<div class="empty">Kon activiteiten niet laden (${error}).</div>`;
	else if (data && !data.items.length) cards = html`<div class="empty">Geen activiteiten gevonden. Probeer minder filters.</div>`;
	else if (data) cards = data.items.map((a) => html`<${Card} key=${a.id} a=${a} enter=${data.fresh.includes(a.id) ? data.fresh.indexOf(a.id) : null} />`);

	return html`
		<div id="list-view" hidden=${hidden}>
			<header class="browser__intro header__caption">
				<h1>Ontdek <span>activiteiten</span></h1>
				<p>Filter op doelgroep, thema en toepassing en open een activiteit voor de volledige beschrijving en contactpersoon.</p>
			</header>
			<div class="browser__layout">
				<aside class="filters" aria-label="Filters">
					<div class="filters__head">
						<h2>Filters</h2>
						<button class="filters__reset" type="button" onClick=${reset}>Wis alles</button>
					</div>
					<input class="search" type="search" placeholder="Zoeken…" aria-label="Zoeken" value=${text} onInput=${(e) => setText(e.target.value)} />
					<div id="filter-groups">
						${data && html`<${FilterGroups} facets=${data.facets} picked=${query.picked} onToggle=${toggle} />`}
					</div>
				</aside>
				<section class="results" aria-live="polite" ref=${resultsRef}>
					<div class="results__bar"><strong>Resultaten</strong><span id="count">${count}</span></div>
					<div class="grid">${cards}</div>
					${data && html`<${Pager} page=${data.page} total=${data.total} onPage=${goTo} />`}
				</section>
			</div>
		</div>`;
}
