import { usePage } from '@inertiajs/react';

import type { SharedProps } from '@/types';

export default function Login() {
    const { props, flash } = usePage<SharedProps>();

    return (
        <div className="flex min-h-screen items-center justify-center bg-[#FDFDFC] px-6 text-[#1b1b18]">
            <main className="flex w-full max-w-sm flex-col gap-6 rounded-lg bg-white p-8 shadow-[inset_0px_0px_0px_1px_rgba(26,26,0,0.16)]">
                <div className="flex flex-col gap-1">
                    <h1 className="text-lg font-medium">Sign in to {props.name}</h1>
                    <p className="text-sm text-[#706f6c]">Only Google accounts on the invite list can sign in.</p>
                </div>

                {typeof flash.error === 'string' && (
                    <p
                        role="alert"
                        className="rounded-md border border-red-200 bg-red-50 px-4 py-2 text-sm text-red-800"
                    >
                        {flash.error}
                    </p>
                )}

                {/* A plain link, because the redirect leaves the app for Google... */}
                <a
                    href="/auth/google/redirect"
                    className="flex items-center justify-center rounded-md bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white hover:bg-black"
                >
                    Continue with Google
                </a>
            </main>
        </div>
    );
}
