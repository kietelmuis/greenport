const menuButton = document.querySelector(".nav__button");

/** Opens or closes the mobile menu; the CSS reacts to `menu-open` on the body. */
function toggleMenu() {
    const open = document.body.classList.toggle("menu-open");
    menuButton.setAttribute("aria-expanded", String(open));
}

menuButton.addEventListener("click", toggleMenu);

/** Below 1400px (87.5em in the CSS) a menu link also closes the menu. */
for (const link of document.querySelectorAll(".nav a")) {
    link.addEventListener("click", () => {
        if (innerWidth < 1400 && document.body.classList.contains("menu-open"))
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

/** Scroll to the skip link target by hand, so the hash router doesn't treat it as a route. */
document.querySelector(".skip-link").addEventListener("click", (event) => {
    event.preventDefault();
    document.querySelector("#content").scrollIntoView({ behavior: "smooth" });
});

/** Sets `scrolled` on the body to restyle the navbar once the page leaves the top. */
const onScroll = () => document.body.classList.toggle("scrolled", scrollY > 0);
addEventListener("scroll", onScroll, { passive: true });
onScroll();
