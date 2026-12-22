import { getToken, removeToken, sendJson } from "../shared/data.js";

const menuButton = document.querySelector(".nav__button");

/** Opens or closes the mobile menu; the CSS reacts to `menu-open` on the body. */
function toggleMenu() {
    const open = document.body.classList.toggle("menu-open");
    menuButton.setAttribute("aria-expanded", String(open));

    for (const covered of document.querySelectorAll("#content, .footer"))
        covered.inert = open;
}

const menuIsOpen = () => document.body.classList.contains("menu-open");

menuButton.addEventListener("click", toggleMenu);

addEventListener("keydown", (event) => {
    if (event.key === "Escape" && menuIsOpen()) {
        toggleMenu();
        menuButton.focus();
    }
});

/** From 1400px (87.5em in the CSS) there is no mobile menu to leave open. */
matchMedia("(min-width: 87.5em)").addEventListener("change", (event) => {
    if (event.matches && menuIsOpen()) toggleMenu();
});

for (const link of document.querySelectorAll(".nav a")) {
    link.addEventListener("click", () => {
        if (menuIsOpen())
            toggleMenu();
    });
}

function markCurrent() {
    const hash = location.hash || "#/";

    for (const link of document.querySelectorAll(".nav__menu li a"))
        link.ariaCurrent = link.getAttribute("href") === hash ? "page" : null;
}

addEventListener("hashchange", markCurrent);
markCurrent();

/** Logged in, the menu has the proposals tab instead of the login button. */
function showAccount() {
    const loggedIn = !!getToken();
    document.querySelector("#pending").hidden = !loggedIn;

    for (const link of document.querySelectorAll('.nav a[href="#/inloggen"]'))
        link.hidden = loggedIn;
}

addEventListener("hashchange", showAccount);
showAccount();

/** Scroll to the skip link target by hand, so the hash router doesn't treat it as a route. */
document.querySelector(".skip-link").addEventListener("click", (event) => {
    event.preventDefault();
    document.querySelector("#content").scrollIntoView({ behavior: "smooth" });
});

/** Sets `scrolled` on the body to restyle the navbar once the page leaves the top. */
const onScroll = () => document.body.classList.toggle("scrolled", scrollY > 0);
addEventListener("scroll", onScroll, { passive: true });
onScroll();

const logoutItem = document.querySelector("#logout");

function updateLogout() {
    logoutItem.hidden = !getToken();
}

async function logout() {
    try {
        await sendJson("POST", "logout");
    } catch (error) {
        console.error(error);
    }

    removeToken();
    updateLogout();
    if (document.body.classList.contains("menu-open")) toggleMenu();
    location.hash = "#/inloggen";
}

logoutItem.addEventListener("click", logout);
addEventListener("hashchange", updateLogout);
updateLogout();
