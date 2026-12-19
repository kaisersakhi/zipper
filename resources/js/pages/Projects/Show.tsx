import { Link } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import StatusBadge, { statusLabels } from '@/components/StatusBadge';
import AppLayout from '@/layouts/AppLayout';
import type { OperationEntry, Project, Status } from '@/types';

interface Props {
    project: Project;
    operations: OperationEntry[];
}

export default function ProjectsShow({ project, operations }: Props) {
    const [status, setStatus] = useState<Status | 'all'>('all');
    const [search, setSearch] = useState('');

    const needle = search.trim().toLowerCase();
    const visible = operations.filter(
        (op) =>
            (status === 'all' || op.status === status) &&
            (needle === '' ||
                op.id.includes(needle) ||
                op.summary.toLowerCase().includes(needle) ||
                op.fields.some((field) => field.includes(needle))),
    );

    const counts = operations.reduce<Partial<Record<Status, number>>>(
        (all, op) => ({ ...all, [op.status]: (all[op.status] ?? 0) + 1 }),
        {},
    );

    return (
        <AppLayout title={project.name}>
            <p className="text-sm text-[#706f6c]">
                Connect an agent with a key made by{' '}
                <code className="rounded bg-[#1b1b18]/5 px-1">
                    laravel api-keys:create NAME frontend|backend {project.slug}
                </code>
            </p>

            <div className="flex flex-wrap items-center gap-2 text-sm">
                <FilterButton active={status === 'all'} onClick={() => setStatus('all')}>
                    All {operations.length}
                </FilterButton>
                {(Object.keys(statusLabels) as Status[]).map((s) => (
                    <FilterButton key={s} active={status === s} onClick={() => setStatus(s)}>
                        {statusLabels[s]} {counts[s] ?? 0}
                    </FilterButton>
                ))}
                <input
                    type="search"
                    value={search}
                    onChange={(e) => setSearch(e.target.value)}
                    placeholder="Search id, summary or field"
                    aria-label="Search tickets"
                    className="ml-auto rounded-md border border-[#1b1b18]/20 px-3 py-1.5"
                />
            </div>

            {visible.length === 0 ? (
                <p className="text-sm text-[#706f6c]">No tickets match.</p>
            ) : (
                <table className="w-full text-left text-sm">
                    <thead className="text-[#706f6c]">
                        <tr className="border-b border-[#1b1b18]/10">
                            <th className="py-2 font-normal">Operation</th>
                            <th className="py-2 font-normal">Endpoint</th>
                            <th className="py-2 font-normal">Summary</th>
                            <th className="py-2 font-normal">Status</th>
                            <th className="py-2 font-normal">Updated</th>
                        </tr>
                    </thead>
                    <tbody>
                        {visible.map((op) => (
                            <tr key={op.id} className="border-b border-[#1b1b18]/10 align-top">
                                <td className="py-2 pr-3">
                                    <Link
                                        href={`/projects/${project.slug}/operations/${op.id}`}
                                        className="font-mono font-medium underline-offset-4 hover:underline"
                                    >
                                        {op.id}
                                    </Link>
                                </td>
                                <td className="py-2 pr-3 font-mono text-xs text-[#706f6c]">
                                    {op.method && op.path ? `${op.method} ${op.path}` : '—'}
                                </td>
                                <td className="py-2 pr-3">{op.summary}</td>
                                <td className="py-2 pr-3">
                                    <StatusBadge status={op.status} />
                                </td>
                                <td className="py-2 whitespace-nowrap text-[#706f6c]">
                                    {new Date(op.updated_at).toLocaleDateString()}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            )}
        </AppLayout>
    );
}

function FilterButton({ active, onClick, children }: { active: boolean; onClick: () => void; children: ReactNode }) {
    return (
        <button
            type="button"
            onClick={onClick}
            aria-pressed={active}
            className={`rounded-full border px-3 py-1 ${active ? 'border-[#1b1b18] bg-[#1b1b18] text-white' : 'border-[#1b1b18]/20 hover:bg-[#1b1b18]/5'}`}
        >
            {children}
        </button>
    );
}
