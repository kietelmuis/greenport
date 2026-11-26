export const PAGE = 5;

// login token, kept per tab (or longer with "onthoud mij"); its presence shows the edit button
export const TOKEN_KEY = "greenport-token";

export const getToken = () => sessionStorage.getItem(TOKEN_KEY) ?? localStorage.getItem(TOKEN_KEY);

export function saveToken(token, remember) {
	sessionStorage.setItem(TOKEN_KEY, token);
	if (remember) localStorage.setItem(TOKEN_KEY, token);
	else localStorage.removeItem(TOKEN_KEY);
}

// key is the API query param and the key in state, facet is the matching list in /api/activities/facets
export const FILTERS = [
	{ key: "target_group_id", facet: "target_groups", label: "Doelgroep" },
	{ key: "theme_id", facet: "themes", label: "Thema" },
	{ key: "format_type_id", facet: "format_types", label: "Toepassing" },
	{ key: "duration_bucket_id", facet: "duration_buckets", label: "Duur" },
	{ key: "organizer_id", facet: "organizers", label: "Organisator" },
];

// what the user picked: a Set of ids per filter (any of them matches)
export const state = { search: "", ...Object.fromEntries(FILTERS.map((f) => [f.key, new Set()])) };

// what the server returned for it
export const results = { items: [], total: 0, page: 1 };

export function resetState() {
	state.search = "";
	for (const f of FILTERS) state[f.key].clear();
}

export function params(offset) {
	const p = new URLSearchParams();
	for (const f of FILTERS) for (const id of state[f.key]) p.append(f.key, id);
	if (state.search) p.set("search", state.search);
	if (offset != null) p.set("limit", PAGE), p.set("offset", offset);
	return p;
}

export async function api(path, p, signal) {
	const r = await fetch(`/api/${path}?${p}`, { signal });
	if (!r.ok) throw new Error(r.statusText);
	return r.json();
}

const byId = new Map();

export function remember(list) {
	for (const a of list) byId.set(a.id, a);
}

export async function getActivity(id) {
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

// activities sharing the most tags with this one
export async function getRelated(id) {
	try {
		const r = await fetch(`/api/activities/${id}/related`);
		if (!r.ok) return [];
		const list = await r.json();
		remember(list);
		return list;
	} catch {
		return [];
	}
}
