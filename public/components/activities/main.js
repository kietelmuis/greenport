import { getActivity, getToken } from "./data.js";
import { renderDetail } from "./detail.js";
import { renderEdit, loadOptions } from "./edit.js";
import { h, prefersReducedMotion } from "./dom.js";
import { initFilters, refresh, reloadPage } from "./list.js";
import { renderForgot, renderSignin } from "./signin.js";

// added from JS so it lands after the navbar's own stylesheet, which wins ties when it comes later
const css = document.createElement("link");
css.rel = "stylesheet";
css.href = new URL("./activities.css", import.meta.url);
document.head.append(css);

// "#/activiteit/<id>" shows the full-page detail, "#/activiteit/<id>/bewerken" the edit form, anything else the list
let firstRoute = true;

async function route() {
	const animate = !firstRoute;
	firstRoute = false;
	const hash = location.hash;
	const m = hash.match(/^#\/activiteit\/(\d+)(\/bewerken)?$/);
	const auth = { "#/inloggen": renderSignin, "#/wachtwoord-vergeten": renderForgot }[hash];
	const editing = !!(m && m[2]);
	if (editing && !getToken()) {
		location.hash = "#/inloggen";
		return;
	}
	const list = document.querySelector("#list-view");
	const detail = document.querySelector("#detail");
	const act = m && (await getActivity(Number(m[1])));
	const opts = editing && act ? await loadOptions().catch(() => null) : null;
	if (hash !== location.hash) return; // navigated again while loading

	const useVT = animate && !!document.startViewTransition && !prefersReducedMotion() && !list.hidden !== !(m || auth);

	const swap = () => {
		list.hidden = !!(m || auth);
		detail.hidden = !(m || auth);
		if (auth) auth();
		else if (m) {
			if (editing && act) renderEdit(act, opts);
			else if (act) renderDetail(act);
			else detail.replaceChildren(h("div", { class: "empty" }, "Activiteit niet gevonden. ", h("a", { href: "#/" }, "Terug naar alle activiteiten")));
		}
		// the CSS entrance animation only runs when no view transition is doing the work
		detail.classList.toggle("animate", animate && !useVT);
		window.scrollTo(0, 0);
	};

	// back on the list after the first load: show changes made on the detail or edit page
	if (!m && !auth && animate) reloadPage();

	if (useVT) {
		document.documentElement.dataset.nav = m || auth ? "forward" : "back";
		document.startViewTransition(swap);
	} else swap();
}

initFilters();
window.addEventListener("hashchange", route);
route();
refresh();
