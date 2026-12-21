import { html, useState } from "../preact.js";
import { sendJson } from "../shared/data.js";
import { Field, Select } from "../edit/edit.js";
import { BackLink, Icon } from "../shared/ui.js";

const ERRORS = {
    429: "Je hebt te veel voorstellen verstuurd. Probeer het later opnieuw.",
    502: "Versturen is mislukt. Je antwoorden zijn bewaard, probeer het zo opnieuw.",
    503: "Het formulier is op dit moment niet beschikbaar.",
};

/** Public form to propose an activity; it is mailed to the project owner. */
export function Propose({ enabled, filterOptions }) {
    const [error, setError] = useState("");
    const [isSending, setIsSending] = useState(false);
    const [sent, setSent] = useState(false);

    const header = html`
		<header class="detail__hero">
			<${BackLink} href="#/">Terug naar alle activiteiten<//>
			<h1>Activiteit voorstellen</h1>
			<p class="detail__org">Mist je activiteit in de catalogus? Vul dit formulier in, dan beoordeelt de projecteigenaar je voorstel.</p>
		</header>`;

    if (!enabled || !filterOptions)
        return html`
			<div class="edit">
				${header}
				<p class="empty" role="status">${enabled ? "Kon de keuzelijsten niet laden." : "Het formulier voor het voorstellen van activiteiten is op dit moment niet beschikbaar."}</p>
			</div>`;

    if (sent)
        return html`
			<div class="edit">
				${header}
				<p class="empty" role="status">Bedankt! Je voorstel is verstuurd. We nemen contact met je op via het opgegeven e-mailadres.</p>
			</div>`;

    const submit = async (event) => {
        event.preventDefault();
        setError("");
        setIsSending(true);
        const body = Object.fromEntries(new FormData(event.currentTarget));

        try {
            await sendJson("POST", "proposals", body, ERRORS);
            setSent(true);
        } catch (error) {
            setError(error.message);
            setIsSending(false);
        }
    };

    const select = (name, label, items, required) => {
        const byName = items.map((item) => ({ id: item.name, name: item.name }));

        return html`<${Select} name=${name} label=${label} items=${byName} required=${required} />`;
    };

    return html`
		<form class="edit" onSubmit=${submit}>
			${header}
			<div class="edit__main">
				<section class="edit__section">
					<h3>Activiteit</h3>
					<${Field} label="Titel"><input name="title" required maxlength="200" /><//>
					<${Field} label="Beschrijving"><textarea name="description" required rows="6" maxlength="4000"></textarea><//>
					<${Field} label="Link naar de activiteit"><input name="url" type="url" maxlength="200" /><//>
				</section>
				<section class="edit__section">
					<h3>Organisatie</h3>
					<div class="edit__row">
						<${Field} label="Naam organisatie"><input name="organization" required maxlength="200" /><//>
						<${Field} label="Website organisatie"><input name="website" type="url" maxlength="200" /><//>
					</div>
				</section>
				<section class="edit__section">
					<h3>Indeling</h3>
					${select("target_group", "Doelgroep", filterOptions.target_groups, true)}
					${select("sub_target_group", "Sub-doelgroep", filterOptions.sub_target_groups)}
					${select("theme", "Thema", filterOptions.themes, true)}
					${select("format", "Toepassing", filterOptions.format_types, true)}
					${select("duration", "Duur", filterOptions.duration_buckets)}
				</section>
				<section class="edit__section">
					<h3>Vereisten</h3>
					<div class="edit__row">
						<${Field} label="Benodigdheden"><textarea name="requirements" maxlength="4000"></textarea><//>
						<${Field} label="Voorkennis"><textarea name="prerequisites" maxlength="4000"></textarea><//>
					</div>
				</section>
				<section class="edit__section">
					<h3>Contact</h3>
					<div class="edit__row">
						<${Field} label="Contactpersoon"><input name="contact_person" required maxlength="200" autocomplete="name" /><//>
						<${Field} label="Contact e-mail"><input name="contact_email" type="email" required maxlength="200" autocomplete="email" /><//>
					</div>
				</section>
				<div class="propose__trap" aria-hidden="true">
					<label>Niet invullen<input name="nickname" tabindex="-1" autocomplete="off" /></label>
				</div>
			</div>
			<div class="edit__footer">
				<p class="edit__error" role="alert">${error}</p>
				<button class="button edit__submit" type="submit" disabled=${isSending} aria-busy=${isSending ? "true" : null}>
					<${Icon} className="edit__submit-icon" name="check" />
					<span>${isSending ? "Versturen…" : "Versturen"}</span>
				</button>
			</div>
		</form>`;
}
