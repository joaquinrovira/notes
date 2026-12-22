import { createInertiaApp } from "@inertiajs/react";
import { hydrateRoot } from "react-dom/client";
import { pages } from "virtual:inertia-pages";
import { initThemeSync } from "./lib/theme";

initThemeSync();
createInertiaApp({
    resolve: (name) => {
        const page = pages[name];
        if (!page) {
            throw new Error(`Unknown Inertia page: ${name}`);
        }
        return page;
    },
    setup({ el, App, props }) {
        hydrateRoot(el, <App {...props} />);
    },
});