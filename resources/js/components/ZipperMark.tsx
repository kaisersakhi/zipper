import { cn } from '@/lib/utils';

/** Two rows of offset teeth meeting at a seam: the frontend and backend sides. */
export default function ZipperMark({ className }: { className?: string }) {
    return (
        <svg viewBox="0 0 24 24" aria-hidden="true" className={cn('size-5', className)}>
            <g fill="var(--side-frontend)">
                <rect x="3" y="3" width="8" height="3" rx="1" />
                <rect x="3" y="11" width="8" height="3" rx="1" />
                <rect x="3" y="19" width="8" height="3" rx="1" />
            </g>
            <g fill="var(--side-backend)">
                <rect x="13" y="7" width="8" height="3" rx="1" />
                <rect x="13" y="15" width="8" height="3" rx="1" />
            </g>
        </svg>
    );
}

export function Wordmark({ name, className }: { name: string; className?: string }) {
    return (
        <span
            className={cn('inline-flex items-center gap-2 text-base font-semibold tracking-tight lowercase', className)}
        >
            <ZipperMark />
            {name}
        </span>
    );
}
