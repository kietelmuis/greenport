import { html, useEffect, useState } from "../preact.js";
import { getRelated, getToken } from "./data.js";
import { BackLink, Card, Icon, Tags, safeUrl } from "./ui.js";

const Section = ({ title, text }) => text && html`<section class="detail__section"><h2>${title}</h2><p>${text}</p></section>`;

function Location({ name }) {
	const q = encodeURIComponent(name);

	return html`
		<section class="location">
			<h3>Locatie</h3>
			<p class="location__name">${name}</p>
			<iframe class="location__map" title=${`Kaart van ${name}`} src=${`https://www.google.com/maps?q=${q}&hl=nl&output=embed`} loading="lazy" referrerpolicy="no-referrer"></iframe>
			<a class="button is-style-ghost" href=${`https://www.google.com/maps/search/?api=1&query=${q}`} target="_blank" rel="noopener">Open in Google Maps</a>
		</section>`;
}

const ContactLink = ({ href, text, ...props }) => html`
	<a class="contact__link" href=${href} ...${props}>${text}<${Icon} cls="contact__link-icon" name="external" /></a>`;

function Contact({ a }) {
	const name = a.contact_person ?? (a.contact_email ? (a.organizer?.name ?? "Contact") : null);

	return html`
		<aside class="contact">
			<h3>Contactpersoon</h3>
			${name
				? html`<div>
						<p class="contact__name">${name}</p>
						${a.contact_email && html`<${ContactLink} href=${`mailto:${a.contact_email}`} text=${a.contact_email} />`}
					</div>`
				: html`<p class="contact__none">Geen contactpersoon bekend voor deze activiteit.</p>`}
		</aside>`;
}

const Website = ({ url }) => html`
	<aside class="contact">
		<h3>Website</h3>
		<${ContactLink} href=${url} text=${url.replace(/^https?:\/\/(www\.)?/, "").replace(/\/$/, "")} target="_blank" rel="noopener" />
	</aside>`;

function Related({ id }) {
	const [list, setList] = useState(null);
	useEffect(() => void getRelated(id).then(setList), [id]);

	return (
		list &&
		html`
			<section class="detail__related">
				<h2>Vergelijkbare activiteiten</h2>
				<div class="grid">
					${list.length
						? list.map((r, i) => html`<${Card} key=${r.id} a=${r} enter=${i} />`)
						: html`<p class="detail__related-none">Geen vergelijkbare activiteiten gevonden.</p>`}
				</div>
			</section>`
	);
}

export function Detail({ a }) {
	const facts = [a.duration_bucket?.label, a.language_code?.toUpperCase()].filter(Boolean);
	const url = safeUrl(a.url);

	return html`
		<header class="detail__hero">
			<${BackLink} href="#/">Alle activiteiten<//>
			<div class="header__caption">
				<h1>${a.title}</h1>
				${a.organizer && html`<p class="detail__org">${a.organizer.name}</p>`}
				<${Tags} a=${a} extra=${facts} />
			</div>
			${getToken() &&
			html`<a class="detail__edit" href=${`#/activiteit/${a.id}/bewerken`} title="Bewerken" aria-label="Activiteit bewerken">
				<${Icon} cls="detail__edit-icon" name="pencil" />
			</a>`}
		</header>
		<div class="detail__layout">
			<div class="detail__main">
				<${Section} title="Beschrijving" text=${a.description} />
				<${Section} title="Benodigdheden" text=${a.requirements} />
				<${Section} title="Voorkennis" text=${a.prerequisites} />
				<div class="detail__info">
					<${Contact} a=${a} />
					${url && html`<${Website} url=${url} />`}
				</div>
			</div>
			<div class="detail__side">${a.organizer && html`<${Location} name=${a.organizer.name} />`}</div>
		</div>
		<${Related} id=${a.id} />`;
}
