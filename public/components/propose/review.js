import { html, useEffect, useState } from "../preact.js";
import { sendJson } from "../shared/data.js";
import { BackLink } from "../shared/ui.js";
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

/** A waiting proposal, opened from the mail (`token`) or from the list (`id`). */
export function Review({ token, id }) {
    const call = (action) =>
        token
            ? sendJson("POST", `proposals/${action}`, { token })
            : sendJson(action === "review" ? "GET" : "POST", `proposals/pending/${id}${action === "review" ? "" : `/${action}`}`);
    const back = token ? {} : { href: "#/voorstellen", action: "Terug naar voorstellen" };

    const [answers, setAnswers] = useState(null);
    const [activityId, setActivityId] = useState(null);
    const [isRejected, setIsRejected] = useState(false);
    const [error, setError] = useState("");
    const [isBusy, setIsBusy] = useState(false);

    useEffect(() => {
        call("review")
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
				<${Panel} icon="check" title="Het voorstel is afgewezen" ...${back}>
					De gegevens zijn verwijderd. De indiener krijgt hier geen bericht van.
				<//>
			</div>`;

    if (!answers)
        return html`
			<div class="edit propose">
				${
                    error
                        ? html`<${Panel} title="Voorstel niet gevonden" ...${back}>${error}<//>`
                        : html`<p class="empty" role="status">Voorstel laden…</p>`
                }
			</div>`;

    const act = async (action, done) => {
        setIsBusy(true);
        setError("");

        try {
            done(await call(action));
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
				${id && html`<${BackLink} href="#/voorstellen">Alle voorstellen<//>`}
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
