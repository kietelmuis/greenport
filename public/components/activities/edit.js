import { TOKEN_KEY, api, remember } from "./data.js";
import { chevronBack, h, icon } from "./dom.js";

// lookup lists for the selects; facets return every value with its name (or label for durations)
export function loadOptions() {
	return api("activities/facets", new URLSearchParams());
}

function field(label, control) {
	return h("label", { class: "form__field" }, label, control);
}

// A styled listbox. The native select stays in the form (visually hidden) and holds the value.
function select(name, label, items, current, required) {
	const opts = [
		{ value: "", name: required ? "— kies —" : "— geen —" },
		...items.map((i) => ({ value: String(i.id), name: i.name })),
	];
	const native = h(
		"select",
		{ name, class: "dd__native", tabindex: "-1", "aria-hidden": "true" },
		opts.map((o) => h("option", { value: o.value, selected: o.value === String(current ?? "") || null }, o.name)),
	);
	const value = h("span", { class: "dd__value" });
	const button = h(
		"button",
		{ type: "button", class: "dd__button", "aria-haspopup": "listbox", "aria-expanded": "false", "aria-label": label },
		value,
		icon("dd__chevron", "M6 9l6 6 6-6"),
	);
	const list = h(
		"ul",
		{ class: "dd__list", role: "listbox", hidden: true },
		opts.map((o) => h("li", { class: "dd__option", role: "option", tabindex: "-1", "data-value": o.value, "aria-selected": "false" }, o.name)),
	);
	const options = [...list.children];

	const sync = () => {
		value.textContent = opts.find((o) => o.value === native.value)?.name ?? "";
		options.forEach((li, i) => li.setAttribute("aria-selected", String(opts[i].value === native.value)));
	};
	const open = (on) => {
		list.hidden = !on;
		button.setAttribute("aria-expanded", String(on));
		if (on) (options.find((li) => li.getAttribute("aria-selected") === "true") ?? options[0]).focus();
	};
	const pick = (v) => {
		native.value = v;
		sync();
		open(false);
		button.focus();
	};
	sync();

	button.addEventListener("click", () => open(list.hidden));
	button.addEventListener("keydown", (e) => {
		if (e.key === "ArrowDown" || e.key === "ArrowUp") {
			e.preventDefault();
			open(true);
		}
	});
	list.addEventListener("click", (e) => {
		const li = e.target.closest(".dd__option");
		if (li) pick(li.dataset.value);
	});
	list.addEventListener("keydown", (e) => {
		const i = options.indexOf(document.activeElement);
		if (e.key === "ArrowDown") {
			e.preventDefault();
			options[Math.min(i + 1, options.length - 1)].focus();
		} else if (e.key === "ArrowUp") {
			e.preventDefault();
			options[Math.max(i - 1, 0)].focus();
		} else if (e.key === "Enter" || e.key === " ") {
			e.preventDefault();
			pick(document.activeElement.dataset.value);
		} else if (e.key === "Escape") {
			open(false);
			button.focus();
		} else if (e.key === "Tab") {
			open(false);
		}
	});

	const wrap = h("div", { class: "dd" }, native, button, list);
	wrap.addEventListener("focusout", (e) => {
		if (!wrap.contains(e.relatedTarget)) open(false);
	});
	return h("div", { class: "form__field" }, label, wrap);
}

function section(title, ...children) {
	return h("section", { class: "edit__section" }, h("h3", {}, title), ...children);
}

function row(...children) {
	return h("div", { class: "edit__row" }, ...children);
}

async function save(form, a) {
	const fd = new FormData(form);
	const text = (k) => (fd.get(k) ?? "").toString().trim();
	const optText = (k) => text(k) || null;
	const optNum = (k) => (text(k) ? Number(text(k)) : null);

	if (!text("target_group_id") || !text("theme_id") || !text("format_type_id")) {
		throw new Error("Kies een doelgroep, thema en toepassing.");
	}

	const token = text("token");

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

	const r = await fetch(`/api/activities/${a.id}`, {
		method: "PUT",
		headers: { "Content-Type": "application/json", Authorization: `Bearer ${token}` },
		body: JSON.stringify(body),
	});
	if (!r.ok) {
		const data = await r.json().catch(() => ({}));
		throw new Error(data.error || r.statusText);
	}
	sessionStorage.setItem(TOKEN_KEY, token);
	return r.json();
}

export function renderEdit(a, opts) {
	const detail = document.querySelector("#detail");
	const back = `#/activiteit/${a.id}`;

	if (!opts) {
		detail.replaceChildren(h("p", { class: "empty" }, "Kon de keuzelijsten niet laden. ", h("a", { href: back }, "Terug")));
		return;
	}

	const errorBox = h("p", { class: "edit__error", role: "alert" });
	const submit = h("button", { class: "btn", type: "submit" }, "Opslaan");

	// disabled fields are left out of FormData, so hidden contact details save as null
	const shown = a.contact_person != null || a.contact_email != null;
	const contactPerson = h("input", { name: "contact_person", value: a.contact_person ?? "", disabled: !shown || null });
	const contactEmail = h("input", { name: "contact_email", type: "email", value: a.contact_email ?? "", disabled: !shown || null });
	const contactToggle = h(
		"label",
		{ class: "switch" },
		h("input", {
			type: "checkbox",
			class: "switch__input",
			checked: shown || null,
			onchange: (e) => {
				contactPerson.disabled = contactEmail.disabled = !e.target.checked;
			},
		}),
		h("span", { class: "switch__track", "aria-hidden": "true" }, h("span", { class: "switch__knob" })),
		h("span", {}, "Contactgegevens tonen"),
	);

	const form = h(
		"form",
		{
			class: "edit",
			onsubmit: async (e) => {
				e.preventDefault();
				errorBox.textContent = "";
				submit.disabled = true;
				try {
					const updated = await save(form, a);
					remember([updated]);
					location.hash = back;
				} catch (err) {
					errorBox.textContent = err.message;
					submit.disabled = false;
				}
			},
		},
		h(
			"header",
			{ class: "detail__hero" },
			h("a", { class: "detail__back", href: back }, chevronBack(), "Terug naar activiteit"),
			h("h1", {}, "Activiteit bewerken"),
			h("p", { class: "detail__org" }, a.title),
		),
		h(
			"div",
			{ class: "edit__layout" },
			h(
				"div",
				{ class: "edit__main" },
				section(
					"Inhoud",
					field("Titel", h("input", { name: "title", required: true, value: a.title })),
					field("Beschrijving", h("textarea", { name: "description", required: true, rows: 6 }, a.description)),
				),
				section(
					"Vereisten",
					row(
						field("Benodigdheden", h("textarea", { name: "requirements" }, a.requirements ?? "")),
						field("Voorkennis", h("textarea", { name: "prerequisites" }, a.prerequisites ?? "")),
					),
				),
					h(
						"div",
						{ class: "edit__pair" },
						h(
							"div",
							{ class: "edit__section" },
							section(
								"Indeling",
								select("organizer_id", "Organisator", opts.organizers, a.organizer_id, false),
								select("target_group_id", "Doelgroep", opts.target_groups, a.target_group_id, true),
								select("sub_target_group_id", "Sub-doelgroep", opts.sub_target_groups, a.sub_target_group_id, false),
								select("theme_id", "Thema", opts.themes, a.theme_id, true),
								select("format_type_id", "Toepassing", opts.format_types, a.format_type_id, true),
								select("duration_bucket_id", "Duur", opts.duration_buckets, a.duration_bucket_id, false),
							),
						),
						h(
							"div",
							{ class: "edit__section" },
							h(
								"section",
								{ class: "edit__section" },
								h(
									"div",
									{ class: "edit__sechead" },
									h("h3", {}, "Contact"),
									contactToggle,
								),
								field("Contactpersoon", contactPerson),
								field("Contact e-mail", contactEmail),
								field("Website", h("input", { name: "url", type: "url", value: a.url ?? "" })),
								field("Taal", h("input", { name: "language_code", maxlength: 5, value: a.language_code ?? "nl" })),
							),
						),
					),
			),
			h(
				"aside",
				{ class: "edit__side" },
				h(
					"div",
					{ class: "edit__save edit__actions" },
					h("h3", {}, "Opslaan"),
					field("Beheerderstoken", h("input", { name: "token", type: "password", required: true, value: sessionStorage.getItem(TOKEN_KEY) ?? "", autocomplete: "off" })),
					submit,
					h("a", { class: "edit__cancel", href: back }, "Annuleren"),
					errorBox,
				),
			),
		),
	);

	detail.replaceChildren(form);
}
