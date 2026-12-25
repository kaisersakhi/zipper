import { cn } from '@/lib/utils';
import type { Status } from '@/types';

export type Side = 'frontend' | 'backend' | 'human' | 'done';

/** Each label says who acts next and what they do, rather than naming the workflow state. */
export const statusLabels: Record<Status, string> = {
    requested: 'Backend to review',
    needs_frontend: 'Frontend to answer',
    needs_decision: 'Needs a decision',
    agreed: 'Backend to build',
    building: 'Being built',
    done: 'Done',
};

export const nextSteps: Record<Status, string> = {
    requested: 'The backend agent reads the request, then either accepts it or asks a question.',
    needs_frontend: 'The backend agent asked a question. The frontend agent answers it in the conversation below.',
    needs_decision: 'The agents need a person to decide. Tell either agent your answer so it can carry on.',
    agreed: 'Both sides agree on what this returns. The backend agent builds it next.',
    building: 'The backend agent is building it now.',
    done: 'It is built, so the frontend can call the real thing.',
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
                'inline-flex w-fit items-center gap-1.5 rounded-full px-2.5 py-0.5 text-sm font-medium whitespace-nowrap',
                tint[side],
            )}
        >
            <SideDot side={side} />
            {statusLabels[status]}
        </span>
    );
}
