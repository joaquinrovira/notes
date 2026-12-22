import { useEffect, useRef, useState } from "react";
import { Head, Link, usePage } from "@inertiajs/react";
import {
    ArrowLeft,
    Check,
    Copy,
    Home,
    Radio,
    Sparkles,
    Terminal,
} from "lucide-react";
import { Badge } from "@/components/ui/badge";
import { Button } from "@/components/ui/button";

interface PageProps {
    url?: string;
    [key: string]: unknown;
}

const NEUTRAL_POINTER = { x: 0, y: 0, px: 50, py: 45 };

export default function NotFound() {
    const page = usePage<PageProps>();
    const containerRef = useRef<HTMLDivElement>(null);
    const [copied, setCopied] = useState(false);
    const [pointer, setPointer] = useState(NEUTRAL_POINTER);
    const [prefersReducedMotion, setPrefersReducedMotion] = useState(() =>
        typeof window !== "undefined"
            ? window.matchMedia("(prefers-reduced-motion: reduce)").matches
            : false,
    );

    const attemptedPath =
        page.url ??
        (typeof window !== "undefined"
            ? `${window.location.pathname}${window.location.search}`
            : "/unknown");

    useEffect(() => {
        const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
        const update = () => setPrefersReducedMotion(mq.matches);
        update();
        mq.addEventListener("change", update);
        return () => mq.removeEventListener("change", update);
    }, []);

    useEffect(() => {
        if (prefersReducedMotion) {
            setPointer(NEUTRAL_POINTER);
            return;
        }

        const el = containerRef.current;
        if (!el) return;

        function onMove(e: PointerEvent) {
            if (e.pointerType !== "mouse") return;
            const rect = el!.getBoundingClientRect();
            const px = ((e.clientX - rect.left) / rect.width) * 100;
            const py = ((e.clientY - rect.top) / rect.height) * 100;
            const x = ((e.clientX - rect.left) / rect.width - 0.5) * 2;
            const y = ((e.clientY - rect.top) / rect.height - 0.5) * 2;
            setPointer({ x, y, px, py });
        }

        el.addEventListener("pointermove", onMove, { passive: true });
        return () => el.removeEventListener("pointermove", onMove);
    }, [prefersReducedMotion]);

    async function handleCopyPath() {
        try {
            await navigator.clipboard.writeText(attemptedPath);
            setCopied(true);
            window.setTimeout(() => setCopied(false), 1600);
        } catch {
            // Clipboard access can be denied in non-secure contexts.
        }
    }

    function handleBack() {
        if (typeof window !== "undefined" && window.history.length > 1) {
            window.history.back();
            return;
        }
        window.location.assign("/");
    }

    const azimuth =
        ((Math.atan2(pointer.y, pointer.x) * 180) / Math.PI + 360) % 360;
    const distance = Math.min(
        100,
        Math.round(Math.hypot(pointer.x, pointer.y) * 70),
    );

    return (
        <>
            <Head title="404 — Off the Chart" />

            <style>{`
                @media (prefers-reduced-motion: reduce) {
                    *, *::before, *::after {
                        animation-duration: 0.01ms !important;
                        animation-iteration-count: 1 !important;
                        transition-duration: 0.01ms !important;
                        scroll-behavior: auto !important;
                    }
                }
                @keyframes spinSlow {
                    from { transform: rotate(0deg); }
                    to { transform: rotate(360deg); }
                }
                @keyframes spinReverse {
                    from { transform: rotate(360deg); }
                    to { transform: rotate(0deg); }
                }
                @keyframes scanline {
                    0% { transform: translateY(-100%); }
                    100% { transform: translateY(100vh); }
                }
                @keyframes marquee {
                    0% { transform: translateX(0%); }
                    100% { transform: translateX(-50%); }
                }
                @keyframes floatSoft {
                    0%, 100% { transform: translateY(0px); }
                    50% { transform: translateY(-10px); }
                }
                @keyframes pulseRing {
                    0%, 100% { opacity: 0.35; transform: scale(1); }
                    50% { opacity: 0.7; transform: scale(1.03); }
                }
            `}</style>

            <div
                ref={containerRef}
                className="relative flex min-h-dvh flex-col justify-between overflow-hidden bg-background text-foreground selection:bg-primary selection:text-primary-foreground"
            >
                {/* Perspective dot-grid + subtle grain */}
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-0 opacity-70"
                    style={{
                        backgroundImage: `radial-gradient(color-mix(in oklab, var(--foreground) 16%, transparent) 1px, transparent 1px)`,
                        backgroundSize: "26px 26px",
                        maskImage:
                            "radial-gradient(ellipse 85% 75% at 50% 48%, #000 30%, transparent 100%)",
                    }}
                />

                {/* Dual ambient spotlight orbs */}
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-0"
                    style={{
                        background: `
                            radial-gradient(560px circle at ${pointer.px}% ${pointer.py}%, color-mix(in oklab, var(--primary) 18%, transparent), transparent 65%),
                            radial-gradient(720px circle at ${100 - pointer.px}% ${100 - pointer.py}%, color-mix(in oklab, var(--foreground) 7%, transparent), transparent 70%)
                        `,
                    }}
                />

                {/* Slow horizontal CRT-ish sweep */}
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-x-0 h-32 opacity-[0.07]"
                    style={{
                        background:
                            "linear-gradient(to bottom, transparent, var(--foreground), transparent)",
                        animation: prefersReducedMotion
                            ? "none"
                            : "scanline 9s linear infinite",
                    }}
                />

                {/* Rotating astronomical reticle behind the 404 */}
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute left-1/2 top-1/2 -translate-x-1/2 -translate-y-1/2"
                    style={{
                        transform: prefersReducedMotion
                            ? "translate(-50%, -50%)"
                            : `translate(calc(-50% + ${pointer.x * -14}px), calc(-50% + ${pointer.y * -14}px))`,
                        transition: "transform 180ms ease-out",
                    }}
                >
                    <svg
                        viewBox="0 0 640 640"
                        className="h-136 w-136 text-foreground/9 sm:h-184 sm:w-184"
                        fill="none"
                    >
                        <circle
                            cx="320"
                            cy="320"
                            r="290"
                            stroke="currentColor"
                            strokeWidth="1"
                            strokeDasharray="4 10"
                            style={{
                                transformOrigin: "320px 320px",
                                animation: prefersReducedMotion
                                    ? "none"
                                    : "spinSlow 55s linear infinite",
                            }}
                        />
                        <circle
                            cx="320"
                            cy="320"
                            r="235"
                            stroke="currentColor"
                            strokeWidth="1"
                            style={{
                                transformOrigin: "320px 320px",
                                animation: prefersReducedMotion
                                    ? "none"
                                    : "pulseRing 6s ease-in-out infinite",
                            }}
                        />
                        <circle
                            cx="320"
                            cy="320"
                            r="175"
                            stroke="currentColor"
                            strokeWidth="1"
                            strokeDasharray="18 14 2 14"
                            style={{
                                transformOrigin: "320px 320px",
                                animation: prefersReducedMotion
                                    ? "none"
                                    : "spinReverse 38s linear infinite",
                            }}
                        />
                        <line
                            x1="320"
                            y1="10"
                            x2="320"
                            y2="630"
                            stroke="currentColor"
                            strokeWidth="0.75"
                            strokeDasharray="3 9"
                        />
                        <line
                            x1="10"
                            y1="320"
                            x2="630"
                            y2="320"
                            stroke="currentColor"
                            strokeWidth="0.75"
                            strokeDasharray="3 9"
                        />
                        <g
                            style={{
                                transformOrigin: "320px 320px",
                                animation: prefersReducedMotion
                                    ? "none"
                                    : "spinSlow 21.6s linear infinite",
                            }}
                        >
                            <circle
                                cx="555"
                                cy="320"
                                r="4"
                                className="fill-primary/70"
                            />
                        </g>
                    </svg>
                </div>

                {/* Top telemetry strip */}
                <header className="relative z-10 flex items-center justify-between gap-4 border-b border-border/50 bg-background/40 px-5 py-3.5 font-mono text-[11px] uppercase tracking-[0.2em] text-muted-foreground backdrop-blur-md sm:px-8">
                    <div className="flex items-center gap-2.5">
                        <Radio
                            className={`h-3.5 w-3.5 text-primary ${prefersReducedMotion ? "" : "animate-pulse"}`}
                        />
                        <span>Signal Lost · HTTP 404</span>
                    </div>
                    <div className="hidden items-center gap-5 sm:flex">
                        <span>AZ {azimuth.toFixed(0).padStart(3, "0")}°</span>
                        <span>DIST {distance.toString().padStart(3, "0")}</span>
                        <span className="text-foreground/70">NULL_SECTOR</span>
                    </div>
                </header>

                {/* Center stage */}
                <main className="relative z-10 mx-auto flex w-full max-w-4xl flex-1 flex-col items-center justify-center px-5 py-12 text-center sm:px-8">
                    <Badge
                        variant="outline"
                        className="mb-6 gap-2 rounded-full border-border/80 bg-background/70 px-3.5 py-1 font-mono text-[11px] uppercase tracking-[0.2em] text-muted-foreground backdrop-blur-md"
                    >
                        <Sparkles className="h-3 w-3 text-primary" />
                        Edge of the map
                    </Badge>

                    {/* Oversized layered 404 */}
                    <div
                        className="relative select-none"
                        style={{
                            transform: prefersReducedMotion
                                ? "none"
                                : `translate(${pointer.x * 10}px, ${pointer.y * 8}px)`,
                            transition: "transform 160ms ease-out",
                            animation: prefersReducedMotion
                                ? "none"
                                : "floatSoft 7s ease-in-out infinite",
                        }}
                    >
                        <span
                            aria-hidden="true"
                            className="absolute inset-0 font-mono text-[7.5rem] font-black leading-none tracking-[-0.08em] text-primary/25 blur-[1px] sm:text-[12.5rem]"
                            style={{ transform: "translate(-5px, 3px)" }}
                        >
                            404
                        </span>
                        <span
                            aria-hidden="true"
                            className="absolute inset-0 font-mono text-[7.5rem] font-black leading-none tracking-[-0.08em] text-foreground/15 sm:text-[12.5rem]"
                            style={{ transform: "translate(5px, -3px)" }}
                        >
                            404
                        </span>
                        <h1 className="relative font-mono text-[7.5rem] font-black leading-none tracking-[-0.08em] text-foreground sm:text-[12.5rem]">
                            404
                        </h1>
                    </div>

                    <div className="mt-4 max-w-lg space-y-3">
                        <p className="text-xl font-medium tracking-tight sm:text-2xl">
                            You slipped between two routes.
                        </p>
                        <p className="text-sm leading-relaxed text-muted-foreground sm:text-base">
                            No document, no redirect, just static and open sky.
                            <br />
                            Double check the address below or jump back to solid
                            ground.
                        </p>
                    </div>

                    {/* Glassy route bar */}
                    <div className="mt-8 flex w-full max-w-xl items-center justify-between gap-3 rounded-2xl border border-border/70 bg-card/70 px-4 py-3 shadow-sm backdrop-blur-xl">
                        <div className="flex min-w-0 items-center gap-2.5 font-mono text-xs sm:text-sm">
                            <Terminal className="h-4 w-4 shrink-0 text-primary" />
                            <span className="truncate text-foreground/90">
                                {attemptedPath}
                            </span>
                        </div>
                        <Button
                            type="button"
                            variant="ghost"
                            size="sm"
                            onClick={handleCopyPath}
                            className="h-7 shrink-0 gap-1.5 rounded-lg px-2.5 font-mono text-xs text-muted-foreground hover:text-foreground"
                        >
                            {copied ? (
                                <>
                                    <Check className="h-3.5 w-3.5 text-primary" />
                                    Copied
                                </>
                            ) : (
                                <>
                                    <Copy className="h-3.5 w-3.5" />
                                    Copy
                                </>
                            )}
                        </Button>
                    </div>

                    {/* Actions (Base UI render prop) */}
                    <div className="mt-8 flex flex-wrap items-center justify-center gap-3">
                        <Button
                            size="lg"
                            render={<Link href="/" />}
                            className="gap-2 rounded-full px-6"
                        >
                            <Home className="h-4 w-4" />
                            Back to home
                        </Button>
                        <Button
                            type="button"
                            size="lg"
                            variant="outline"
                            onClick={handleBack}
                            className="gap-2 rounded-full bg-background/60 px-6 backdrop-blur-md"
                        >
                            <ArrowLeft className="h-4 w-4" />
                            Previous page
                        </Button>
                    </div>
                </main>

                {/* Bottom marquee ticker */}
                <footer className="relative z-10 overflow-hidden border-t border-border/50 bg-background/40 py-2.5 font-mono text-[11px] uppercase tracking-[0.24em] text-muted-foreground/75 backdrop-blur-md">
                    <div
                        className="flex w-max whitespace-nowrap"
                        style={{
                            animation: prefersReducedMotion
                                ? "none"
                                : "marquee 28s linear infinite",
                        }}
                    >
                        {Array.from({ length: 8 }).map((_, i) => (
                            <span key={i} className="mx-6">
                                404 · Uncharted Coordinate · Route Not Found ·
                                Keep Exploring
                            </span>
                        ))}
                    </div>
                </footer>
            </div>
        </>
    );
}