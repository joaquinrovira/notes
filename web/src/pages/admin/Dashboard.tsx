import { Head, Link } from "@inertiajs/react";
import { ArrowRight, FolderTree, Link2 } from "lucide-react";
import { Layout } from "@/layouts/Layout";
import {
    Card,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card";

export default function AdminDashboard() {
    return (
        <Layout>
            <Head title="Admin" />

            <div className="mx-auto max-w-2xl space-y-6">
                <div className="space-y-1">
                    <h1 className="text-2xl font-semibold tracking-tight">
                        Dashboard
                    </h1>
                    <p className="text-sm text-muted-foreground">
                        Manage site tools and access.
                    </p>
                </div>

                <div className="grid gap-4 sm:grid-cols-2">
                    <Link
                        href="/d/links"
                        className="group block rounded-xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                    >
                        <Card className="h-full transition-colors group-hover:border-foreground/25 group-hover:bg-muted/30">
                            <CardHeader className="space-y-2">
                                <div className="flex items-center justify-between">
                                    <Link2
                                        className="h-4 w-4 text-muted-foreground"
                                        aria-hidden="true"
                                    />
                                    <ArrowRight
                                        className="h-4 w-4 text-muted-foreground transition-transform group-hover:translate-x-0.5"
                                        aria-hidden="true"
                                    />
                                </div>
                                <CardTitle className="text-base">
                                    Magic Links
                                </CardTitle>
                                <CardDescription>
                                    Generate and configure access links.
                                </CardDescription>
                            </CardHeader>
                        </Card>
                    </Link>

                    <Link
                        href="/d/files"
                        className="group block rounded-xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
                    >
                        <Card className="h-full transition-colors group-hover:border-foreground/25 group-hover:bg-muted/30">
                            <CardHeader className="space-y-2">
                                <div className="flex items-center justify-between">
                                    <FolderTree
                                        className="h-4 w-4 text-muted-foreground"
                                        aria-hidden="true"
                                    />
                                    <ArrowRight
                                        className="h-4 w-4 text-muted-foreground transition-transform group-hover:translate-x-0.5"
                                        aria-hidden="true"
                                    />
                                </div>
                                <CardTitle className="text-base">
                                    File Tree
                                </CardTitle>
                                <CardDescription>
                                    Browse the cached filesystem hierarchy.
                                </CardDescription>
                            </CardHeader>
                        </Card>
                    </Link>
                </div>
            </div>
        </Layout>
    );
}