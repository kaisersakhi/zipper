import { Link, router } from '@inertiajs/react';
import { SearchIcon } from 'lucide-react';
import { useState } from 'react';

import BackLink from '@/components/BackLink';
import ProjectTabs from '@/components/ProjectTabs';
import StatusBadge, { SideDot, sideLabels, sideOf, type Side } from '@/components/StatusBadge';
import { Input } from '@/components/ui/input';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/AppLayout';
import { cn } from '@/lib/utils';
import type { OperationEntry, Project } from '@/types';

interface Props {
    project: Project;
    operations: OperationEntry[];
}

const sides: Side[] = ['frontend', 'backend', 'human', 'done'];

export default function ProjectsShow({ project, operations }: Props) {
    const [side, setSide] = useState<Side | 'all'>('all');
    const [search, setSearch] = useState('');

    const needle = search.trim().toLowerCase();
    const visible = operations.filter(
        (op) =>
            (side === 'all' || sideOf(op.status) === side) &&
            (needle === '' ||
                op.id.includes(needle) ||
                op.summary.toLowerCase().includes(needle) ||
                (op.path ?? '').toLowerCase().includes(needle) ||
                op.fields.some((field) => field.includes(needle))),
    );

    const counts = operations.reduce<Record<Side, number>>(
        (all, op) => ({ ...all, [sideOf(op.status)]: all[sideOf(op.status)] + 1 }),
        { frontend: 0, backend: 0, human: 0, done: 0 },
    );

    const ticketUrl = (op: OperationEntry) => `/projects/${project.slug}/operations/${op.id}`;

    return (
        <AppLayout
            title={project.name}
            above={<BackLink href="/projects">Projects</BackLink>}
            description="Every operation the agents have asked for or built, and whose turn it is."
        >
            <ProjectTabs project={project} current="tickets" />

            <div className="flex flex-wrap items-center gap-3">
                <div
                    role="group"
                    aria-label="Filter by whose turn it is"
                    className="flex flex-wrap gap-1 rounded-lg border bg-card p-1 text-sm"
                >
                    <FilterButton active={side === 'all'} onClick={() => setSide('all')}>
                        All <Count>{operations.length}</Count>
                    </FilterButton>
                    {sides.map((s) => (
                        <FilterButton key={s} active={side === s} onClick={() => setSide(s)}>
                            <SideDot side={s} />
                            {s === 'human' || s === 'done'
                                ? sideLabels[s]
                                : `Waiting on ${sideLabels[s].toLowerCase()}`}
                            <Count>{counts[s]}</Count>
                        </FilterButton>
                    ))}
                </div>
                <div className="relative ml-auto w-full sm:w-72">
                    <SearchIcon className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
                    <Input
                        type="search"
                        value={search}
                        onChange={(e) => setSearch(e.target.value)}
                        placeholder="Search id, path, summary or field"
                        aria-label="Search tickets"
                        className="bg-card pl-9"
                    />
                </div>
            </div>

            {operations.length === 0 ? (
                <div className="rounded-lg border border-dashed p-10 text-center text-muted-foreground">
                    No tickets yet. Connect a frontend agent from the{' '}
                    <Link
                        href={`/projects/${project.slug}/agents`}
                        className="text-foreground underline underline-offset-4"
                    >
                        Agents
                    </Link>{' '}
                    tab, and its requests will appear here.
                </div>
            ) : visible.length === 0 ? (
                <p className="text-muted-foreground">No tickets match this filter.</p>
            ) : (
                <div className="overflow-hidden rounded-lg border bg-card">
                    <Table>
                        <TableHeader>
                            <TableRow>
                                <TableHead className="pl-5">Operation</TableHead>
                                <TableHead>Summary</TableHead>
                                <TableHead>Status</TableHead>
                                <TableHead className="pr-5 text-right">Updated</TableHead>
                            </TableRow>
                        </TableHeader>
                        <TableBody>
                            {visible.map((op) => (
                                <TableRow
                                    key={op.id}
                                    className="cursor-pointer"
                                    onClick={() => router.visit(ticketUrl(op))}
                                >
                                    <TableCell className="py-3 pl-5 align-top">
                                        <Link
                                            href={ticketUrl(op)}
                                            className="font-mono text-sm font-medium hover:underline"
                                        >
                                            {op.id}
                                        </Link>
                                        <div className="font-mono text-xs text-muted-foreground">
                                            {op.method && op.path ? `${op.method} ${op.path}` : 'No endpoint yet'}
                                        </div>
                                    </TableCell>
                                    <TableCell className="max-w-md py-3 align-top whitespace-normal">
                                        {op.summary}
                                    </TableCell>
                                    <TableCell className="py-3 align-top">
                                        <StatusBadge status={op.status} />
                                    </TableCell>
                                    <TableCell className="py-3 pr-5 text-right align-top text-muted-foreground">
                                        {new Date(op.updated_at).toLocaleDateString(undefined, {
                                            month: 'short',
                                            day: 'numeric',
                                        })}
                                    </TableCell>
                                </TableRow>
                            ))}
                        </TableBody>
                    </Table>
                </div>
            )}
        </AppLayout>
    );
}

function FilterButton({
    active,
    onClick,
    children,
}: {
    active: boolean;
    onClick: () => void;
    children: React.ReactNode;
}) {
    return (
        <button
            type="button"
            onClick={onClick}
            aria-pressed={active}
            className={cn(
                'inline-flex items-center gap-2 rounded-md px-3 py-1.5 text-muted-foreground transition-colors hover:text-foreground',
                active && 'bg-primary text-primary-foreground hover:text-primary-foreground',
            )}
        >
            {children}
        </button>
    );
}

function Count({ children }: { children: number }) {
    return <span className="tabular-nums opacity-70">{children}</span>;
}
