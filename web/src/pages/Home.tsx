import { useEffect, useRef, useState } from "react";
import { Head } from "@inertiajs/react";
import { Lock } from "lucide-react";
import { Badge } from "@/components/ui/badge";

function usePrefersReducedMotion() {
    const [reduced, setReduced] = useState(() =>
        typeof window !== "undefined"
            ? window.matchMedia("(prefers-reduced-motion: reduce)").matches
            : false,
    );

    useEffect(() => {
        const mq = window.matchMedia("(prefers-reduced-motion: reduce)");
        const update = () => setReduced(mq.matches);
        update();
        mq.addEventListener("change", update);
        return () => mq.removeEventListener("change", update);
    }, []);

    return reduced;
}

const NEUTRAL_POINTER = { x: 0, y: 0, px: 50, py: 44 };

export default function Landing() {
    const reducedMotion = usePrefersReducedMotion();
    const stageRef = useRef<HTMLDivElement>(null);
    const [pointer, setPointer] = useState(NEUTRAL_POINTER);

    useEffect(() => {
        if (reducedMotion) {
            setPointer(NEUTRAL_POINTER);
            return;
        }

        const el = stageRef.current;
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
    }, [reducedMotion]);

    return (
        <>
            <Head title="Notes" />

            <style>{`
                @keyframes sealSpin {
                    from { transform: rotate(0deg); }
                    to { transform: rotate(360deg); }
                }
                @keyframes drift {
                    0%, 100% { transform: translateY(0px); }
                    50% { transform: translateY(-7px); }
                }
                @media (prefers-reduced-motion: reduce) {
                    *, *::before, *::after {
                        animation-duration: 0.01ms !important;
                        animation-iteration-count: 1 !important;
                        transition-duration: 0.01ms !important;
                    }
                }
            `}</style>

            <div
                ref={stageRef}
                className="relative flex min-h-dvh flex-col justify-between overflow-hidden bg-background text-foreground selection:bg-primary selection:text-primary-foreground"
            >
                {/* Ruled manuscript grid */}
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-0 opacity-55"
                    style={{
                        backgroundImage: `
                            linear-gradient(to right, color-mix(in oklab, var(--border) 50%, transparent) 1px, transparent 1px),
                            linear-gradient(to bottom, color-mix(in oklab, var(--border) 50%, transparent) 1px, transparent 1px)
                        `,
                        backgroundSize: "40px 40px",
                        maskImage:
                            "radial-gradient(ellipse 80% 75% at 50% 45%, #000 30%, transparent 100%)",
                    }}
                />

                {/* Pointer-reactive ink glow */}
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute inset-0"
                    style={{
                        background: `
                            radial-gradient(540px circle at ${pointer.px}% ${pointer.py}%, color-mix(in oklab, var(--primary) 14%, transparent), transparent 65%),
                            radial-gradient(680px circle at ${100 - pointer.px}% ${100 - pointer.py}%, color-mix(in oklab, var(--foreground) 6%, transparent), transparent 72%)
                        `,
                    }}
                />

                {/* Rotating cipher seal */}
                <div
                    aria-hidden="true"
                    className="pointer-events-none absolute left-1/2 top-1/2 -translate-x-1/2 -translate-y-1/2"
                    style={{
                        transform: reducedMotion
                            ? "translate(-50%, -50%)"
                            : `translate(calc(-50% + ${pointer.x * -12}px), calc(-50% + ${pointer.y * -10}px))`,
                        transition: "transform 220ms ease-out",
                    }}
                >
                    <svg
                        viewBox="0 0 480 480"
                        className="h-104 w-104 text-foreground/8 sm:h-152 sm:w-152"
                        fill="none"
                    >
                        <circle
                            cx="240"
                            cy="240"
                            r="220"
                            stroke="currentColor"
                            strokeWidth="1"
                            strokeDasharray="2 8"
                            style={{
                                transformOrigin: "240px 240px",
                                animation: reducedMotion
                                    ? "none"
                                    : "sealSpin 90s linear infinite",
                            }}
                        />
                        <circle
                            cx="240"
                            cy="240"
                            r="195"
                            stroke="currentColor"
                            strokeWidth="1"
                        />
                        <circle
                            cx="240"
                            cy="240"
                            r="142"
                            stroke="currentColor"
                            strokeWidth="0.75"
                            strokeDasharray="12 10 2 10"
                        />
                        <g
                            style={{
                                transformOrigin: "240px 240px",
                                animation: reducedMotion ? "none" : "sealSpin 48s linear infinite",
                            }}
                        >
                            <circle
                                cx="435"
                                cy="240"
                                r="4"
                                className="fill-primary/70"
                            />
                        </g>
                    </svg>
                </div>

                {/* Top header */}
                <header className="relative z-10 flex items-center justify-between px-6 py-5 font-mono text-[11px] uppercase tracking-[0.22em] text-muted-foreground sm:px-10">
                    <span className="flex items-center gap-2 text-foreground/85">
                        <Lock className="h-3.5 w-3.5 text-primary" />
                        Notes
                    </span>
                    <span>Private</span>
                </header>

                {/* Centerpiece */}
                <main className="relative z-10 mx-auto flex w-full max-w-2xl flex-1 flex-col items-center justify-center px-6 py-12 text-center sm:px-10">
                    <Badge
                        variant="outline"
                        className="mb-7 rounded-full border-border/80 bg-background/75 px-3.5 py-1 font-mono text-[11px] uppercase tracking-[0.2em] text-muted-foreground backdrop-blur-md"
                    >
                        Closed
                    </Badge>

                    <div
                        style={{
                            animation: reducedMotion
                                ? "none"
                                : "drift 8s ease-in-out infinite",
                        }}
                    >
                        <h1 className="text-4xl font-semibold tracking-tight sm:text-6xl sm:leading-[1.06]">
                            Nothing here
                            <span className="block bg-linear-to-r from-foreground via-foreground to-primary/80 bg-clip-text text-transparent">
                                for now.
                            </span>
                        </h1>
                    </div>

                    <p className="mt-5 max-w-md text-sm leading-relaxed text-muted-foreground sm:text-base">
                        A quiet place for sharing notes.
                    </p>
                </main>

                {/* Minimal colophon */}
                <footer className="relative z-10 flex items-center justify-center px-6 py-5 font-mono text-[11px] tracking-[0.18em] text-muted-foreground/75">
                    <span>Invitation only.</span>
                </footer>
            </div>
        </>
    );
}