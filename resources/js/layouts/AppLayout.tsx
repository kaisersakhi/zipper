import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { SharedProps } from '@/types';

export default function AppLayout({ title, children }: { title: string; children: ReactNode }) {
    const { props, flash } = usePage<SharedProps>();
    const user = props.auth.user;

    return (
        <div className="min-h-screen bg-[#FDFDFC] text-[#1b1b18]">
            <header className="border-b border-[#1b1b18]/10 bg-white">
                <nav className="mx-auto flex max-w-4xl items-center justify-between gap-4 px-6 py-3 text-sm">
                    <div className="flex items-center gap-4">
                        <Link href="/projects" className="font-medium">
                            {props.name}
                        </Link>
                        <Link href="/projects" className="text-[#706f6c] hover:text-[#1b1b18]">
                            Projects
                        </Link>
                        {user?.admin && (
                            <Link href="/admin/invitations" className="text-[#706f6c] hover:text-[#1b1b18]">
                                Invite list
                            </Link>
                        )}
                    </div>
                    {user && (
                        <div className="flex items-center gap-4 text-[#706f6c]">
                            <span>{user.email}</span>
                            <Link href="/logout" method="post" as="button" className="hover:text-[#1b1b18]">
                                Sign out
                            </Link>
                        </div>
                    )}
                </nav>
            </header>

            <main className="mx-auto flex max-w-4xl flex-col gap-6 px-6 py-10">
                <h1 className="text-xl font-medium">{title}</h1>
                {typeof flash.success === 'string' && (
                    <p
                        role="status"
                        className="rounded-md border border-green-200 bg-green-50 px-4 py-2 text-sm text-green-800"
                    >
                        {flash.success}
                    </p>
                )}
                {children}
            </main>
        </div>
    );
}
