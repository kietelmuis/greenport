const toggle = document.querySelector(".nav__button");

function toggleMenu() {
	const open = document.body.classList.toggle("menu-open");
	toggle.setAttribute("aria-expanded", String(open));
}

toggle.addEventListener("click", toggleMenu);

for (const a of document.querySelectorAll('.skip-link, .nav__menu a[href^="#"]')) {
	a.addEventListener("click", (e) => {
		e.preventDefault();

		if (a.closest(".nav__menu") && innerWidth < 1400) toggleMenu();
		document.querySelector(a.getAttribute("href"))?.scrollIntoView({ behavior: "smooth" });
	});
}

const onScroll = () => document.body.classList.toggle("scrolled", scrollY > 0);
addEventListener("scroll", onScroll, { passive: true });
onScroll();
