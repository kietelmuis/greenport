const menuButton = document.querySelector(".nav__button");

/** Opens or closes the mobile menu; the CSS reacts to `menu-open` on the body. */
function toggleMenu() {
    const open = document.body.classList.toggle("menu-open");
    menuButton.setAttribute("aria-expanded", String(open));
}

menuButton.addEventListener("click", toggleMenu);

/**
 * Scroll to in-page targets by hand, so the hash router doesn't treat them as routes.
 * Below 1400px (87.5em in the CSS) a menu link also closes the menu.
 */
for (const link of document.querySelectorAll(
    '.skip-link, .nav__menu a[href^="#"]',
)) {
    link.addEventListener("click", (event) => {
        if (link.closest(".nav__menu") && innerWidth < 1400) toggleMenu();
        if (link.hash.startsWith("#/")) return;

        event.preventDefault();
        document
            .querySelector(link.getAttribute("href"))
            ?.scrollIntoView({ behavior: "smooth" });
    });
}

/** Sets `scrolled` on the body to restyle the navbar once the page leaves the top. */
const onScroll = () => document.body.classList.toggle("scrolled", scrollY > 0);
addEventListener("scroll", onScroll, { passive: true });
onScroll();
