export const PAGE_SIZE = 5;

const TOKEN_KEY = "greenport-token";

/** The login token of this tab, or the remembered one. */
export const getToken = () =>
    sessionStorage.getItem(TOKEN_KEY) ?? localStorage.getItem(TOKEN_KEY);

/** Keeps the token for this tab; `remember` also keeps it across browser restarts. */
export function saveToken(token, remember) {
    sessionStorage.setItem(TOKEN_KEY, token);

    if (remember) localStorage.setItem(TOKEN_KEY, token);
    else localStorage.removeItem(TOKEN_KEY);
}

export function removeToken() {
    sessionStorage.removeItem(TOKEN_KEY);
    localStorage.removeItem(TOKEN_KEY);
}

/** GETs an API path as JSON; throws on a non-2xx response. */
export async function fetchJson(path, signal) {
    const response = await fetch(`/api/${path}`, { signal });

    if (!response.ok) throw new Error(response.statusText);

    return response.json();
}

/** Sends JSON with the login token; `errors` maps a status code to the message to throw. */
export async function sendJson(method, path, body, errors = {}) {
    const token = getToken();
    const response = await fetch(`/api/${path}`, {
        method,
        headers: {
            "Content-Type": "application/json",
            ...(token && { Authorization: `Bearer ${token}` }),
        },
        body: JSON.stringify(body),
    });

    if (response.status === 401 && token) {
        removeToken();
        location.hash = "#/inloggen";
    }

    if (errors[response.status]) throw new Error(errors[response.status]);
    const data = await response.json().catch(() => ({}));
    if (!response.ok) throw new Error(data.error || response.statusText);

    return data;
}

const activitiesById = new Map();

/** Remembers activities so opening one needs no extra request. */
export function cacheActivities(activities) {
    for (const activity of activities)
        activitiesById.set(activity.id, activity);
}

/** Cached; null when the activity cannot be loaded. */
export async function getActivity(id) {
    if (!activitiesById.has(id)) {
        const activity = await fetchJson(`activities/${id}`).catch(() => null);

        if (activity) activitiesById.set(id, activity);
    }

    return activitiesById.get(id) ?? null;
}

/** Similar activities; empty when they cannot be loaded. */
export async function getRelated(id) {
    const activities = await fetchJson(`activities/${id}/related`).catch(
        () => [],
    );
    cacheActivities(activities);

    return activities;
}
