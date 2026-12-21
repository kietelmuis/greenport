import { html, useEffect, useRef, useState } from "../preact.js";
import { sendJson } from "../shared/data.js";
import { Select } from "../edit/edit.js";
import { BackLink, Icon } from "../shared/ui.js";
import { loadRecaptcha, robotProof } from "./challenge.js";

const FAILED = "Versturen is mislukt. Je antwoorden staan er nog, probeer het zo opnieuw.";

const ERRORS = {
    429: "Je hebt te veel voorstellen verstuurd. Probeer het over een uur opnieuw.",
    502: FAILED,
    503: "Het formulier is op dit moment niet beschikbaar.",
};

const MARK = html` <small class="form__required" aria-hidden="true">verplicht</small>`;

function TextField({ name, label, hint, rows, required, ...input }) {
    const id = `propose-${name}`;
    const props = {
        id,
        name,
        required,
        maxlength: rows ? 4000 : 200,
        "aria-describedby": hint ? `${id}-hint` : null,
        ...input,
    };

    return html`
		<div class="form__field">
			<label for=${id}>${label}${required && MARK}</label>
			${rows ? html`<textarea rows=${rows} ...${props}></textarea>` : html`<input ...${props} />`}
			${hint && html`<small class="form__hint" id=${`${id}-hint`}>${hint}</small>`}
		</div>`;
}

/** End state of the page: a message with a way back to the catalogue. */
export function Panel({ icon, title, href = "#/", action = "Naar alle activiteiten", children }) {
    const heading = useRef();

    useEffect(() => {
        window.scrollTo(0, 0);
        heading.current.focus({ preventScroll: true });
    }, []);

    return html`
		<div class="propose__panel">
			${icon && html`<${Icon} className="propose__icon" name=${icon} />`}
			<h2 ref=${heading} tabindex="-1">${title}</h2>
			<p>${children}</p>
			<a class="button" href=${href}>${action}</a>
		</div>`;
}

/** Public form to propose an activity; it is mailed to the project owner. */
export function Propose({ enabled, recaptcha, filterOptions }) {
    const [error, setError] = useState("");
    const [missing, setMissing] = useState([]);
    const [isSending, setIsSending] = useState(false);
    const [sent, setSent] = useState(false);

    // Loaded early, as Google scores what happens on the page. Errors show on sending.
    useEffect(() => {
        if (enabled && recaptcha) loadRecaptcha(recaptcha).catch(() => {});
    }, []);

    const page = (content) => html`
		<div class="edit propose">
			<header class="detail__hero">
				<${BackLink} href="#/">Terug naar alle activiteiten<//>
				<h1>Activiteit voorstellen</h1>
				<p class="detail__org">Mist je activiteit in de catalogus? Stel hem hier voor, een account is niet nodig.</p>
			</header>
			${content}
		</div>`;

    if (enabled === false)
        return page(html`
			<${Panel} title="Voorstellen kan nu even niet">
				Het formulier is op dit moment niet beschikbaar. Probeer het later opnieuw.
			<//>`);

    if (!enabled || !filterOptions)
        return page(html`
			<${Panel} title="Het formulier kon niet laden">
				Controleer je verbinding en laad de pagina opnieuw.
			<//>`);

    if (sent)
        return page(html`
			<${Panel} icon="check" title="Bedankt, je voorstel is verstuurd">
				De projecteigenaar beoordeelt het. Je activiteit verschijnt daarom niet meteen in de catalogus.
			<//>`);

    const select = (name, label, items, required) => {
        const byName = items.map((item) => ({ id: item.name, name: item.name }));

        return html`<${Select} name=${name} label=${label} items=${byName} required=${required} mark=${required && MARK} invalid=${missing.includes(name)} />`;
    };

    const submit = async (event) => {
        event.preventDefault();
        const form = event.currentTarget;
        const body = Object.fromEntries(new FormData(form));
        const empty = ["target_group", "theme", "format"].filter((name) => !body[name]);
        setMissing(empty);

        if (empty.length) {
            setError("Kies een doelgroep, thema en toepassing.");
            const button = form.elements[empty[0]].parentElement.querySelector("button");
            button.focus({ preventScroll: true });
            // Centred, so the fixed navbar does not cover it.
            button.scrollIntoView({ block: "center" });

            return;
        }

        setError("");
        setIsSending(true);

        try {
            await sendJson("POST", "proposals", { ...body, ...(await robotProof(recaptcha)) }, ERRORS);
            setSent(true);
        } catch (error) {
            // fetch throws a TypeError when the server cannot be reached.
            setError(error instanceof TypeError ? FAILED : error.message);
            setIsSending(false);
        }
    };

    return page(html`
		<form class="propose__form" onSubmit=${submit}>
			<section class="edit__main">
				<h2>Activiteit</h2>
				<${TextField} name="title" label="Titel" required />
				<${TextField} name="description" label="Beschrijving" rows="6" required hint="Wat gaan deelnemers doen en leren? Maximaal 4000 tekens." />
				<${TextField} name="url" label="Link naar de activiteit" type="url" placeholder="https://" />
			</section>
			<section class="edit__main">
				<h2>Organisatie</h2>
				<div class="edit__row">
					<${TextField} name="organization" label="Naam organisatie" required autocomplete="organization" />
					<${TextField} name="website" label="Website organisatie" type="url" placeholder="https://" />
				</div>
			</section>
			<section class="edit__main">
				<h2>Indeling</h2>
				<div class="edit__row">
					${select("target_group", "Doelgroep", filterOptions.target_groups, true)}
					${select("sub_target_group", "Sub-doelgroep", filterOptions.sub_target_groups)}
					${select("theme", "Thema", filterOptions.themes, true)}
					${select("format", "Toepassing", filterOptions.format_types, true)}
					${select("duration", "Duur", filterOptions.duration_buckets)}
				</div>
			</section>
			<section class="edit__main">
				<h2>Wat is er nodig</h2>
				<div class="edit__row">
					<${TextField} name="requirements" label="Benodigdheden" rows="4" hint="Materiaal, ruimte of begeleiding." />
					<${TextField} name="prerequisites" label="Voorkennis" rows="4" hint="Wat deelnemers al moeten weten." />
				</div>
			</section>
			<section class="edit__main">
				<h2>Contact</h2>
				<div class="edit__row">
					<${TextField} name="contact_person" label="Contactpersoon" required autocomplete="name" />
					<${TextField} name="contact_email" label="Contact e-mail" type="email" required autocomplete="email" hint="Hierop kunnen we je bereiken over je voorstel." />
				</div>
			</section>
			<div class="propose__trap" aria-hidden="true">
				<label>Niet invullen<input name="leave_empty" tabindex="-1" autocomplete="off" /></label>
			</div>
			<div class="propose__footer">
				<p class="propose__note">
					Na goedkeuring komt de activiteit op de website, inclusief contactpersoon en e-mailadres.
					${recaptcha && html`<br />Beschermd door reCAPTCHA; Googles <a href="https://policies.google.com/privacy">privacybeleid</a> en <a href="https://policies.google.com/terms">voorwaarden</a> gelden.`}
				</p>
				<button class="button edit__submit" type="submit" disabled=${isSending} aria-busy=${isSending ? "true" : null}>
					<${Icon} className="edit__submit-icon" name="check" />
					<span>${isSending ? "Versturen…" : "Voorstel versturen"}</span>
				</button>
				<p class="edit__error" role="alert">${error}</p>
			</div>
		</form>`);
}
