export const PAGE_SIZE = 5;

const TOKEN_KEY = "greenport-token";

export const getToken = () => sessionStorage.getItem(TOKEN_KEY) ?? localStorage.getItem(TOKEN_KEY);

export function saveToken(token, remember) {
	sessionStorage.setItem(TOKEN_KEY, token);

	if (remember) localStorage.setItem(TOKEN_KEY, token);
	else localStorage.removeItem(TOKEN_KEY);
}

export async function fetchJson(path, { params = "", signal } = {}) {
	const response = await fetch(`/api/${path}?${params}`, { signal });

	if (!response.ok) throw new Error(response.statusText);

	return response.json();
}

export async function sendJson(method, path, body, errors = {}) {
	const token = getToken();
	const response = await fetch(`/api/${path}`, {
		method,
		headers: { "Content-Type": "application/json", ...(token && { Authorization: `Bearer ${token}` }) },
		body: JSON.stringify(body),
	});

	if (errors[response.status]) throw new Error(errors[response.status]);
	const data = await response.json().catch(() => ({}));
	if (!response.ok) throw new Error(data.error || response.statusText);

	return data;
}

const activitiesById = new Map();

export function cacheActivities(activities) {
	for (const activity of activities) activitiesById.set(activity.id, activity);
}

export async function getActivity(id) {
	if (!activitiesById.has(id)) {
		const activity = await fetchJson(`activities/${id}`).catch(() => null);

		if (activity) activitiesById.set(id, activity);
	}

	return activitiesById.get(id) ?? null;
}

export async function getRelated(id) {
	const activities = await fetchJson(`activities/${id}/related`).catch(() => []);
	cacheActivities(activities);

	return activities;
}
