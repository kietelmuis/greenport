import { html, useRef, useState } from "../preact.js";
import { saveToken, sendJson } from "../shared/data.js";
import { Icon, Switch } from "../shared/ui.js";

const post = (path, body) =>
    sendJson("POST", path, body, {
        401: "Onjuist e-mailadres of wachtwoord.",
        404: "Inloggen is op deze server nog niet ingesteld.",
        405: "Inloggen is op deze server nog niet ingesteld.",
    });

/** Runs `action` on form submit and tracks its error and busy state. */
function useSubmit(action) {
    const [error, setError] = useState("");
    const [isSubmitting, setIsSubmitting] = useState(false);
    const onSubmit = async (event) => {
        event.preventDefault();
        setError("");
        const formData = new FormData(event.currentTarget);
        setIsSubmitting(true);

        try {
            await action(formData);
        } catch (error) {
            setError(error.message);
        } finally {
            setIsSubmitting(false);
        }
    };

    return { error, isSubmitting, onSubmit };
}

/** Shared frame of the login and forgot-password pages. */
const LoginLayout = ({ title, intro, children }) => html`
	<div class="login">
		<div class="login__card">
			<header class="login__head header__caption"><h1>${title}</h1><p>${intro}</p></header>
			${children}
		</div>
		<a class="login__home" href="#/">Terug naar alle activiteiten</a>
	</div>`;

const EmailField = () => html`
	<label class="form__field">E-mailadres<input name="email" type="email" required autocomplete="email" autofocus /></label>`;

/** Password input with a show/hide button. */
function PasswordField() {
    const [isVisible, setIsVisible] = useState(false);
    const input = useRef();
    const toggle = () => {
        setIsVisible(!isVisible);
        input.current.focus();
    };

    return html`
		<div class="form__field">
			<label for="login-password">Wachtwoord</label>
			<div class="login__password">
				<input ref=${input} id="login-password" name="password" type=${isVisible ? "text" : "password"} required autocomplete="current-password" />
				<button type="button" class="login__reveal" aria-label=${isVisible ? "Wachtwoord verbergen" : "Wachtwoord tonen"} aria-pressed=${String(isVisible)} onClick=${toggle}>
					<${Icon} className="login__eye" name=${isVisible ? "eyeOff" : "eye"} />
				</button>
			</div>
		</div>`;
}

/** Login page. */
export function Signin() {
    const { error, isSubmitting, onSubmit } = useSubmit(async (formData) => {
        const remember = formData.has("remember");
        const { token } = await post("login", {
            email: formData.get("email"),
            password: formData.get("password"),
            remember,
        });

        if (token) saveToken(token, remember);
        location.hash = "#/";
    });

    return html`
		<${LoginLayout} title="Inloggen" intro="Log in met je account om verder te gaan.">
			<form class="login__form" onSubmit=${onSubmit}>
				<${EmailField} />
				<${PasswordField} />
				<div class="login__options">
					<${Switch} label="Onthoud mij" name="remember" />
					<a class="login__link" href="#/wachtwoord-vergeten">Wachtwoord vergeten?</a>
				</div>
				<p class="edit__error" role="alert">${error}</p>
				<button class="button login__submit" type="submit" disabled=${isSubmitting}>Inloggen</button>
			</form>
		<//>`;
}

/** Page for requesting a password reset link. */
export function Forgot() {
    const [sent, setSent] = useState(false);
    const { error, isSubmitting, onSubmit } = useSubmit(async (formData) => {
        await post("password-reset", { email: formData.get("email") });
        setSent(true);
    });

    const backLink = html`<a class="login__link login__back" href="#/inloggen">Terug naar inloggen</a>`;

    return html`
		<${LoginLayout} title="Wachtwoord vergeten" intro="Vul je e-mailadres in en we sturen je een link om een nieuw wachtwoord in te stellen.">
			<form class="login__form" onSubmit=${onSubmit}>
				${
                    sent
                        ? html`<p class="login__sent" role="status">Als dit e-mailadres bij ons bekend is, ontvang je zo een e-mail met een link om je wachtwoord opnieuw in te stellen.</p>`
                        : html`
							<${EmailField} />
							<p class="edit__error" role="alert">${error}</p>
							<button class="button login__submit" type="submit" disabled=${isSubmitting}>Verstuur resetlink</button>`
                }
				${backLink}
			</form>
		<//>`;
}
