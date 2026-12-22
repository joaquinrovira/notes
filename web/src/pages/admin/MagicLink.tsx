import { useEffect, useRef, useState, type FormEvent, type KeyboardEvent } from "react";
import { Head, router, useForm } from "@inertiajs/react";
import { AlertCircle, Check, Copy, Info, Link2, Plus, RotateCcw, X } from "lucide-react";
import { Layout } from "@/layouts/Layout";
import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert";
import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card";
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";
import {
    Tooltip,
    TooltipContent,
    TooltipProvider,
    TooltipTrigger,
} from "@/components/ui/tooltip";
import { cn } from "@/lib/utils";

interface Props {
    generatedLink?: string;
}

function normalizePath(raw: string): string {
    return raw
        .trim()
        .replaceAll("\\", "/")
        .replace(/\/{2,}/g, "/");
}

function TimestampLabel({
    htmlFor,
    label,
    hint,
}: {
    htmlFor: string;
    label: string;
    hint: string;
}) {
    return (
        <div className="flex items-center gap-1">
            <Label htmlFor={htmlFor}>{label}</Label>
            <Tooltip>
                <TooltipTrigger
                    type="button"
                    aria-label={`${label} details`}
                    className="inline-flex rounded-sm text-muted-foreground transition-colors hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                >
                    <Info className="h-3.5 w-3.5" aria-hidden="true" />
                </TooltipTrigger>
                <TooltipContent side="top" className="max-w-56 text-xs">
                    {hint}
                </TooltipContent>
            </Tooltip>
        </div>
    );
}

export default function MagicLink({ generatedLink }: Props) {
    const [copied, setCopied] = useState(false);
    const [pathItems, setPathItems] = useState<string[]>([]);
    const [pathDraft, setPathDraft] = useState("");
    const [pathClientError, setPathClientError] = useState<string | null>(null);

    const resetTimerRef = useRef<number | null>(null);
    const pathInputRef = useRef<HTMLInputElement>(null);

    useEffect(() => {
        return () => {
            if (resetTimerRef.current !== null) {
                window.clearTimeout(resetTimerRef.current);
            }
        };
    }, []);

    const form = useForm({
        index: "",
        paths: "",
        nbf: "",
        naf: "",
        exp: "",
    });

    function syncPaths(nextItems: string[]) {
        setPathItems(nextItems);
        form.setData("paths", nextItems.join(","));
    }

    function addPathsFromDraft(raw: string) {
        const tokens = raw
            .split(",")
            .map(normalizePath)
            .filter(Boolean);

        if (tokens.length === 0) return;

        const invalid = tokens.find((p) => p.split("/").includes(".."));
        if (invalid) {
            setPathClientError(`Invalid path segment in "${invalid}".`);
            return;
        }

        setPathClientError(null);
        form.clearErrors("paths");

        const merged = Array.from(new Set([...pathItems, ...tokens]));
        syncPaths(merged);
        setPathDraft("");
    }

    function removePathAt(index: number) {
        const next = pathItems.filter((_, i) => i !== index);
        syncPaths(next);
        pathInputRef.current?.focus();
    }

    function handlePathKeyDown(e: KeyboardEvent<HTMLInputElement>) {
        if (e.key === "Enter" || e.key === ",") {
            e.preventDefault();
            addPathsFromDraft(pathDraft);
        } else if (e.key === "Backspace" && pathDraft === "" && pathItems.length > 0) {
            e.preventDefault();
            removePathAt(pathItems.length - 1);
        }
    }

    function markCopied() {
        setCopied(true);
        if (resetTimerRef.current !== null) {
            window.clearTimeout(resetTimerRef.current);
        }
        resetTimerRef.current = window.setTimeout(() => {
            setCopied(false);
        }, 2000);
    }

    function handleSubmit(e: FormEvent<HTMLFormElement>) {
        e.preventDefault();
        setCopied(false);

        let serializedPaths = pathItems.join(",");
        const pendingTokens = pathDraft
            .split(",")
            .map(normalizePath)
            .filter(Boolean);

        if (pendingTokens.length > 0) {
            const invalid = pendingTokens.find((p) => p.split("/").includes(".."));
            if (invalid) {
                setPathClientError(`Invalid path segment in "${invalid}".`);
                return;
            }
            const merged = Array.from(new Set([...pathItems, ...pendingTokens]));
            setPathItems(merged);
            setPathDraft("");
            serializedPaths = merged.join(",");
        }

        form.transform((data) => ({
            ...data,
            paths: serializedPaths,
        }));

        form.post(window.location.pathname, {
            preserveScroll: true,
            onFinish: () => {
                form.transform((data) => data);
            },
        });
    }

    async function handleCopy() {
        if (!generatedLink || typeof window === "undefined") return;
        const absoluteUrl = new URL(generatedLink, window.location.origin).toString();

        try {
            await navigator.clipboard.writeText(absoluteUrl);
            markCopied();
            return;
        } catch {
            // Fallback for non-HTTPS or restricted clipboard contexts
        }

        const textarea = document.createElement("textarea");
        textarea.value = absoluteUrl;
        textarea.setAttribute("readonly", "");
        textarea.style.position = "fixed";
        textarea.style.opacity = "0";
        document.body.appendChild(textarea);
        textarea.select();

        let ok = false;
        try {
            ok = document.execCommand("copy");
        } finally {
            document.body.removeChild(textarea);
        }

        if (ok) {
            markCopied();
        }
    }

    function handleReset() {
        setCopied(false);
        setPathItems([]);
        setPathDraft("");
        setPathClientError(null);
        if (resetTimerRef.current !== null) {
            window.clearTimeout(resetTimerRef.current);
        }
        form.reset();
        form.clearErrors();
        router.get(
            window.location.pathname,
            {},
            {
                preserveState: false,
                preserveScroll: true,
                replace: true,
            },
        );
    }

    const pathsError = pathClientError ?? form.errors.paths;
    const serverErrorList = Object.entries(form.errors);

    return (
        <Layout>
            <Head title="Generate Magic Link" />

            <TooltipProvider>
                <div className="mx-auto max-w-xl space-y-6">
                    {generatedLink ? (
                        <Card>
                            <CardHeader>
                                <CardTitle className="flex items-center gap-2">
                                    <Link2 className="h-5 w-5" />
                                    Link Generated
                                </CardTitle>
                                <CardDescription>
                                    Share this magic login URL with the recipient. It grants access until expiry.
                                </CardDescription>
                            </CardHeader>
                            <CardContent className="space-y-4">
                                <div className="space-y-1.5">
                                    <Label htmlFor="generated-link" className="sr-only">
                                        Generated magic link
                                    </Label>
                                    <Input
                                        id="generated-link"
                                        readOnly
                                        autoComplete="off"
                                        spellCheck={false}
                                        value={generatedLink}
                                        className="font-mono text-xs"
                                        onFocus={(e) => e.currentTarget.select()}
                                    />
                                </div>

                                <div className="flex flex-wrap gap-2">
                                    <Button type="button" onClick={handleCopy}>
                                        {copied ? (
                                            <>
                                                <Check className="mr-1.5 h-4 w-4" />
                                                Copied
                                            </>
                                        ) : (
                                            <>
                                                <Copy className="mr-1.5 h-4 w-4" />
                                                Copy Link
                                            </>
                                        )}
                                    </Button>

                                    <a
                                        href={generatedLink}
                                        className={cn(buttonVariants({ variant: "outline" }))}
                                    >
                                        Open Link
                                    </a>

                                    <Button
                                        type="button"
                                        variant="ghost"
                                        onClick={handleReset}
                                    >
                                        <RotateCcw className="mr-1.5 h-4 w-4" />
                                        Generate Another
                                    </Button>
                                </div>
                            </CardContent>
                        </Card>
                    ) : (
                        <Card>
                            <CardHeader>
                                <CardTitle>Generate Magic Link</CardTitle>
                                <CardDescription>
                                    Configure optional path prefixes and validity timestamps.
                                </CardDescription>
                            </CardHeader>
                            <CardContent>
                                <form onSubmit={handleSubmit} className="space-y-4">
                                    {serverErrorList.length > 0 && (
                                        <Alert variant="destructive">
                                            <AlertCircle className="h-4 w-4" />
                                            <AlertTitle>Could not generate link</AlertTitle>
                                            <AlertDescription>
                                                <ul className="list-disc pl-4">
                                                    {serverErrorList.map(([field, message]) => (
                                                        <li key={field}>{message}</li>
                                                    ))}
                                                </ul>
                                            </AlertDescription>
                                        </Alert>
                                    )}

                                    <div className="space-y-1.5">
                                        <Label htmlFor="index">Home Site</Label>
                                        <Input
                                            id="index"
                                            name="index"
                                            type="text"
                                            placeholder="/some/post"
                                            value={form.data.index}
                                            aria-invalid={Boolean(form.errors.index)}
                                            aria-describedby={form.errors.index ? "index-error" : undefined}
                                            onChange={(e) => form.setData("index", e.target.value)}
                                        />
                                        {form.errors.index && (
                                            <p id="index-error" role="alert" className="text-sm text-destructive">
                                                {form.errors.index}
                                            </p>
                                        )}
                                    </div>

                                    <div className="space-y-1.5">
                                        <Label htmlFor="paths">
                                            Allowed Paths{" "}
                                            <span className="font-normal text-muted-foreground">
                                                (optional, sent as comma-separated list)
                                            </span>
                                        </Label>

                                        <div className="flex items-center gap-2">
                                            <Input
                                                ref={pathInputRef}
                                                id="paths"
                                                type="text"
                                                placeholder="/some/path/*"
                                                value={pathDraft}
                                                aria-invalid={Boolean(pathsError)}
                                                aria-describedby={pathsError ? "paths-error" : "paths-hint"}
                                                onKeyDown={handlePathKeyDown}
                                                onChange={(e) => {
                                                    setPathDraft(e.target.value);
                                                    if (pathClientError) setPathClientError(null);
                                                }}
                                            />
                                            <Button
                                                type="button"
                                                variant="outline"
                                                size="icon"
                                                aria-label="Add allowed path"
                                                onClick={() => addPathsFromDraft(pathDraft)}
                                            >
                                                <Plus className="h-4 w-4" aria-hidden="true" />
                                            </Button>
                                        </div>

                                        <input type="hidden" name="paths" value={form.data.paths} />

                                        {pathItems.length > 0 && (
                                            <ul
                                                aria-label="Added allowed paths"
                                                className="flex flex-wrap gap-1.5 pt-1"
                                            >
                                                {pathItems.map((path, idx) => (
                                                    <li key={path}>
                                                        <Badge
                                                            variant="secondary"
                                                            className="gap-1 py-1 pr-1 pl-2 font-mono text-xs font-normal"
                                                        >
                                                            <span>{path}</span>
                                                            <button
                                                                type="button"
                                                                aria-label={`Remove ${path}`}
                                                                onClick={() => removePathAt(idx)}
                                                                className="rounded-sm p-0.5 text-muted-foreground transition-colors hover:bg-foreground/10 hover:text-foreground focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                                                            >
                                                                <X className="h-3 w-3" aria-hidden="true" />
                                                            </button>
                                                        </Badge>
                                                    </li>
                                                ))}
                                            </ul>
                                        )}

                                        <p id="paths-hint" className="text-xs text-muted-foreground">
                                            Click <span className="font-medium">+</span> or press Enter to append.
                                        </p>

                                        {pathsError && (
                                            <p id="paths-error" role="alert" className="text-sm text-destructive">
                                                {pathsError}
                                            </p>
                                        )}
                                    </div>

                                    <div className="grid gap-4 sm:grid-cols-3">
                                        <div className="space-y-1.5">
                                            <TimestampLabel
                                                htmlFor="nbf"
                                                label="Not Before"
                                                hint="Earliest time the magic link becomes valid."
                                            />
                                            <Input
                                                id="nbf"
                                                name="nbf"
                                                type="datetime-local"
                                                value={form.data.nbf}
                                                aria-invalid={Boolean(form.errors.nbf)}
                                                aria-describedby={form.errors.nbf ? "nbf-error" : undefined}
                                                onChange={(e) => form.setData("nbf", e.target.value)}
                                            />
                                            {form.errors.nbf && (
                                                <p id="nbf-error" role="alert" className="text-sm text-destructive">
                                                    {form.errors.nbf}
                                                </p>
                                            )}
                                        </div>

                                        <div className="space-y-1.5">
                                            <TimestampLabel
                                                htmlFor="naf"
                                                label="Expires"
                                                hint="Latest time the link can be redeemed (not-after)."
                                            />
                                            <Input
                                                id="naf"
                                                name="naf"
                                                type="datetime-local"
                                                value={form.data.naf}
                                                aria-invalid={Boolean(form.errors.naf)}
                                                aria-describedby={form.errors.naf ? "naf-error" : undefined}
                                                onChange={(e) => form.setData("naf", e.target.value)}
                                            />
                                            {form.errors.naf && (
                                                <p id="naf-error" role="alert" className="text-sm text-destructive">
                                                    {form.errors.naf}
                                                </p>
                                            )}
                                        </div>

                                        <div className="space-y-1.5">
                                            <TimestampLabel
                                                htmlFor="exp"
                                                label="Logout"
                                                hint="When an active session created by this link expires."
                                            />
                                            <Input
                                                id="exp"
                                                name="exp"
                                                type="datetime-local"
                                                value={form.data.exp}
                                                aria-invalid={Boolean(form.errors.exp)}
                                                aria-describedby={form.errors.exp ? "exp-error" : undefined}
                                                onChange={(e) => form.setData("exp", e.target.value)}
                                            />
                                            {form.errors.exp && (
                                                <p id="exp-error" role="alert" className="text-sm text-destructive">
                                                    {form.errors.exp}
                                                </p>
                                            )}
                                        </div>
                                    </div>

                                    <Button type="submit" disabled={form.processing}>
                                        {form.processing ? "Generating..." : "Generate Link"}
                                    </Button>
                                </form>
                            </CardContent>
                        </Card>
                    )}
                </div>
            </TooltipProvider>
        </Layout>
    );
}