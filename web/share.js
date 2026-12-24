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
