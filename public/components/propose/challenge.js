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

/** Solves the server's proof of work, which keeps simple spam scripts out. */
export async function solveChallenge() {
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
