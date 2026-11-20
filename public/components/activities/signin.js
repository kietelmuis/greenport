import { saveToken } from "./data.js";
import { h, icon } from "./dom.js";

const EYE = "M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7S2 12 2 12Z M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6Z";
const EYE_OFF = "M3 3l18 18 M10.6 5.1A10 10 0 0 1 12 5c6.5 0 10 7 10 7a17 17 0 0 1-3.2 4.2 M6.6 6.6A17 17 0 0 0 2 12s3.5 7 10 7a9.7 9.7 0 0 0 5.4-1.6 M9.9 9.9a3 3 0 0 0 4.2 4.2";

const link = (cls, href, text) => h("a", { class: cls, href, onclick: (e) => e.stopImmediatePropagation() }, text);

async function post(path, body) {
	const r = await fetch(`/api/${path}`, {
		method: "POST",
		headers: { "Content-Type": "application/json" },
		body: JSON.stringify(body),
	});
	if (r.status === 404 || r.status === 405) throw new Error("Inloggen is op deze server nog niet ingesteld.");
	if (r.status === 401) throw new Error("Onjuist e-mailadres of wachtwoord.");
	if (!r.ok) {
		const data = await r.json().catch(() => ({}));
		throw new Error(data.error || r.statusText);
	}
	return r.json().catch(() => ({}));
}

function passwordField() {
	const input = h("input", { id: "login-password", name: "password", type: "password", required: true, autocomplete: "current-password" });
	const toggle = h("button", { type: "button", class: "login__reveal", "aria-label": "Wachtwoord tonen", "aria-pressed": "false" }, icon("login__eye", EYE));
	toggle.addEventListener("click", () => {
		const show = input.type === "password";
		input.type = show ? "text" : "password";
		toggle.setAttribute("aria-pressed", String(show));
		toggle.setAttribute("aria-label", show ? "Wachtwoord verbergen" : "Wachtwoord tonen");
		toggle.replaceChildren(icon("login__eye", show ? EYE_OFF : EYE));
		input.focus();
	});
	return h(
		"div",
		{ class: "form__field" },
		h("label", { for: "login-password" }, "Wachtwoord"),
		h("div", { class: "login__password" }, input, toggle),
	);
}

function shell(title, intro, form) {
	return h(
		"div",
		{ class: "login" },
		h(
			"div",
			{ class: "login__card" },
			h("header", { class: "login__head header__caption" }, h("h1", {}, title), h("p", {}, intro)),
			form,
		),
		link("login__home", "#/", "Terug naar alle activiteiten"),
	);
}

function submitter(form, button, errorBox, action) {
	form.addEventListener("submit", async (e) => {
		e.preventDefault();
		errorBox.textContent = "";
		button.disabled = true;
		try {
			await action(new FormData(form));
		} catch (err) {
			errorBox.textContent = err.message;
		} finally {
			button.disabled = false;
		}
	});
}

export function renderSignin() {
	const errorBox = h("p", { class: "edit__error", role: "alert" });
	const submit = h("button", { class: "button login__submit", type: "submit" }, "Inloggen");
	const form = h(
		"form",
		{ class: "login__form" },
		h(
			"label",
			{ class: "form__field" },
			"E-mailadres",
			h("input", { name: "email", type: "email", required: true, autocomplete: "email", autofocus: true }),
		),
		passwordField(),
		h(
			"div",
			{ class: "login__options" },
			h(
				"label",
				{ class: "switch" },
				h("input", { type: "checkbox", name: "remember", class: "switch__input" }),
				h("span", { class: "switch__track", "aria-hidden": "true" }, h("span", { class: "switch__knob" })),
				h("span", {}, "Onthoud mij"),
			),
			link("login__link", "#/wachtwoord-vergeten", "Wachtwoord vergeten?"),
		),
		errorBox,
		submit,
	);
	submitter(form, submit, errorBox, async (fd) => {
		const remember = fd.has("remember");
		const { token } = await post("login", { email: fd.get("email"), password: fd.get("password"), remember });
		if (token) saveToken(token, remember);
		location.hash = "#/";
	});
	document.querySelector("#detail").replaceChildren(shell("Inloggen", "Log in met je account om verder te gaan.", form));
}

export function renderForgot() {
	const errorBox = h("p", { class: "edit__error", role: "alert" });
	const submit = h("button", { class: "button login__submit", type: "submit" }, "Verstuur resetlink");
	const form = h(
		"form",
		{ class: "login__form" },
		h(
			"label",
			{ class: "form__field" },
			"E-mailadres",
			h("input", { name: "email", type: "email", required: true, autocomplete: "email", autofocus: true }),
		),
		errorBox,
		submit,
		link("login__link login__back", "#/inloggen", "Terug naar inloggen"),
	);
	submitter(form, submit, errorBox, async (fd) => {
		await post("password-reset", { email: fd.get("email") });
		form.replaceChildren(
			h("p", { class: "login__sent", role: "status" }, "Als dit e-mailadres bij ons bekend is, ontvang je zo een e-mail met een link om je wachtwoord opnieuw in te stellen."),
			link("login__link login__back", "#/inloggen", "Terug naar inloggen"),
		);
	});
	document
		.querySelector("#detail")
		.replaceChildren(shell("Wachtwoord vergeten", "Vul je e-mailadres in en we sturen je een link om een nieuw wachtwoord in te stellen.", form));
}
