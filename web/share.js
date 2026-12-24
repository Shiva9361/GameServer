// share.js

// the clipboard api is only there on https and localhost, the old way also works on a plain address at home
export async function copyText(text) {
    try {
        await navigator.clipboard.writeText(text);

        return true;
    } catch {
        const field = document.createElement("textarea");

        field.value = text;
        field.readOnly = true;
        field.style.cssText = "position: fixed; top: 0; opacity: 0; font-size: 16px";

        document.body.append(field);

        field.select();

        const copied = document.execCommand("copy");

        field.remove();

        return copied;
    }
}

export const roomLink = (code) => `${location.origin}${location.pathname}?room=${code}`;

// the room of a link like that, null for anything that cannot be a room code
export function linkedRoom() {
    const code = new URLSearchParams(location.search).get("room")?.trim().toUpperCase();

    return /^[A-Z0-9]{6}$/.test(code ?? "") ? code : null;
}

// browsers only have this on https
export const canShare = () => Boolean(navigator.share);

// opens the share menu of the phone, false when that did not work. Closing the menu again is fine
export async function shareLink(title, text, url) {
    try {
        await navigator.share({ title, text, url });

        return true;
    } catch (err) {
        return err.name === "AbortError";
    }
}
