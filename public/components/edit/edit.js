import { html, useEffect, useRef, useState } from "../preact.js";
import { cacheActivities, sendJson } from "../shared/data.js";
import { BackLink, Icon, Switch } from "../shared/ui.js";

/** Custom dropdown with keyboard support; the value is submitted through a hidden input. */
export function Select({ name, label, items, current, required, mark, invalid }) {
    const options = [
        { id: "", name: required ? "— kies —" : "— geen —" },
        ...items,
    ].map((item) => ({ value: String(item.id), name: item.name }));
    const [value, setValue] = useState(String(current ?? ""));
    const [open, setOpen] = useState(false);
    const button = useRef();
    const list = useRef();
    const selected = options.find((option) => option.value === value)?.name;
    const showInvalid = invalid && !value;

    useEffect(() => {
        if (open)
            (
                list.current.querySelector('[aria-selected="true"]') ??
                list.current.firstElementChild
            ).focus();
    }, [open]);

    const close = () => {
        setOpen(false);
        button.current.focus();
    };

    const pick = (newValue) => {
        setValue(newValue);
        close();
    };

    const onButtonKey = (event) => {
        if (event.key === "ArrowDown" || event.key === "ArrowUp") {
            event.preventDefault();
            setOpen(true);
        }
    };

    const onOptionKey = (event, optionValue) => {
        if (event.key === "ArrowDown" || event.key === "ArrowUp") {
            event.preventDefault();
            event.target[
                event.key === "ArrowDown"
                    ? "nextElementSibling"
                    : "previousElementSibling"
            ]?.focus();
        } else if (event.key === "Enter" || event.key === " ") {
            event.preventDefault();
            pick(optionValue);
        } else if (event.key === "Escape") close();
        else if (event.key === "Tab") setOpen(false);
    };

    return html`
		<div class="form__field">
			<span>${label}${mark}</span>
			<div class=${showInvalid ? "dd dd--invalid" : "dd"} onfocusout=${(event) => !event.currentTarget.contains(event.relatedTarget) && setOpen(false)}>
				<input type="hidden" name=${name} value=${value} />
				<button ref=${button} type="button" class="dd__button" aria-haspopup="listbox" aria-expanded=${String(open)} aria-label=${`${label}${mark ? " (verplicht)" : ""}: ${selected}`} aria-describedby=${showInvalid ? `${name}-error` : null} onClick=${() => setOpen(!open)} onKeyDown=${onButtonKey}>
					<span class="dd__value">${selected}</span>
					<${Icon} className="dd__chevron" name="down" />
				</button>
				<ul ref=${list} class="dd__list" role="listbox" hidden=${!open}>
					${options.map(
                        (option) => html`
							<li class="dd__option" role="option" tabindex="-1" aria-selected=${String(option.value === value)} onClick=${() => pick(option.value)} onKeyDown=${(event) => onOptionKey(event, option.value)}>${option.name}</li>`,
                    )}
				</ul>
			</div>
			${showInvalid && html`<small class="edit__error" id=${`${name}-error`}>Maak een keuze.</small>`}
		</div>`;
}

export const Field = ({ label, children }) =>
    html`<label class="form__field">${label}${children}</label>`;

/** Saves the form. Throws right away, before any request, when a required choice is missing. */
function save(form, id) {
    const formData = new FormData(form);
    const text = (field) => (formData.get(field) ?? "").trim();
    const optionalText = (field) => text(field) || null;
    const optionalNumber = (field) =>
        text(field) ? Number(text(field)) : null;

    if (
        !text("target_group_id") ||
        !text("theme_id") ||
        !text("format_type_id")
    ) {
        throw new Error("Kies een doelgroep, thema en toepassing.");
    }

    const body = {
        title: text("title"),
        description: text("description"),
        requirements: optionalText("requirements"),
        prerequisites: optionalText("prerequisites"),
        language_code: text("language_code") || "nl",
        url: optionalText("url"),
        contact_person: optionalText("contact_person"),
        contact_email: optionalText("contact_email"),
        organizer_id: optionalNumber("organizer_id"),
        target_group_id: Number(text("target_group_id")),
        sub_target_group_id: optionalNumber("sub_target_group_id"),
        theme_id: Number(text("theme_id")),
        format_type_id: Number(text("format_type_id")),
        duration_bucket_id: optionalNumber("duration_bucket_id"),
    };

    return sendJson("PUT", `activities/${id}`, body, {
        401: "Je sessie is verlopen. Log opnieuw in om op te slaan.",
        404: "Je kunt alleen activiteiten van je eigen organisatie bewerken.",
    });
}

/** Edit form for an activity; `filterOptions` is null when the choices failed to load. */
export function Edit({ activity, filterOptions }) {
    const [error, setError] = useState("");
    const [isSaving, setIsSaving] = useState(false);
    const [showContact, setShowContact] = useState(
        activity.contact_person != null || activity.contact_email != null,
    );
    const activityLink = `#/activiteit/${activity.id}`;

    if (!filterOptions)
        return html`<p class="empty">Kon de keuzelijsten niet laden. <a href=${activityLink}>Terug</a></p>`;

    const submit = async (event) => {
        event.preventDefault();
        setError("");
        const form = event.currentTarget;

        try {
            const request = save(form, activity.id);
            setIsSaving(true);
            cacheActivities([await request]);
            location.hash = activityLink;
        } catch (error) {
            setError(error.message);
            setIsSaving(false);
        }
    };

    const select = (name, label, items, required) =>
        html`<${Select} name=${name} label=${label} items=${items} current=${activity[name]} required=${required} />`;

    return html`
		<form class="edit" onSubmit=${submit}>
			<header class="detail__hero">
				<${BackLink} href=${activityLink}>Terug naar activiteit<//>
				<h1>Activiteit bewerken</h1>
				<p class="detail__org">${activity.title}</p>
			</header>
			<div class="edit__main">
				<section class="edit__section">
					<h2>Inhoud</h2>
					<${Field} label="Titel"><input name="title" required defaultValue=${activity.title} /><//>
					<${Field} label="Beschrijving"><textarea name="description" required rows="6" defaultValue=${activity.description}></textarea><//>
				</section>
				<section class="edit__section">
					<h2>Vereisten</h2>
					<div class="edit__row">
						<${Field} label="Benodigdheden"><textarea name="requirements" defaultValue=${activity.requirements ?? ""}></textarea><//>
						<${Field} label="Voorkennis"><textarea name="prerequisites" defaultValue=${activity.prerequisites ?? ""}></textarea><//>
					</div>
				</section>
				<div class="edit__pair">
					<div class="edit__section">
						<section class="edit__section">
							<h2>Indeling</h2>
							${select("organizer_id", "Organisator", filterOptions.organizers)}
							${select("target_group_id", "Doelgroep", filterOptions.target_groups, true)}
							${select("sub_target_group_id", "Sub-doelgroep", filterOptions.sub_target_groups)}
							${select("theme_id", "Thema", filterOptions.themes, true)}
							${select("format_type_id", "Toepassing", filterOptions.format_types, true)}
							${select("duration_bucket_id", "Duur", filterOptions.duration_buckets)}
						</section>
					</div>
					<div class="edit__section">
						<section class="edit__section">
							<div class="edit__sechead">
								<h2>Contact</h2>
								<${Switch} label="Contactgegevens tonen" checked=${showContact} onChange=${(event) => setShowContact(event.target.checked)} />
							</div>
							<${Field} label="Contactpersoon"><input name="contact_person" defaultValue=${activity.contact_person ?? ""} disabled=${!showContact} /><//>
							<${Field} label="Contact e-mail"><input name="contact_email" type="email" defaultValue=${activity.contact_email ?? ""} disabled=${!showContact} /><//>
							<${Field} label="Website"><input name="url" type="url" defaultValue=${activity.url ?? ""} /><//>
							<${Field} label="Taal"><input name="language_code" maxlength="5" defaultValue=${activity.language_code ?? "nl"} /><//>
						</section>
					</div>
				</div>
			</div>
			<div class="edit__footer">
				<p class="edit__error" role="alert">${error}</p>
				<button class="button edit__submit" type="submit" disabled=${isSaving} aria-busy=${isSaving ? "true" : null}>
					<${Icon} className="edit__submit-icon" name="check" />
					<span>${isSaving ? "Opslaan…" : "Opslaan"}</span>
				</button>
			</div>
		</form>`;
}
