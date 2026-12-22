import { html, useEffect, useState } from "../preact.js";
import { sendJson } from "../shared/data.js";

const date = new Intl.DateTimeFormat("nl-NL", { dateStyle: "long" });

/** Proposals waiting for a decision; only for the logged in account. */
export function Pending() {
    const [proposals, setProposals] = useState(null);
    const [error, setError] = useState("");

    useEffect(() => {
        sendJson("GET", "proposals/pending", undefined, {
            401: "Je sessie is verlopen. Log opnieuw in.",
        })
            .then(setProposals)
            .catch((error) => setError(error.message));
    }, []);

    let content = html`<p class="empty" role="status">Voorstellen laden…</p>`;

    if (error)
        content = html`<p class="empty" role="alert">${error} <a href="#/inloggen">Inloggen</a></p>`;
    else if (proposals?.length === 0)
        content = html`<p class="empty">Er staan geen voorstellen open.</p>`;
    else if (proposals)
        content = html`
			<ul class="propose__list">
				${proposals.map(
                    (item) => html`
					<li key=${item.id}>
						<a href=${`#/voorstellen/${item.id}`}>
							<strong>${item.title}</strong>
							<span>${item.organization} · ${date.format(new Date(item.submitted))}</span>
						</a>
					</li>`,
                )}
			</ul>`;

    return html`
		<div class="edit propose">
			<header class="detail__hero">
				<h1>Voorstellen</h1>
				<p class="detail__org">Ingestuurde activiteiten die nog niet zijn geplaatst of afgewezen.</p>
			</header>
			${content}
		</div>`;
}
