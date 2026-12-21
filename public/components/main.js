import { html, render } from "./preact.js";
import { fetchJson, getActivity, getToken } from "./shared/data.js";
import { Detail } from "./activity/detail.js";
import { Edit } from "./edit/edit.js";
import { Propose } from "./propose/propose.js";
import { Review } from "./propose/review.js";
import { Pending } from "./propose/pending.js";
import { List } from "./activities/list.js";
import { Forgot, Signin } from "./signin/signin.js";
import { prefersReducedMotion } from "./shared/ui.js";

const root = document.querySelector("#content");
const AUTH_PAGES = { "#/inloggen": Signin, "#/wachtwoord-vergeten": Forgot };
const PROPOSE_HASH = "#/activiteit-voorstellen";

let listVisit = 0;
let onList = true;
let isFirstRoute = true;

/** Renders the list, kept mounted, next to the current page. */
function renderPage(view, hash, animate) {
    render(
        html`
			<${List} hidden=${!!view} listVisit=${listVisit} />
			<article key=${hash} id="detail" class=${animate ? "detail animate" : "detail"} hidden=${!view}>${view}</article>`,
        root,
    );
}

/** Shows the page for the URL hash; editing requires a login token. */
async function route() {
    const animate = !isFirstRoute;
    isFirstRoute = false;
    const hash = location.hash;
    const match = hash.match(/^#\/activiteit\/(\d+)(\/bewerken)?$/);
    const editing = !!match?.[2];
    const reviewToken = hash.match(/^#\/voorstel\/(\w+)$/)?.[1];

    const pending = hash.match(/^#\/voorstellen(?:\/(\w+))?$/);

    if ((editing || pending) && !getToken()) {
        location.hash = "#/inloggen";

        return;
    }

    const proposing = hash === PROPOSE_HASH;
    const proposeData = proposing
        ? await Promise.all([
              fetchJson("proposals").catch(() => null),
              fetchJson("activities/filters").catch(() => null),
          ])
        : null;

    const activity = match && (await getActivity(Number(match[1])));
    const filterOptions =
        editing && activity
            ? await fetchJson("activities/filters").catch(() => null)
            : null;

    if (hash !== location.hash) return;

    const AuthPage = AUTH_PAGES[hash];
    let view = null;

    if (proposing)
        view = html`<${Propose} enabled=${proposeData[0]?.enabled} recaptcha=${proposeData[0]?.recaptcha} filterOptions=${proposeData[1]} />`;
    else if (reviewToken) view = html`<${Review} token=${reviewToken} />`;
    else if (pending?.[1]) view = html`<${Review} id=${pending[1]} />`;
    else if (pending) view = html`<${Pending} />`;
    else if (AuthPage) view = html`<${AuthPage} />`;
    else if (editing && activity)
        view = html`<${Edit} activity=${activity} filterOptions=${filterOptions} />`;
    else if (activity) view = html`<${Detail} activity=${activity} />`;
    else if (match)
        view = html`<div class="empty">Activiteit niet gevonden. <a href="#/">Terug naar alle activiteiten</a></div>`;

    let title = "Activiteiten";
    if (proposing) title = "Activiteit voorstellen";
    else if (reviewToken) title = "Nieuw voorstel";
    else if (pending) title = pending[1] ? "Nieuw voorstel" : "Voorstellen";
    else if (hash === "#/inloggen") title = "Inloggen";
    else if (hash === "#/wachtwoord-vergeten") title = "Wachtwoord vergeten";
    else if (match) title = activity?.title ?? "Activiteit niet gevonden";

    const wasOnList = onList;
    onList = !view;

    if (onList && !wasOnList) listVisit++;
    const useViewTransition =
        animate &&
        !!document.startViewTransition &&
        !prefersReducedMotion() &&
        wasOnList !== onList;

    const updatePage = () => {
        document.title = `${title} | Greenchain NH`;
        renderPage(view, hash, animate && !useViewTransition);
        window.scrollTo(0, 0);
    };

    if (useViewTransition) {
        document.documentElement.dataset.nav = view ? "forward" : "back";
        document.startViewTransition(updatePage);
    } else updatePage();
}

renderPage(null, "", false);
window.addEventListener("hashchange", route);
route();
