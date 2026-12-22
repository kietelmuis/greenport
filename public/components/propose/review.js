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
    const [isRejected, setIsRejected] = useState(false);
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

    if (isRejected)
        return html`
			<div class="edit propose">
				<${Panel} icon="check" title="Het voorstel is afgewezen">
					De gegevens zijn verwijderd. De indiener krijgt hier geen bericht van.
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

    const act = async (action, done) => {
        setIsBusy(true);
        setError("");

        try {
            done(await sendJson("POST", `proposals/${action}`, { token }));
        } catch (error) {
            setError(error.message);
            setIsBusy(false);
        }
    };

    const confirm = () => act("confirm", ({ id }) => setActivityId(id));

    const reject = () => {
        if (window.confirm("Voorstel afwijzen en verwijderen? Dit kan niet ongedaan worden gemaakt."))
            act("reject", () => setIsRejected(true));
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
				<button class="button is-style-ghost" type="button" onClick=${reject} disabled=${isBusy}>Afwijzen</button>
				<button class="button edit__submit" type="button" onClick=${confirm} disabled=${isBusy} aria-busy=${isBusy ? "true" : null}>Toevoegen aan catalogus</button>
			</div>
		</div>`;
}
