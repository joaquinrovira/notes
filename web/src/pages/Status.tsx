import { Head, Link, router } from "@inertiajs/react";
import { ArrowLeft, RefreshCw } from "lucide-react";
import { useState } from "react";
import { Layout } from "@/layouts/Layout";
import { Badge } from "@/components/ui/badge";
import { Button, buttonVariants } from "@/components/ui/button";
import {
    Card,
    CardContent,
    CardDescription,
    CardFooter,
    CardHeader,
    CardTitle,
} from "@/components/ui/card";
import { cn } from "@/lib/utils";

interface Props {
    status?: number;
    title?: string;
    message?: string;
    requestId?: string;
    homeHref?: string;
}

const TITLES: Record<number, string> = {
    401: "Unauthorized",
    403: "Forbidden",
    404: "Page not found",
    429: "Too many requests",
    500: "Server error",
    503: "Service unavailable",
};

const MESSAGES: Record<number, string> = {
    401: "Sign in to continue.",
    403: "You don't have access to this resource.",
    404: "That route doesn't exist.",
    429: "Wait a moment and try again.",
    500: "Something broke on our end.",
    503: "Temporarily unavailable.",
};

export default function Status({
    status = 500,
    title,
    message,
    requestId,
    homeHref = "/",
}: Props) {
    const [reloading, setReloading] = useState(false);

    const heading = title ?? TITLES[status] ?? "Unknown";
    const copy = message ?? MESSAGES[status] ?? "Unexpected response.";

    function handleRetry() {
        setReloading(true);
        router.reload({
            onFinish: () => setReloading(false),
        });
    }

    return (
        <div className="mx-auto flex min-h-[60vh] max-w-md items-center px-4 py-12">
            <Head title={`${status} · ${heading}`} />
            <Card className="w-full">
                <CardHeader className="space-y-1">
                    <div className="flex items-center justify-between">
                        <span className="font-mono text-2xl font-semibold tabular-nums">
                            {status}
                        </span>
                        <Badge variant={status >= 500 ? "destructive" : "secondary"}>
                            {status >= 500 ? "Server" : "Client"}
                        </Badge>
                    </div>
                    <CardTitle>{heading}</CardTitle>
                    <CardDescription>{copy}</CardDescription>
                </CardHeader>

                <CardContent className="flex flex-wrap gap-2">
                    <Link
                        href={homeHref}
                        className={cn(buttonVariants({ variant: "default" }))}
                    >
                        <ArrowLeft className="mr-1.5 h-4 w-4" aria-hidden="true" />
                        Home
                    </Link>
                    <Button
                        type="button"
                        variant="outline"
                        onClick={handleRetry}
                        disabled={reloading}
                    >
                        <RefreshCw
                            className={cn("mr-1.5 h-4 w-4", reloading && "animate-spin")}
                            aria-hidden="true"
                        />
                        Retry
                    </Button>
                </CardContent>

                {requestId && (
                    <CardFooter className="border-t py-2.5 font-mono text-xs text-muted-foreground">
                        {requestId}
                    </CardFooter>
                )}
            </Card>
        </div>
    );
}