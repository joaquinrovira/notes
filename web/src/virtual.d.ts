declare module "virtual:inertia-pages" {
    import type { ComponentType } from "react";
    export const pages: Record<string, ComponentType<any>>;
}