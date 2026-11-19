import { TOKEN_KEY, getRelated } from "./data.js";
import { card, chevronBack, h, icon, pencil, safeUrl, tags } from "./dom.js";

function detailSection(title, text) {
	return text ? h("section", { class: "detail__section" }, h("h2", {}, title), h("p", {}, text)) : null;
}

// The data has no address field yet, so Google searches by organizer name.
function locationCard(name) {
	const q = encodeURIComponent(name);
	return h(
		"section",
		{ class: "location" },
		h("h3", {}, "Locatie"),
		h("p", { class: "location__name" }, name),
		h("iframe", {
			class: "location__map",
			title: `Kaart van ${name}`,
			src: `https://www.google.com/maps?q=${q}&hl=nl&output=embed`,
			loading: "lazy",
			referrerpolicy: "no-referrer",
		}),
		h("a", { class: "button is-style-ghost", href: `https://www.google.com/maps/search/?api=1&query=${q}`, target: "_blank", rel: "noopener" }, "Open in Google Maps"),
	);
}

// name and email as one block
function contactCard(a) {
	const name = a.contact_person ?? (a.contact_email ? (a.organizer?.name ?? "Contact") : null);
	return h(
		"aside",
		{ class: "contact" },
		h("h3", {}, "Contactpersoon"),
		name
			? h(
					"div",
					{},
					h("p", { class: "contact__name" }, name),
					a.contact_email && h("a", { class: "contact__link", href: `mailto:${a.contact_email}` }, a.contact_email, icon("contact__link-icon", "M14 4h6v6M20 4l-9 9M18 14v6H4V6h6")),
				)
			: h("p", { class: "contact__none" }, "Geen contactpersoon bekend voor deze activiteit."),
	);
}

// the activity's own website, kept apart from the contact person
function websiteCard(url) {
	return h(
		"aside",
		{ class: "contact" },
		h("h3", {}, "Website"),
		h("a", { class: "contact__link", href: url, target: "_blank", rel: "noopener" }, url.replace(/^https?:\/\/(www\.)?/, "").replace(/\/$/, ""), icon("contact__link-icon", "M14 4h6v6M20 4l-9 9M18 14v6H4V6h6")),
	);
}

// filled in once loaded; says so when nothing shares a tag
function relatedSection(id) {
	const grid = h("div", { class: "grid" });
	const section = h("section", { class: "detail__related", hidden: true }, h("h2", {}, "Vergelijkbare activiteiten"), grid);
	getRelated(id).then((list) => {
		grid.replaceChildren(
			...(list.length
				? list.map((r, i) => card(r, { class: "enter", style: `--i:${i}` }))
				: [h("p", { class: "detail__related-none" }, "Geen vergelijkbare activiteiten gevonden.")]),
		);
		section.hidden = false;
	});
	return section;
}

export function renderDetail(a) {
	const facts = [a.duration_bucket?.label, a.language_code && a.language_code.toUpperCase()].filter(Boolean);
	const url = safeUrl(a.url);

	document.querySelector("#detail").replaceChildren(
		h(
			"header",
			{ class: "detail__hero" },
			h("a", { class: "detail__back", href: "#/" }, chevronBack(), "Alle activiteiten"),
			h(
				"div",
				{ class: "header__caption" },
				h("h1", {}, a.title),
				a.organizer && h("p", { class: "detail__org" }, a.organizer.name),
				h("div", { class: "tags" }, [...tags(a, true).children, ...facts.map((f) => h("span", { class: "tag" }, f))]),
			),
			sessionStorage.getItem(TOKEN_KEY) ? h("a", { class: "detail__edit", href: `#/activiteit/${a.id}/bewerken`, title: "Bewerken", "aria-label": "Activiteit bewerken" }, pencil()) : null,
		),
		h(
			"div",
			{ class: "detail__layout" },
			h(
				"div",
				{ class: "detail__main" },
				detailSection("Beschrijving", a.description),
				detailSection("Benodigdheden", a.requirements),
				detailSection("Voorkennis", a.prerequisites),
				h("div", { class: "detail__info" }, contactCard(a), url && websiteCard(url)),
			),
			h(
				"div",
				{ class: "detail__side" },
				a.organizer && locationCard(a.organizer.name),
			),
		),
		relatedSection(a.id),
	);
}
