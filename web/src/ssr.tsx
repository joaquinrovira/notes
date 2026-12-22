import { createInertiaApp } from "@inertiajs/react";
import type { Page } from "@inertiajs/core";
import { renderToString } from "react-dom/server";
import { pages } from "virtual:inertia-pages";

export async function renderInertiaPage(payload: string): Promise<string> {
    const page = JSON.parse(payload) as Page;
    const result = await createInertiaApp({
        page,
        render: renderToString,
        resolve: (name) => pages[name],
        setup: ({ App, props }) => <App {...props} />,
    });

    const head = Array.isArray(result?.head) ? result.head : [];
    const body = typeof result?.body === "string" ? result.body : "";

    return JSON.stringify({ head, body });
}

(globalThis as Record<string, unknown>).__inertiaRender = renderInertiaPage;
