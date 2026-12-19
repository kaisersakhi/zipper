import { cn } from '@/lib/utils';
import type { Status } from '@/types';

export type Side = 'frontend' | 'backend' | 'human' | 'done';

export const statusLabels: Record<Status, string> = {
    requested: 'Requested',
    needs_frontend: 'Needs frontend',
    needs_decision: 'Needs decision',
    agreed: 'Agreed',
    building: 'Building',
    done: 'Done',
};

export const sideLabels: Record<Side, string> = {
    frontend: 'Frontend',
    backend: 'Backend',
    human: 'Decision',
    done: 'Done',
};

/** The side whose turn a status is, which decides its color everywhere. */
export function sideOf(status: Status): Side {
    switch (status) {
        case 'needs_frontend':
            return 'frontend';
        case 'needs_decision':
            return 'human';
        case 'done':
            return 'done';
        default:
            return 'backend';
    }
}

const dot: Record<Side, string> = {
    frontend: 'bg-frontend',
    backend: 'bg-backend',
    human: 'bg-human',
    done: 'bg-done',
};

const tint: Record<Side, string> = {
    frontend: 'bg-frontend/10 text-frontend',
    backend: 'bg-backend/10 text-backend',
    human: 'bg-human/12 text-human',
    done: 'bg-done/10 text-done',
};

export function SideDot({ side, className }: { side: Side; className?: string }) {
    return (
        <span aria-hidden="true" className={cn('inline-block size-2 shrink-0 rounded-full', dot[side], className)} />
    );
}

export default function StatusBadge({ status }: { status: Status }) {
    const side = sideOf(status);

    return (
        <span
            className={cn(
                'inline-flex items-center gap-1.5 rounded-full px-2.5 py-0.5 text-xs font-medium whitespace-nowrap',
                tint[side],
            )}
        >
            <SideDot side={side} />
            {statusLabels[status]}
        </span>
    );
}
