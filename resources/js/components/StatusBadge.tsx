import type { Status } from '@/types';

const styles: Record<Status, string> = {
    requested: 'bg-amber-50 text-amber-800 border-amber-200',
    needs_frontend: 'bg-sky-50 text-sky-800 border-sky-200',
    needs_decision: 'bg-purple-50 text-purple-800 border-purple-200',
    agreed: 'bg-indigo-50 text-indigo-800 border-indigo-200',
    building: 'bg-orange-50 text-orange-800 border-orange-200',
    done: 'bg-green-50 text-green-800 border-green-200',
};

export const statusLabels: Record<Status, string> = {
    requested: 'Requested',
    needs_frontend: 'Needs frontend',
    needs_decision: 'Needs decision',
    agreed: 'Agreed',
    building: 'Building',
    done: 'Done',
};

export default function StatusBadge({ status }: { status: Status }) {
    return (
        <span className={`inline-block rounded-full border px-2 py-0.5 text-xs whitespace-nowrap ${styles[status]}`}>
            {statusLabels[status]}
        </span>
    );
}
