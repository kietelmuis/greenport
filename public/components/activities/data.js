export const PAGE = 5;

const TOKEN_KEY = "greenport-token";

export const getToken = () => sessionStorage.getItem(TOKEN_KEY) ?? localStorage.getItem(TOKEN_KEY);

export function saveToken(token, remember) {
	sessionStorage.setItem(TOKEN_KEY, token);

	if (remember) localStorage.setItem(TOKEN_KEY, token);
	else localStorage.removeItem(TOKEN_KEY);
}

export async function api(path, { params = "", signal } = {}) {
	const r = await fetch(`/api/${path}?${params}`, { signal });

	if (!r.ok) throw new Error(r.statusText);

	return r.json();
}

export async function send(method, path, body, errors = {}) {
	const token = getToken();
	const r = await fetch(`/api/${path}`, {
		method,
		headers: { "Content-Type": "application/json", ...(token && { Authorization: `Bearer ${token}` }) },
		body: JSON.stringify(body),
	});

	if (errors[r.status]) throw new Error(errors[r.status]);
	const data = await r.json().catch(() => ({}));
	if (!r.ok) throw new Error(data.error || r.statusText);

	return data;
}

const byId = new Map();

export function remember(list) {
	for (const a of list) byId.set(a.id, a);
}

export async function getActivity(id) {
	if (!byId.has(id)) {
		const a = await api(`activities/${id}`).catch(() => null);

		if (a) byId.set(id, a);
	}

	return byId.get(id) ?? null;
}

export async function getRelated(id) {
	const list = await api(`activities/${id}/related`).catch(() => []);
	remember(list);

	return list;
}
