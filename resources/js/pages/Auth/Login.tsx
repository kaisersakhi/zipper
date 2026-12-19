import { Head, usePage } from '@inertiajs/react';

import { Wordmark } from '@/components/ZipperMark';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import type { SharedProps } from '@/types';

export default function Login() {
    const { props, flash } = usePage<SharedProps>();

    return (
        <div className="grid min-h-screen place-items-center px-6">
            <Head title="Sign in" />
            <main className="flex w-full max-w-sm flex-col gap-8">
                <div className="flex flex-col gap-4">
                    <Wordmark name={props.name} className="text-lg" />
                    <div className="flex flex-col gap-2">
                        <h1 className="text-2xl font-semibold tracking-tight">Sign in</h1>
                        <p className="text-muted-foreground">
                            See what your frontend and backend agents have agreed, and connect new ones. Only Google
                            accounts on the invite list can sign in.
                        </p>
                    </div>
                </div>

                {typeof flash.error === 'string' && (
                    <Alert variant="destructive">
                        <AlertDescription>{flash.error}</AlertDescription>
                    </Alert>
                )}

                {/* A plain link, because signing in leaves the app for Google... */}
                <Button size="lg" asChild>
                    <a href="/auth/google/redirect">
                        <GoogleIcon />
                        Continue with Google
                    </a>
                </Button>
            </main>
        </div>
    );
}

function GoogleIcon() {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true">
            <path
                fill="#4285F4"
                d="M22.56 12.25c0-.78-.07-1.53-.2-2.25H12v4.26h5.92a5.06 5.06 0 0 1-2.2 3.32v2.76h3.56c2.08-1.92 3.28-4.74 3.28-8.09Z"
            />
            <path
                fill="#34A853"
                d="M12 23c2.97 0 5.46-.98 7.28-2.66l-3.56-2.76c-.98.66-2.23 1.06-3.72 1.06-2.86 0-5.29-1.93-6.16-4.53H2.18v2.84A11 11 0 0 0 12 23Z"
            />
            <path fill="#FBBC05" d="M5.84 14.11a6.6 6.6 0 0 1 0-4.22V7.05H2.18a11 11 0 0 0 0 9.9l3.66-2.84Z" />
            <path
                fill="#EA4335"
                d="M12 5.38c1.62 0 3.06.56 4.21 1.64l3.15-3.15A10.96 10.96 0 0 0 12 1 11 11 0 0 0 2.18 7.05l3.66 2.84C6.71 7.3 9.14 5.38 12 5.38Z"
            />
        </svg>
    );
}
