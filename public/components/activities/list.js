import { html, useEffect, useRef, useState } from "../preact.js";
import { PAGE_SIZE, cacheActivities, fetchJson } from "../shared/data.js";
import { Card, Icon, prefersReducedMotion } from "../shared/ui.js";

const FILTERS = [
    { key: "target_group_id", filter: "target_groups", label: "Doelgroep" },
    { key: "sub_target_group_id", filter: "sub_target_groups", label: "Subdoelgroep" },
    { key: "theme_id", filter: "themes", label: "Thema" },
    { key: "format_type_id", filter: "format_types", label: "Toepassing" },
    { key: "duration_bucket_id", filter: "duration_buckets", label: "Duur" },
];

const EMPTY = { search: "", picked: [], page: 1 };

/** API query string for the search text and the picked `[key, id]` filters. */
function toParams({ search, picked }) {
    const params = new URLSearchParams(picked);

    if (search) params.set("search", search);

    return params;
}

const range = (start, end) =>
    Array.from({ length: end - start + 1 }, (_, i) => start + i);

/** Page numbers for the pager, with "…" for skipped ranges. */
function pageSlots(current, pages) {
    // Few pages: show all e.g. 1 2 3 4 5
    if (pages <= 10) return range(1, pages);
    // Near the start: 1 2 3 4 5 6 7 8 … 12
    if (current <= 6) return [...range(1, 8), "…", pages];
    // Near the end: 1 … 5 6 7 8 9 10 11 12
    if (current > pages - 6) return [1, "…", ...range(pages - 7, pages)];
    // Middle: 1 … 7 8 9 10 11 … 20
    return [1, "…", ...range(current - 2, current + 2), "…", pages];
}

/** Page buttons, hidden when everything fits on one page; `total` counts activities. */
function Pager({ page, total, onPage }) {
    const pages = Math.ceil(total / PAGE_SIZE);
    const step = (label, target, icon) =>
        html` <button
            class="pager__btn pager__step"
            type="button"
            aria-label=${label}
            disabled=${target < 1 || target > pages}
            onClick=${() => onPage(target)}
        >
            <${Icon} className="pager__icon" name=${icon} />
        </button>`;
    return html` <nav
        class="pager"
        aria-label="Paginering"
        hidden=${pages <= 1}
    >
        ${step("Vorige pagina", page - 1, "back")}
        ${pageSlots(page, pages).map((slot) =>
            slot === "…"
                ? html`<span class="pager__gap" aria-hidden="true">…</span>`
                : html`<button
                      class="pager__btn"
                      type="button"
                      aria-label=${`Pagina ${slot}`}
                      aria-current=${slot === page ? "page" : null}
                      onClick=${() => onPage(slot)}
                  >
                      ${slot}
                  </button>`,
        )}
        ${step("Volgende pagina", page + 1, "next")}
    </nav>`;
}

/** A group of toggle chips per filter category, each with its match count. */
function FilterGroups({ filters, picked, onToggle }) {
    return FILTERS.map(
        ({ key, filter, label }) =>
            html` <fieldset class="filter-group">
                <legend>${label}</legend>
                <div class="chips">
                    ${filters[filter].map(
                        (option) =>
                            html` <button
                                key=${option.id}
                                class="chip"
                                type="button"
                                aria-pressed=${String(picked.some(([pickedKey, id]) => pickedKey === key && id === option.id))}
                                onClick=${() => onToggle(key, option.id)}
                            >
                                ${option.name}<small>${option.count}</small>
                            </button>`,
                    )}
                </div>
            </fieldset>`,
    );
}

/** Overview with search and filters. Stays mounted while hidden so they survive navigation; a new `listVisit` reloads. */
export function List({ hidden, listVisit }) {
    const [text, setText] = useState("");
    const [query, setQuery] = useState(EMPTY);
    const [data, setData] = useState(null);
    const [error, setError] = useState(null);
    const resultsRef = useRef();
    const shouldScroll = useRef(false);

    useEffect(() => {
        const search = text.trim();

        if (search === query.search) return;
        const timer = setTimeout(
            () => setQuery((current) => ({ ...current, search, page: 1 })),
            250,
        );

        return () => clearTimeout(timer);
    }, [text, query.search]);

    useEffect(() => {
        const controller = new AbortController();
        const params = toParams(query);
        const pageParams = new URLSearchParams(params);
        pageParams.set("limit", PAGE_SIZE);
        pageParams.set("offset", (query.page - 1) * PAGE_SIZE);
        Promise.all([
            fetchJson(`activities?${pageParams}`, controller.signal),
            fetchJson(`activities/filters?${params}`, controller.signal),
        ])
            .then(([list, filters]) => {
                cacheActivities(list.items);
                setError(null);
                setData((previous) => {
                    const previousIds = new Set(
                        previous?.items.map((activity) => activity.id),
                    );
                    const newIds = list.items
                        .filter((activity) => !previousIds.has(activity.id))
                        .map((activity) => activity.id);

                    return { ...list, page: query.page, filters, newIds };
                });
            })
            .catch(
                (error) =>
                    error.name !== "AbortError" && setError(error.message),
            );
        return () => controller.abort();
    }, [query, listVisit]);

    useEffect(() => {
        if (!shouldScroll.current) return;
        shouldScroll.current = false;
        resultsRef.current.scrollIntoView({
            behavior: prefersReducedMotion() ? "auto" : "smooth",
            block: "start",
        });
    }, [data]);

    const toggle = (key, id) =>
        setQuery((current) => {
            const others = current.picked.filter(
                ([pickedKey, pickedId]) => pickedKey !== key || pickedId !== id,
            );

            return {
                ...current,
                page: 1,
                picked:
                    others.length < current.picked.length
                        ? others
                        : [...current.picked, [key, id]],
            };
        });

    const goTo = (page) => {
        shouldScroll.current = page !== data.page;
        setQuery((current) => ({ ...current, page }));
    };

    const reset = () => {
        setText("");
        setQuery({ ...EMPTY });
    };

    let count = "";

    if (data) {
        const firstShown = data.total ? (data.page - 1) * PAGE_SIZE + 1 : 0;
        count = `${firstShown}–${data.total ? firstShown + data.items.length - 1 : 0} van ${data.total} activiteiten`;
    }

    let cards = null;
    if (error)
        cards = html`<div class="empty" role="alert">
            Kon activiteiten niet laden (${error}).
        </div>`;
    else if (data && !data.items.length)
        cards = html`<div class="empty">
            Geen activiteiten gevonden. Probeer minder filters.
        </div>`;
    else if (data)
        cards = data.items.map(
            (activity) =>
                html`<${Card}
                    key=${activity.id}
                    activity=${activity}
                    picked=${query.picked}
                    enterIndex=${data.newIds.includes(activity.id) ? data.newIds.indexOf(activity.id) : null}
                />`,
        );

    return html` <div id="list-view" hidden=${hidden}>
        <header class="browser__intro header__caption">
            <div>
                <h1>Ontdek <span>activiteiten</span></h1>
                <p>
                    Filter op doelgroep, thema en toepassing en open een activiteit
                    voor de volledige beschrijving en contactpersoon.
                </p>
            </div>
            <div class="browser__propose">
                <span>Mist je activiteit?</span>
                <a class="button is-style-ghost" href="#/activiteit-voorstellen">Activiteit voorstellen</a>
            </div>
        </header>
        <div class="browser__layout">
            <aside class="filters" aria-label="Filters">
                <div class="filters__head">
                    <h2>Filters</h2>
                    <button
                        class="filters__reset"
                        type="button"
                        onClick=${reset}
                    >
                        Wis alles
                    </button>
                </div>
                <input
                    class="search"
                    type="search"
                    placeholder="Zoeken…"
                    aria-label="Zoeken"
                    value=${text}
                    onInput=${(event) => setText(event.target.value)}
                />
                <div id="filter-groups">
                    ${data && html`<${FilterGroups} filters=${data.filters} picked=${query.picked} onToggle=${toggle} />`}
                </div>
            </aside>
            <section class="results" ref=${resultsRef}>
                <div class="results__bar">
                    <strong>Resultaten</strong><span id="count" role="status">${count}</span>
                </div>
                <div class="grid">${cards}</div>
                ${data && html`<${Pager} page=${data.page} total=${data.total} onPage=${goTo} />`}
            </section>
        </div>
    </div>`;
}
