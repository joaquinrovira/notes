import { HeaderNavItem } from "@/components/HeaderItem";
import { DefaultMonogram } from "@/components/Monogram";
import { usePage } from "@inertiajs/react";
import * as React from "react";

export interface Props {
    children: React.ReactNode;
}

export function Layout(props: Props) {
    const { url } = usePage();
    // const currentPath = url.split("?")[0];

    return (
        <div className="flex min-h-screen flex-col">
            <a
                href="#main-content"
                className="sr-only focus:not-sr-only focus:fixed focus:top-3 focus:left-3 focus:z-50 focus:bg-background focus:px-3 focus:py-2 focus:text-sm focus:font-medium focus:text-foreground focus:ring-2 focus:ring-primary focus:outline-none"
            >
                Skip to main content
            </a>

            <header className="mx-auto grid w-full max-w-360 grid-cols-[auto_1fr_auto] items-center gap-6">
                <DefaultMonogram href="/d/" />

                {/* Reserved middle slot to match the 2rd grid track. See commented codeblock below. */}
                <div aria-hidden="true" className="hidden sm:block" />
                {/* 
                <nav aria-label="Primary" className="flex items-center justify-center">
                    <ul className="flex items-center gap-6">
                        <li>
                            <HeaderNavItem
                                label="links"
                                href="/d/links"
                                active={
                                    currentPath === "/links" ||
                                    currentPath.startsWith("/links/")
                                }
                            />
                        </li>
                    </ul>
                </nav> 
                */}

                {/* Reserved right-hand slot to match the 3rd grid track */}
                <div aria-hidden="true" className="hidden sm:block" />
            </header>

            <main
                id="main-content"
                tabIndex={-1}
                className="mx-auto w-full max-w-7xl min-w-0 flex-1 px-4 py-6 outline-none sm:px-6"
            >
                {props.children}
            </main>
        </div>
    );
}