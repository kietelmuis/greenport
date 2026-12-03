import { html, useRef, useState } from "../preact.js";
import { saveToken, send } from "./data.js";
import { Icon, Switch } from "./ui.js";

const post = (path, body) =>
	send("POST", path, body, {
		401: "Onjuist e-mailadres of wachtwoord.",
		404: "Inloggen is op deze server nog niet ingesteld.",
		405: "Inloggen is op deze server nog niet ingesteld.",
	});

function useSubmit(action) {
	const [error, setError] = useState("");
	const [busy, setBusy] = useState(false);
	const onSubmit = async (e) => {
		e.preventDefault();
		setError("");
		const data = new FormData(e.currentTarget);
		setBusy(true);

		try {
			await action(data);
		} catch (err) {
			setError(err.message);
		} finally {
			setBusy(false);
		}
	};

	return { error, busy, onSubmit };
}

const Shell = ({ title, intro, children }) => html`
	<div class="login">
		<div class="login__card">
			<header class="login__head header__caption"><h1>${title}</h1><p>${intro}</p></header>
			${children}
		</div>
		<a class="login__home" href="#/">Terug naar alle activiteiten</a>
	</div>`;

const EmailField = () => html`
	<label class="form__field">E-mailadres<input name="email" type="email" required autocomplete="email" autofocus /></label>`;

function PasswordField() {
	const [show, setShow] = useState(false);
	const input = useRef();
	const toggle = () => {
		setShow(!show);
		input.current.focus();
	};

	return html`
		<div class="form__field">
			<label for="login-password">Wachtwoord</label>
			<div class="login__password">
				<input ref=${input} id="login-password" name="password" type=${show ? "text" : "password"} required autocomplete="current-password" />
				<button type="button" class="login__reveal" aria-label=${show ? "Wachtwoord verbergen" : "Wachtwoord tonen"} aria-pressed=${String(show)} onClick=${toggle}>
					<${Icon} cls="login__eye" name=${show ? "eyeOff" : "eye"} />
				</button>
			</div>
		</div>`;
}

export function Signin() {
	const { error, busy, onSubmit } = useSubmit(async (fd) => {
		const remember = fd.has("remember");
		const { token } = await post("login", { email: fd.get("email"), password: fd.get("password"), remember });

		if (token) saveToken(token, remember);
		location.hash = "#/";
	});

	return html`
		<${Shell} title="Inloggen" intro="Log in met je account om verder te gaan.">
			<form class="login__form" onSubmit=${onSubmit}>
				<${EmailField} />
				<${PasswordField} />
				<div class="login__options">
					<${Switch} label="Onthoud mij" name="remember" />
					<a class="login__link" href="#/wachtwoord-vergeten">Wachtwoord vergeten?</a>
				</div>
				<p class="edit__error" role="alert">${error}</p>
				<button class="button login__submit" type="submit" disabled=${busy}>Inloggen</button>
			</form>
		<//>`;
}

export function Forgot() {
	const [sent, setSent] = useState(false);
	const { error, busy, onSubmit } = useSubmit(async (fd) => {
		await post("password-reset", { email: fd.get("email") });
		setSent(true);
	});

	const back = html`<a class="login__link login__back" href="#/inloggen">Terug naar inloggen</a>`;

	return html`
		<${Shell} title="Wachtwoord vergeten" intro="Vul je e-mailadres in en we sturen je een link om een nieuw wachtwoord in te stellen.">
			<form class="login__form" onSubmit=${onSubmit}>
				${sent
					? html`<p class="login__sent" role="status">Als dit e-mailadres bij ons bekend is, ontvang je zo een e-mail met een link om je wachtwoord opnieuw in te stellen.</p>`
					: html`
							<${EmailField} />
							<p class="edit__error" role="alert">${error}</p>
							<button class="button login__submit" type="submit" disabled=${busy}>Verstuur resetlink</button>`}
				${back}
			</form>
		<//>`;
}
