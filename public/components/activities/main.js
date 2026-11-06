import { getActivity } from "./data.js";
import { renderDetail } from "./detail.js";
import { h, prefersReducedMotion } from "./dom.js";
import { initFilters, refresh } from "./list.js";

// added from JS so it lands after the navbar's own stylesheet, which wins ties when it comes later
const css = document.createElement("link");
css.rel = "stylesheet";
css.href = new URL("./activities.css", import.meta.url);
document.head.append(css);

// "#/activiteit/<id>" shows the full-page detail, anything else the list
let firstRoute = true;

async function route() {
	const animate = !firstRoute;
	firstRoute = false;
	const hash = location.hash;
	const m = hash.match(/^#\/activiteit\/(\d+)$/);
	const list = document.querySelector("#list-view");
	const detail = document.querySelector("#detail");
	const act = m && (await getActivity(Number(m[1])));
	if (hash !== location.hash) return; // navigated again while loading

	const useVT = animate && !!document.startViewTransition && !prefersReducedMotion() && !list.hidden !== !m;

	const swap = () => {
		list.hidden = !!m;
		detail.hidden = !m;
		if (m) {
			if (act) renderDetail(act);
			else detail.replaceChildren(h("div", { class: "empty" }, "Activiteit niet gevonden. ", h("a", { href: "#/" }, "Terug naar alle activiteiten")));
		}
		// the CSS entrance animation only runs when no view transition is doing the work
		detail.classList.toggle("animate", animate && !useVT);
		window.scrollTo(0, 0);
	};

	if (useVT) {
		document.documentElement.dataset.nav = m ? "forward" : "back";
		document.startViewTransition(swap);
	} else swap();
}

initFilters();
window.addEventListener("hashchange", route);
route();
refresh();
