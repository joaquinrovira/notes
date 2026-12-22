import { useState } from "react";
import { Head, router } from "@inertiajs/react";
import {
    ChevronDown,
    ChevronRight,
    File,
    Folder,
    FolderOpen,
    RefreshCw,
} from "lucide-react";
import { Layout } from "@/layouts/Layout";
import { Alert, AlertDescription } from "@/components/ui/alert";
import { Button } from "@/components/ui/button";
import {
    Card,
    CardContent,
    CardDescription,
    CardHeader,
    CardTitle,
} from "@/components/ui/card";

export interface FileNode {
    name: string;
    path: string;
    isDir: boolean;
    size?: number;
    modTime: string;
    children?: FileNode[];
}

interface Props {
    root?: FileNode;
    updatedAt?: string;
    nextEval?: string;
    error?: string;
}

function formatBytes(bytes?: number) {
    if (!bytes) return "0 B";
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

function TreeRow({ node, depth }: { node: FileNode; depth: number }) {
    const [open, setOpen] = useState(depth < 1);

    if (node.isDir) {
        return (
            <div>
                <button
                    type="button"
                    onClick={() => setOpen((v) => !v)}
                    className="flex w-full items-center gap-2 rounded-sm px-2 py-1 text-left text-sm hover:bg-muted"
                    style={{ paddingLeft: `${depth * 16 + 8}px` }}
                >
                    {open ? (
                        <ChevronDown className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                    ) : (
                        <ChevronRight className="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                    )}
                    {open ? (
                        <FolderOpen className="h-4 w-4 shrink-0 text-muted-foreground" />
                    ) : (
                        <Folder className="h-4 w-4 shrink-0 text-muted-foreground" />
                    )}
                    <span className="truncate font-medium">{node.name}</span>
                </button>
                {open &&
                    node.children?.map((child) => (
                        <TreeRow
                            key={child.path}
                            node={child}
                            depth={depth + 1}
                        />
                    ))}
            </div>
        );
    }

    return (
        <div
            className="flex items-center justify-between gap-2 rounded-sm px-2 py-1 text-sm hover:bg-muted/60"
            style={{ paddingLeft: `${depth * 16 + 28}px` }}
        >
            <div className="flex min-w-0 items-center gap-2">
                <File className="h-4 w-4 shrink-0 text-muted-foreground" />
                <span className="truncate">{node.name}</span>
            </div>
            <span className="shrink-0 text-xs text-muted-foreground">
                {formatBytes(node.size)}
            </span>
        </div>
    );
}

export default function FileTree({ root, updatedAt, nextEval, error }: Props) {
    const [refreshing, setRefreshing] = useState(false);

    function handleRefresh() {
        router.get(
            window.location.pathname,
            { refresh: "1" },
            {
                preserveState: true,
                onStart: () => setRefreshing(true),
                onFinish: () => setRefreshing(false),
            },
        );
    }

    return (
        <Layout>
            <Head title="Files" />

            <div className="mx-auto max-w-3xl space-y-4">
                <Card>
                    <CardHeader className="flex flex-row items-center justify-between gap-4">
                        <div className="space-y-1">
                            <CardTitle>File Tree</CardTitle>
                            {updatedAt && (
                                <CardDescription>
                                    Cached{" "}
                                    {new Date(updatedAt).toLocaleTimeString()}
                                    {nextEval
                                        ? ` · Next refresh after ${new Date(nextEval).toLocaleTimeString()}`
                                        : ""}
                                </CardDescription>
                            )}
                        </div>
                        <Button
                            variant="outline"
                            size="sm"
                            onClick={handleRefresh}
                            disabled={refreshing}
                        >
                            <RefreshCw
                                className={`mr-2 h-3.5 w-3.5 ${refreshing ? "animate-spin" : ""}`}
                            />
                            Refresh
                        </Button>
                    </CardHeader>
                    <CardContent>
                        {error && (
                            <Alert variant="destructive" className="mb-3">
                                <AlertDescription>{error}</AlertDescription>
                            </Alert>
                        )}
                        {root ? (
                            <div className="rounded-md border p-2">
                                <TreeRow node={root} depth={0} />
                            </div>
                        ) : (
                            !error && (
                                <p className="text-sm text-muted-foreground">
                                    No files found.
                                </p>
                            )
                        )}
                    </CardContent>
                </Card>
            </div>
        </Layout>
    );
}