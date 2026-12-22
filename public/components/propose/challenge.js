import { fetchJson } from "../shared/data.js";

const BATCH = 256;

const zeroBits = (bytes) => {
    let total = 0;

    for (const byte of bytes) {
        total += Math.clz32(byte) - 24;
        if (byte) break;
    }

    return total;
};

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

/** What the server needs to see that no robot is sending. */
export async function robotProof(siteKey) {
    if (!siteKey) return solveChallenge();

    await loadRecaptcha(siteKey);

    return { recaptcha: await window.grecaptcha.execute(siteKey, { action: "voorstel" }) };
}

/** Solves the server's proof of work, which keeps simple spam scripts out. */
async function solveChallenge() {
    // Browsers only hash on https and localhost.
    if (!crypto.subtle) throw new Error("Versturen kan alleen via een beveiligde verbinding (https).");

    const { challenge, bits } = await fetchJson("proposals/challenge");
    const encoder = new TextEncoder();

    for (let start = 0; ; start += BATCH) {
        const hashes = await Promise.all(
            Array.from({ length: BATCH }, (_, index) =>
                crypto.subtle.digest("SHA-256", encoder.encode(`${challenge}:${start + index}`)),
            ),
        );
        const found = hashes.findIndex((hash) => zeroBits(new Uint8Array(hash)) >= bits);

        if (found >= 0) return { challenge, nonce: String(start + found) };
    }
}
