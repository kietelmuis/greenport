import "./navbar.css";
import template from "./navbar.html" with { type: "text" };

function init() {
	var s = function () {
			return jQuery;
		},
		i = jQuery;

	function e(t) {
		"true" === s()(t).attr("aria-expanded")
			? s()(t).attr("aria-expanded", "false")
			: s()(t).attr("aria-expanded", "true");
	}

	s()(".nav__button").on("click", function (t) {
		t.preventDefault(), s()("body").toggleClass("menu-open"), e(this);
	}),
		s()('.nav__menu a[href^="#"]').on("click", function (t) {
			var e;
			s()(window).width() < 1400 &&
				(s()("body").toggleClass("menu-open"), (e = s()(s()(this).attr("href"))).length) &&
				s()("html, body").animate({ scrollTop: +e.offset().top }, 600);
		}),
		s()('a[href^="#"]').on("click", function (t) {
			t.preventDefault();
			t = s()(s()(this).attr("href"));
			t.length && s()("html, body").animate({ scrollTop: +t.offset().top }, 600);
		});

	i(window).on("scroll", function () {
		0 < i(window).scrollTop() ? i("body").addClass("scrolled") : i("body").removeClass("scrolled");
	}),
		0 < i(window).scrollTop() ? i("body").addClass("scrolled") : i("body").removeClass("scrolled");
}

class GreenchainNavbar extends HTMLElement {
	connectedCallback() {
		const t = document.createElement("template");
		t.innerHTML = template;
		this.replaceWith(t.content);
		init();
	}
}

customElements.define("greenchain-navbar", GreenchainNavbar);
