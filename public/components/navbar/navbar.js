const menuButton = document.querySelector(".nav__button");

function toggleMenu() {
	const open = document.body.classList.toggle("menu-open");
	menuButton.setAttribute("aria-expanded", String(open));
}

menuButton.addEventListener("click", toggleMenu);

for (const link of document.querySelectorAll('.skip-link, .nav__menu a[href^="#"]')) {
	link.addEventListener("click", (event) => {
		event.preventDefault();

		if (link.closest(".nav__menu") && innerWidth < 1400) toggleMenu();
		document.querySelector(link.getAttribute("href"))?.scrollIntoView({ behavior: "smooth" });
	});
}

const onScroll = () => document.body.classList.toggle("scrolled", scrollY > 0);
addEventListener("scroll", onScroll, { passive: true });
onScroll();
