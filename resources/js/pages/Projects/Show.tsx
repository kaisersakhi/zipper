import { Link } from '@inertiajs/react';
import { SearchIcon } from 'lucide-react';
import type { ReactNode } from 'react';

import BackLink from '@/components/BackLink';
import OptionSelect from '@/components/OptionSelect';
import ProjectTabs from '@/components/ProjectTabs';
import StatusBadge, { SideDot, sideOf, type Side } from '@/components/StatusBadge';
import When from '@/components/When';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import AppLayout from '@/layouts/AppLayout';
import { calendarDaysSince, dayGroup } from '@/lib/dates';
import { optionOr, useQueryState } from '@/lib/useQueryState';
import { cn } from '@/lib/utils';
import type { OperationEntry, Project } from '@/types';

interface Props {
    project: Project;
    operations: OperationEntry[];
}

type View = 'open' | 'backend' | 'frontend' | 'human' | 'done' | 'all';

const views: Record<View, { label: string; side?: Side; includes: (op: OperationEntry) => boolean }> = {
    open: { label: 'To do', includes: (op) => op.status !== 'done' },
    backend: { label: 'Backend’s turn', side: 'backend', includes: (op) => sideOf(op.status) === 'backend' },
    frontend: { label: 'Frontend’s turn', side: 'frontend', includes: (op) => sideOf(op.status) === 'frontend' },
    human: { label: 'Needs a decision', side: 'human', includes: (op) => sideOf(op.status) === 'human' },
    done: { label: 'Done', side: 'done', includes: (op) => op.status === 'done' },
    all: { label: 'All', includes: () => true },
};

type Sort = 'newest' | 'oldest' | 'changed' | 'waiting' | 'name';

interface SortOption {
    label: string;
    compare: (a: OperationEntry, b: OperationEntry) => number;
    group?: (op: OperationEntry) => string;
}

const time = (date: string) => new Date(date).getTime();

const sorts: Record<Sort, SortOption> = {
    newest: {
        label: 'Newest first',
        compare: (a, b) => time(b.created_at) - time(a.created_at),
        group: (op) => dayGroup(op.created_at),
    },
    oldest: {
        label: 'Oldest first',
        compare: (a, b) => time(a.created_at) - time(b.created_at),
        group: (op) => dayGroup(op.created_at),
    },
    changed: {
        label: 'Recently changed',
        compare: (a, b) => time(b.updated_at) - time(a.updated_at),
        group: (op) => dayGroup(op.updated_at),
    },
    waiting: {
        label: 'Waiting longest',
        compare: (a, b) =>
            Number(a.status === 'done') - Number(b.status === 'done') || time(a.updated_at) - time(b.updated_at),
    },
    name: { label: 'Name, A to Z', compare: (a, b) => a.summary.localeCompare(b.summary) },
};

type Period = 'any' | 'today' | 'week' | 'month';

const periods: Record<Period, { label: string; days: number }> = {
    any: { label: 'Any time', days: Infinity },
    today: { label: 'Today', days: 1 },
    week: { label: 'Last 7 days', days: 7 },
    month: { label: 'Last 30 days', days: 30 },
};

export default function ProjectsShow({ project, operations }: Props) {
    const [query, setQuery] = useQueryState({ show: 'open', sort: 'newest', created: 'any', q: '' });
    const view = optionOr(views, query.show, 'open');
    const sort = optionOr(sorts, query.sort, 'newest');
    const period = optionOr(periods, query.created, 'any');

    const matching = operations.filter(
        (op) => calendarDaysSince(op.created_at) < periods[period].days && matchesSearch(op, query.q),
    );
    const visible = matching.filter(views[view].includes).sort(sorts[sort].compare);
    const narrowed = period !== 'any' || query.q.trim() !== '';

    return (
        <AppLayout
            title={project.name}
            above={<BackLink href="/projects">Projects</BackLink>}
            description="What the agents have asked each other for, and who has to act next."
        >
            <ProjectTabs project={project} current="tickets" />

            {operations.length === 0 ? (
                <EmptyState>
                    <p>No tickets yet. They appear here when a frontend agent asks for something.</p>
                    <Button asChild>
                        <Link href={`/projects/${project.slug}/agents`}>Connect an agent</Link>
                    </Button>
                </EmptyState>
            ) : (
                <>
                    <div className="flex flex-col gap-4">
                        <div role="group" aria-label="Show tickets" className="flex flex-wrap gap-2 text-sm">
                            {(Object.keys(views) as View[]).map((key) => (
                                <ViewButton key={key} active={view === key} onClick={() => setQuery({ show: key })}>
                                    {views[key].side && <SideDot side={views[key].side} />}
                                    {views[key].label}
                                    <span className="tabular-nums">{matching.filter(views[key].includes).length}</span>
                                </ViewButton>
                            ))}
                        </div>
                        <div className="flex flex-wrap items-center gap-3">
                            <div className="relative w-full sm:w-80">
                                <SearchIcon className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-muted-foreground" />
                                <Input
                                    type="search"
                                    value={query.q}
                                    onChange={(e) => setQuery({ q: e.target.value })}
                                    placeholder="Search tickets"
                                    aria-label="Search tickets by summary, name, endpoint or field"
                                    className="bg-card pl-9"
                                />
                            </div>
                            <div className="flex w-full gap-2 sm:ml-auto sm:w-auto sm:gap-3">
                                <OptionSelect
                                    label="Created"
                                    value={period}
                                    options={periods}
                                    onChange={(created) => setQuery({ created })}
                                />
                                <OptionSelect
                                    label="Sort"
                                    value={sort}
                                    options={sorts}
                                    onChange={(next) => setQuery({ sort: next })}
                                />
                            </div>
                        </div>
                    </div>

                    <p role="status" className="sr-only">
                        {visible.length === 1 ? '1 ticket' : `${visible.length} tickets`}, {sorts[sort].label}
                    </p>

                    {visible.length > 0 ? (
                        <TicketList project={project} operations={visible} group={sorts[sort].group} />
                    ) : (
                        <EmptyState>
                            <p>
                                {narrowed
                                    ? 'No tickets match your search and dates.'
                                    : view === 'open'
                                      ? 'Nothing left to do. Every ticket is done.'
                                      : 'No tickets here right now.'}
                            </p>
                            <Button
                                variant="outline"
                                onClick={() => setQuery(narrowed ? { q: '', created: 'any' } : { show: 'all' })}
                            >
                                {narrowed ? 'Clear search and dates' : 'Show all tickets'}
                            </Button>
                        </EmptyState>
                    )}
                </>
            )}
        </AppLayout>
    );
}

function matchesSearch(op: OperationEntry, search: string): boolean {
    const needle = search.trim().toLowerCase();

    return [op.summary, op.id, op.path ?? '', ...op.fields].some((text) => text.toLowerCase().includes(needle));
}

function TicketList({
    project,
    operations,
    group,
}: {
    project: Project;
    operations: OperationEntry[];
    group?: (op: OperationEntry) => string;
}) {
    if (!group) {
        return <Tickets project={project} operations={operations} />;
    }

    const groups = new Map<string, OperationEntry[]>();
    for (const op of operations) {
        groups.set(group(op), [...(groups.get(group(op)) ?? []), op]);
    }

    return (
        <div className="flex flex-col gap-7">
            {[...groups].map(([heading, tickets]) => (
                <section key={heading} className="flex flex-col gap-2.5">
                    <h2 className="font-semibold">{heading}</h2>
                    <Tickets project={project} operations={tickets} />
                </section>
            ))}
        </div>
    );
}

function Tickets({ project, operations }: { project: Project; operations: OperationEntry[] }) {
    return (
        <ul className="divide-y overflow-hidden rounded-lg border bg-card">
            {operations.map((op) => (
                <li key={op.id}>
                    <Link
                        href={`/projects/${project.slug}/operations/${op.id}`}
                        className="grid gap-x-6 gap-y-3 px-5 py-4 -outline-offset-2 hover:bg-accent md:grid-cols-[minmax(0,1fr)_12rem_10rem]"
                    >
                        <span className="flex min-w-0 flex-col gap-1">
                            <span className="text-base font-medium text-pretty">{op.summary}</span>
                            <span className="font-mono text-xs break-words text-muted-foreground">{op.id}</span>
                        </span>
                        <span>
                            <StatusBadge status={op.status} />
                        </span>
                        <span className="flex flex-wrap gap-x-4 gap-y-1 text-sm md:flex-col">
                            <span>
                                {op.status === 'done' ? 'Done ' : 'Waiting '}
                                <When date={op.updated_at} as={op.status === 'done' ? 'ago' : 'duration'} />
                            </span>
                            <span className="text-muted-foreground">
                                Created <When date={op.created_at} />
                            </span>
                        </span>
                    </Link>
                </li>
            ))}
        </ul>
    );
}

function EmptyState({ children }: { children: ReactNode }) {
    return (
        <div className="flex flex-col items-center gap-4 rounded-lg border border-dashed border-input px-6 py-12 text-center text-muted-foreground">
            {children}
        </div>
    );
}

function ViewButton({ active, onClick, children }: { active: boolean; onClick: () => void; children: ReactNode }) {
    return (
        <button
            type="button"
            onClick={onClick}
            aria-pressed={active}
            className={cn(
                'inline-flex h-9 items-center gap-2 rounded-full border bg-card px-3.5 text-muted-foreground transition-colors hover:text-foreground',
                active && 'border-primary bg-primary text-primary-foreground hover:text-primary-foreground',
            )}
        >
            {children}
        </button>
    );
}
