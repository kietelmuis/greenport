import { html, render } from "../preact.js";
import { api, getActivity, getToken } from "./data.js";
import { Detail } from "./detail.js";
import { Edit } from "./edit.js";
import { List } from "./list.js";
import { Forgot, Signin } from "./signin.js";
import { prefersReducedMotion } from "./ui.js";

const root = document.querySelector("#content");
const AUTH = { "#/inloggen": Signin, "#/wachtwoord-vergeten": Forgot };

let visit = 0;
let onList = true;
let first = true;

function show(view, hash, animate) {
	render(
		html`
			<${List} hidden=${!!view} visit=${visit} />
			<article key=${hash} id="detail" class=${animate ? "detail animate" : "detail"} hidden=${!view}>${view}</article>`,
		root,
	);
}

async function route() {
	const animate = !first;
	first = false;
	const hash = location.hash;
	const m = hash.match(/^#\/activiteit\/(\d+)(\/bewerken)?$/);
	const editing = !!m?.[2];

	if (editing && !getToken()) {
		location.hash = "#/inloggen";

		return;
	}

	const act = m && (await getActivity(Number(m[1])));
	const opts = editing && act ? await api("activities/facets").catch(() => null) : null;

	if (hash !== location.hash) return;

	const Auth = AUTH[hash];
	let view = null;

	if (Auth) view = html`<${Auth} />`;
	else if (editing && act) view = html`<${Edit} a=${act} opts=${opts} />`;
	else if (act) view = html`<${Detail} a=${act} />`;
	else if (m) view = html`<div class="empty">Activiteit niet gevonden. <a href="#/">Terug naar alle activiteiten</a></div>`;

	const wasList = onList;
	onList = !view;

	if (onList && !wasList) visit++;
	const useVT = animate && !!document.startViewTransition && !prefersReducedMotion() && wasList !== onList;

	const swap = () => {
		show(view, hash, animate && !useVT);
		window.scrollTo(0, 0);
	};

	if (useVT) {
		document.documentElement.dataset.nav = view ? "forward" : "back";
		document.startViewTransition(swap);
	} else swap();
}

show(null, "", false);
window.addEventListener("hashchange", route);
route();
