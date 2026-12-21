import { html, useEffect, useState } from "../preact.js";
import { getRelated, getToken } from "../shared/data.js";
import { BackLink, Card, Icon, Tags } from "../shared/ui.js";

/** Only lets http(s) through, so `javascript:` links are never rendered. */
function safeUrl(address) {
    if (!address) return null;
    try {
        const url = new URL(address, location.href);

        return url.protocol === "http:" || url.protocol === "https:"
            ? url.href
            : null;
    } catch {
        return null;
    }
}

/** Titled block of text; renders nothing without text. */
const Section = ({ title, text }) =>
    text &&
    html`<section class="detail__section"><h2>${title}</h2><p>${text}</p></section>`;

const ContactLink = ({ href, text, ...props }) => html`
	<a class="contact__link" href=${href} ...${props}>${text}<${Icon} className="contact__link-icon" name="external" /></a>`;

function OrganizerName({ organizer }) {
    const website = safeUrl(organizer.website);

    if (!website) return organizer.name;

    return html`<${ContactLink} href=${website} text=${organizer.name} target="_blank" rel="noopener" />`;
}

/** Contact person, email and organizer, as far as they are known. */
function Contact({ activity }) {
    const { contact_person, contact_email, organizer } = activity;

    return html`
		<aside class="contact">
			<h3>Contact</h3>
			${contact_person && html`<p class="contact__name">${contact_person}</p>`}
			${contact_email && html`<${ContactLink} href=${`mailto:${contact_email}`} text=${contact_email} />`}
			${organizer && html`<p class="contact__org"><${OrganizerName} organizer=${organizer} /></p>`}
		</aside>`;
}

const Website = ({ url }) => html`
	<aside class="contact">
		<h3>Website</h3>
		<${ContactLink} href=${url} text=${url.replace(/^https?:\/\/(www\.)?/, "").replace(/\/$/, "")} target="_blank" rel="noopener" />
	</aside>`;

/** Cards of activities similar to this one. */
function Related({ id }) {
    const [activities, setActivities] = useState(null);
    useEffect(() => void getRelated(id).then(setActivities), [id]);

    return (
        activities &&
        html`
			<section class="detail__related">
				<h2>Vergelijkbare activiteiten</h2>
				<div class="grid">
					${
                        activities.length
                            ? activities.map(
                                  (related, index) =>
                                      html`<${Card} key=${related.id} activity=${related} enterIndex=${index} />`,
                              )
                            : html`<p class="detail__related-none">Geen vergelijkbare activiteiten gevonden.</p>`
                    }
				</div>
			</section>`
    );
}

/** Page for one activity, with an edit link when logged in. */
export function Detail({ activity }) {
    const details = [
        activity.duration_bucket?.label,
        activity.language_code?.toUpperCase(),
    ].filter(Boolean);
    const url = safeUrl(activity.url);
    const hasContact =
        activity.contact_person || activity.contact_email || activity.organizer;

    return html`
		<header class="detail__hero">
			<${BackLink} href="#/">Alle activiteiten<//>
			<div class="header__caption">
				<h1>${activity.title}</h1>
				${activity.organizer && html`<p class="detail__org"><${OrganizerName} organizer=${activity.organizer} /></p>`}
				<${Tags} activity=${activity} extra=${details} />
			</div>
			${
                getToken() &&
                html`<a class="detail__edit" href=${`#/activiteit/${activity.id}/bewerken`} title="Bewerken" aria-label="Activiteit bewerken">
				<${Icon} className="detail__edit-icon" name="pencil" />
			</a>`
            }
		</header>
		<div class="detail__main">
			<${Section} title="Beschrijving" text=${activity.description} />
			<${Section} title="Benodigdheden" text=${activity.requirements} />
			<${Section} title="Voorkennis" text=${activity.prerequisites} />
			<div class="detail__info">
				${hasContact && html`<${Contact} activity=${activity} />`}
				${url && html`<${Website} url=${url} />`}
				${!hasContact && !url && html`<p class="contact__none">Geen contactpersoon bekend voor deze activiteit.</p>`}
			</div>
		</div>
		<${Related} id=${activity.id} />`;
}
