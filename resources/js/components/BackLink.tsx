import { Link } from '@inertiajs/react';
import { ChevronLeftIcon } from 'lucide-react';

export default function BackLink({ href, children }: { href: string; children: string }) {
    return (
        <Link
            href={href}
            className="-mb-4 inline-flex w-fit items-center gap-1 text-sm text-muted-foreground hover:text-foreground"
        >
            <ChevronLeftIcon className="size-4" />
            {children}
        </Link>
    );
}
