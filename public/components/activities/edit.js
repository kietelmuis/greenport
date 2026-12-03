import { html, useEffect, useRef, useState } from "../preact.js";
import { remember, send } from "./data.js";
import { BackLink, Icon, Switch } from "./ui.js";

function Select({ name, label, items, current, required }) {
	const options = [{ id: "", name: required ? "— kies —" : "— geen —" }, ...items].map((o) => ({ value: String(o.id), name: o.name }));
	const [value, setValue] = useState(String(current ?? ""));
	const [open, setOpen] = useState(false);
	const button = useRef();
	const list = useRef();

	useEffect(() => {
		if (open) (list.current.querySelector('[aria-selected="true"]') ?? list.current.firstElementChild).focus();
	}, [open]);

	const close = () => {
		setOpen(false);
		button.current.focus();
	};

	const pick = (v) => {
		setValue(v);
		close();
	};

	const onButtonKey = (e) => {
		if (e.key === "ArrowDown" || e.key === "ArrowUp") {
			e.preventDefault();
			setOpen(true);
		}
	};

	const onOptionKey = (e, v) => {
		if (e.key === "ArrowDown" || e.key === "ArrowUp") {
			e.preventDefault();
			e.target[e.key === "ArrowDown" ? "nextElementSibling" : "previousElementSibling"]?.focus();
		} else if (e.key === "Enter" || e.key === " ") {
			e.preventDefault();
			pick(v);
		} else if (e.key === "Escape") close();
		else if (e.key === "Tab") setOpen(false);
	};

	return html`
		<div class="form__field">
			${label}
			<div class="dd" onfocusout=${(e) => !e.currentTarget.contains(e.relatedTarget) && setOpen(false)}>
				<input type="hidden" name=${name} value=${value} />
				<button ref=${button} type="button" class="dd__button" aria-haspopup="listbox" aria-expanded=${String(open)} aria-label=${label} onClick=${() => setOpen(!open)} onKeyDown=${onButtonKey}>
					<span class="dd__value">${options.find((o) => o.value === value)?.name}</span>
					<${Icon} cls="dd__chevron" name="down" />
				</button>
				<ul ref=${list} class="dd__list" role="listbox" hidden=${!open}>
					${options.map(
						(o) => html`
							<li class="dd__option" role="option" tabindex="-1" aria-selected=${String(o.value === value)} onClick=${() => pick(o.value)} onKeyDown=${(e) => onOptionKey(e, o.value)}>${o.name}</li>`,
					)}
				</ul>
			</div>
		</div>`;
}

const Field = ({ label, children }) => html`<label class="form__field">${label}${children}</label>`;

function save(form, id) {
	const fd = new FormData(form);
	const text = (k) => (fd.get(k) ?? "").trim();
	const optText = (k) => text(k) || null;
	const optNum = (k) => (text(k) ? Number(text(k)) : null);

	if (!text("target_group_id") || !text("theme_id") || !text("format_type_id")) {
		throw new Error("Kies een doelgroep, thema en toepassing.");
	}

	const body = {
		title: text("title"),
		description: text("description"),
		requirements: optText("requirements"),
		prerequisites: optText("prerequisites"),
		language_code: text("language_code") || "nl",
		url: optText("url"),
		contact_person: optText("contact_person"),
		contact_email: optText("contact_email"),
		organizer_id: optNum("organizer_id"),
		target_group_id: Number(text("target_group_id")),
		sub_target_group_id: optNum("sub_target_group_id"),
		theme_id: Number(text("theme_id")),
		format_type_id: Number(text("format_type_id")),
		duration_bucket_id: optNum("duration_bucket_id"),
	};

	return send("PUT", `activities/${id}`, body, {
		401: "Je sessie is verlopen. Log opnieuw in om op te slaan.",
		404: "Je kunt alleen activiteiten van je eigen organisatie bewerken.",
	});
}

export function Edit({ a, opts }) {
	const [error, setError] = useState("");
	const [busy, setBusy] = useState(false);
	const [contact, setContact] = useState(a.contact_person != null || a.contact_email != null);
	const back = `#/activiteit/${a.id}`;

	if (!opts) return html`<p class="empty">Kon de keuzelijsten niet laden. <a href=${back}>Terug</a></p>`;

	const submit = async (e) => {
		e.preventDefault();
		setError("");
		const form = e.currentTarget;

		try {
			const request = save(form, a.id);
			setBusy(true);
			remember([await request]);
			location.hash = back;
		} catch (err) {
			setError(err.message);
			setBusy(false);
		}
	};

	const select = (name, label, items, required) => html`<${Select} name=${name} label=${label} items=${items} current=${a[name]} required=${required} />`;

	return html`
		<form class="edit" onSubmit=${submit}>
			<header class="detail__hero">
				<${BackLink} href=${back}>Terug naar activiteit<//>
				<h1>Activiteit bewerken</h1>
				<p class="detail__org">${a.title}</p>
			</header>
			<div class="edit__main">
				<section class="edit__section">
					<h3>Inhoud</h3>
					<${Field} label="Titel"><input name="title" required defaultValue=${a.title} /><//>
					<${Field} label="Beschrijving"><textarea name="description" required rows="6" defaultValue=${a.description}></textarea><//>
				</section>
				<section class="edit__section">
					<h3>Vereisten</h3>
					<div class="edit__row">
						<${Field} label="Benodigdheden"><textarea name="requirements" defaultValue=${a.requirements ?? ""}></textarea><//>
						<${Field} label="Voorkennis"><textarea name="prerequisites" defaultValue=${a.prerequisites ?? ""}></textarea><//>
					</div>
				</section>
				<div class="edit__pair">
					<div class="edit__section">
						<section class="edit__section">
							<h3>Indeling</h3>
							${select("organizer_id", "Organisator", opts.organizers)}
							${select("target_group_id", "Doelgroep", opts.target_groups, true)}
							${select("sub_target_group_id", "Sub-doelgroep", opts.sub_target_groups)}
							${select("theme_id", "Thema", opts.themes, true)}
							${select("format_type_id", "Toepassing", opts.format_types, true)}
							${select("duration_bucket_id", "Duur", opts.duration_buckets)}
						</section>
					</div>
					<div class="edit__section">
						<section class="edit__section">
							<div class="edit__sechead">
								<h3>Contact</h3>
								<${Switch} label="Contactgegevens tonen" checked=${contact} onChange=${(e) => setContact(e.target.checked)} />
							</div>
							<${Field} label="Contactpersoon"><input name="contact_person" defaultValue=${a.contact_person ?? ""} disabled=${!contact} /><//>
							<${Field} label="Contact e-mail"><input name="contact_email" type="email" defaultValue=${a.contact_email ?? ""} disabled=${!contact} /><//>
							<${Field} label="Website"><input name="url" type="url" defaultValue=${a.url ?? ""} /><//>
							<${Field} label="Taal"><input name="language_code" maxlength="5" defaultValue=${a.language_code ?? "nl"} /><//>
						</section>
					</div>
				</div>
			</div>
			<div class="edit__footer">
				<p class="edit__error" role="alert">${error}</p>
				<button class="button edit__submit" type="submit" disabled=${busy} aria-busy=${busy ? "true" : null}>
					<${Icon} cls="edit__submit-icon" name="check" />
					<span>${busy ? "Opslaan…" : "Opslaan"}</span>
				</button>
			</div>
		</form>`;
}
