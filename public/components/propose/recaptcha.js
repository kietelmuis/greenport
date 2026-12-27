let recaptchaLoad;

/** Loads Google's reCAPTCHA v3 script once. */
export function loadRecaptcha(siteKey) {
    recaptchaLoad ??= new Promise((resolve, reject) => {
        const script = document.createElement("script");
        script.src = `https://www.google.com/recaptcha/api.js?render=${encodeURIComponent(siteKey)}`;
        script.onload = () => window.grecaptcha.ready(resolve);
        script.onerror = () => {
            recaptchaLoad = null;
            script.remove();
            reject(new Error("De robotcontrole kon niet laden. Staat een blokkeerder aan?"));
        };
        document.head.append(script);
    });

    return recaptchaLoad;
}

/** The token the server checks; nothing without reCAPTCHA keys. */
export async function robotProof(siteKey) {
    if (!siteKey) return {};

    await loadRecaptcha(siteKey);

    return { recaptcha: await window.grecaptcha.execute(siteKey, { action: "voorstel" }) };
}
