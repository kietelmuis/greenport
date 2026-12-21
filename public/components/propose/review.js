import { html, useEffect, useState } from "../preact.js";
import { sendJson } from "../shared/data.js";
import { Panel } from "./propose.js";

const LABELS = {
    title: "Titel",
    organization: "Organisatie",
    website: "Website organisatie",
    target_group: "Doelgroep",
    sub_target_group: "Sub-doelgroep",
    theme: "Thema",
    format: "Toepassing",
    duration: "Duur",
    description: "Beschrijving",
    requirements: "Benodigdheden",
    prerequisites: "Voorkennis",
    contact_person: "Contactpersoon",
    contact_email: "Contact e-mail",
    url: "Link naar de activiteit",
};

/** Opened from the proposal mail; adding it to the catalogue takes a click here. */
export function Review({ token }) {
    const [answers, setAnswers] = useState(null);
    const [activityId, setActivityId] = useState(null);
    const [error, setError] = useState("");
    const [isBusy, setIsBusy] = useState(false);

    useEffect(() => {
        sendJson("POST", "proposals/review", { token })
            .then(setAnswers)
            .catch((error) => setError(error.message));
    }, []);

    if (activityId)
        return html`
			<div class="edit propose">
				<${Panel} icon="check" title="De activiteit staat in de catalogus" href=${`#/activiteit/${activityId}`} action="Activiteit bekijken">
					Je kunt hem na inloggen nog aanpassen.
				<//>
			</div>`;

    if (!answers)
        return html`
			<div class="edit propose">
				${
                    error
                        ? html`<${Panel} title="Voorstel niet gevonden">${error}<//>`
                        : html`<p class="empty" role="status">Voorstel laden…</p>`
                }
			</div>`;

    const confirm = async () => {
        setIsBusy(true);
        setError("");

        try {
            const { id } = await sendJson("POST", "proposals/confirm", { token });
            setActivityId(id);
        } catch (error) {
            setError(error.message);
            setIsBusy(false);
        }
    };

    return html`
		<div class="edit propose">
			<header class="detail__hero">
				<h1>Nieuw voorstel</h1>
				<p class="detail__org">Na bevestigen is deze activiteit voor iedereen zichtbaar, met de contactgegevens.</p>
			</header>
			<dl class="propose__review">
				${Object.entries(LABELS).map(
                    ([key, label]) =>
                        answers[key] &&
                        html`<div><dt>${label}</dt><dd>${answers[key]}</dd></div>`,
                )}
			</dl>
			<div class="propose__actions">
				<p class="edit__error" role="alert">${error}</p>
				<button class="button edit__submit" type="button" onClick=${confirm} disabled=${isBusy} aria-busy=${isBusy ? "true" : null}>Toevoegen aan catalogus</button>
			</div>
		</div>`;
}
