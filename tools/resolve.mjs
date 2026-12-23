// The server puts web/ at the root, so games/x/web/game.js finds ../../../dom.js in the browser but not on disk.
// Importing this file first lets node find it too.

import { registerHooks } from "node:module";

const root = new URL("..", import.meta.url).href;

registerHooks({
    resolve(specifier, context, next) {
        if (specifier.startsWith("../../../") && context.parentURL?.startsWith(`${root}games/`)) {
            return next(`${root}web/${specifier.slice(9)}`, context);
        }

        return next(specifier, context);
    },
});
