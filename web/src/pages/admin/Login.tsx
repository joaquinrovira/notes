import { type SubmitEvent } from "react";
import { Head, useForm } from "@inertiajs/react";
import { AlertCircle } from "lucide-react";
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
import { Input } from "@/components/ui/input";
import { Label } from "@/components/ui/label";

export default function AdminLogin() {
    const form = useForm({
        secret: "",
    });

    function handleSubmit(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        form.post(window.location.pathname, {
            onFinish: () => form.reset("secret"),
        });
    }

    return (
        <Layout>
            <Head title="Admin Login" />

            <div className="mx-auto max-w-sm">
                <Card>
                    <CardHeader>
                        <CardTitle>Admin Login</CardTitle>
                        <CardDescription>
                            Enter the admin secret to continue.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <form onSubmit={handleSubmit} className="space-y-4">
                            {form.errors.secret && (
                                <Alert variant="destructive">
                                    <AlertCircle className="h-4 w-4" />
                                    <AlertDescription>
                                        {form.errors.secret}
                                    </AlertDescription>
                                </Alert>
                            )}

                            <div className="space-y-1.5">
                                <Label htmlFor="secret">Secret</Label>
                                <Input
                                    id="secret"
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    required
                                    value={form.data.secret}
                                    aria-invalid={Boolean(form.errors.secret)}
                                    onChange={(e) =>
                                        form.setData("secret", e.target.value)
                                    }
                                />
                            </div>

                            <Button
                                type="submit"
                                className="w-full"
                                disabled={form.processing}
                            >
                                {form.processing ? "Signing in..." : "Sign in"}
                            </Button>
                        </form>
                    </CardContent>
                </Card>
            </div>
        </Layout>
    );
}