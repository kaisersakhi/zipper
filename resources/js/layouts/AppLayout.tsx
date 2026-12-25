import { Head, Link, usePage } from '@inertiajs/react';
import { LogOutIcon } from 'lucide-react';
import { useEffect, type ReactNode } from 'react';
import { toast } from 'sonner';

import { Wordmark } from '@/components/ZipperMark';
import { Button } from '@/components/ui/button';
import { Toaster } from '@/components/ui/sonner';
import { cn } from '@/lib/utils';
import type { SharedProps } from '@/types';

interface Props {
    title: string;
    heading?: ReactNode;
    description?: ReactNode;
    actions?: ReactNode;
    above?: ReactNode;
    children: ReactNode;
}

export default function AppLayout({ title, heading, description, actions, above, children }: Props) {
    const { props, flash, url } = usePage<SharedProps>();
    const user = props.auth.user;

    useEffect(() => {
        if (typeof flash.success === 'string') {
            toast.success(flash.success);
        }
    }, [flash]);

    return (
        <div className="min-h-screen">
            <Head title={title} />
            <header className="border-b bg-card">
                <nav className="mx-auto flex h-14 max-w-6xl items-center gap-3 px-4 text-sm sm:gap-6 sm:px-6">
                    <Link href="/projects" aria-label={`${props.name} home`}>
                        <Wordmark name={props.name} />
                    </Link>
                    <div className="flex items-center gap-1">
                        <NavLink href="/projects" active={url.startsWith('/projects')}>
                            Projects
                        </NavLink>
                        {user?.admin && (
                            <NavLink href="/admin/invitations" active={url.startsWith('/admin')}>
                                Invite list
                            </NavLink>
                        )}
                    </div>
                    {user && (
                        <div className="ml-auto flex items-center gap-3 text-muted-foreground">
                            <span className="hidden sm:inline">{user.email}</span>
                            <Button variant="ghost" size="sm" asChild>
                                <Link href="/logout" method="post" as="button">
                                    <LogOutIcon />
                                    <span className="sr-only sm:not-sr-only">Sign out</span>
                                </Link>
                            </Button>
                        </div>
                    )}
                </nav>
            </header>

            <main className="mx-auto flex max-w-6xl flex-col gap-8 px-4 py-8 sm:px-6 sm:py-10">
                {above}
                <div className="flex flex-wrap items-end justify-between gap-4">
                    <div className="flex max-w-2xl flex-col gap-1.5">
                        <h1 className="text-2xl font-semibold tracking-tight">{heading ?? title}</h1>
                        {description && <p className="text-muted-foreground">{description}</p>}
                    </div>
                    {actions}
                </div>
                {children}
            </main>
            <Toaster position="bottom-right" />
        </div>
    );
}

function NavLink({ href, active, children }: { href: string; active: boolean; children: ReactNode }) {
    return (
        <Link
            href={href}
            className={cn(
                'rounded-md px-2.5 py-1.5 whitespace-nowrap sm:px-3 text-muted-foreground transition-colors hover:text-foreground',
                active && 'bg-secondary text-foreground',
            )}
        >
            {children}
        </Link>
    );
}
