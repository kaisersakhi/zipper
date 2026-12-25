import { Form, Link, usePage } from '@inertiajs/react';
import { PlusIcon } from 'lucide-react';
import { useState } from 'react';

import OptionSelect from '@/components/OptionSelect';
import { SideDot, sideOf, type Side } from '@/components/StatusBadge';
import When from '@/components/When';
import ZipperTrack from '@/components/ZipperTrack';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import AppLayout from '@/layouts/AppLayout';
import { optionOr, useQueryState } from '@/lib/useQueryState';
import type { Project, SharedProps, Status } from '@/types';

const turns: { side: Side; label: string }[] = [
    { side: 'human', label: 'waiting for a decision' },
    { side: 'backend', label: 'waiting for the backend' },
    { side: 'frontend', label: 'waiting for the frontend' },
];

type Sort = 'active' | 'newest' | 'name';

const time = (date: string) => new Date(date).getTime();

const sorts: Record<Sort, { label: string; compare: (a: Project, b: Project) => number }> = {
    active: {
        label: 'Recently active',
        compare: (a, b) => time(b.last_change_at ?? b.created_at) - time(a.last_change_at ?? a.created_at),
    },
    newest: { label: 'Newest first', compare: (a, b) => time(b.created_at) - time(a.created_at) },
    name: { label: 'Name, A to Z', compare: (a, b) => a.name.localeCompare(b.name) },
};

export default function ProjectsIndex({ projects }: { projects: Project[] }) {
    const user = usePage<SharedProps>().props.auth.user;
    const [query, setQuery] = useQueryState({ sort: 'active' });
    const sort = optionOr(sorts, query.sort, 'active');

    return (
        <AppLayout
            title="Projects"
            description="What your frontend and backend agents are building together, and who has to act next."
            actions={user?.admin && <NewProjectDialog />}
        >
            {projects.length === 0 ? (
                <div className="rounded-lg border border-dashed p-10 text-center text-muted-foreground">
                    {user?.admin
                        ? 'No projects yet. Create one, then connect your agents to it.'
                        : 'No projects yet. Ask an admin to create one.'}
                </div>
            ) : (
                <>
                    {projects.length > 1 && (
                        <div className="-mb-4 flex justify-end">
                            <OptionSelect
                                label="Sort"
                                value={sort}
                                options={sorts}
                                onChange={(next) => setQuery({ sort: next })}
                            />
                        </div>
                    )}
                    <ul className="divide-y overflow-hidden rounded-lg border bg-card">
                        {projects.toSorted(sorts[sort].compare).map((project) => (
                            <li key={project.id}>
                                <ProjectLink project={project} />
                            </li>
                        ))}
                    </ul>
                </>
            )}
        </AppLayout>
    );
}

function ProjectLink({ project }: { project: Project }) {
    const total = project.operations_count ?? 0;
    const counts = Object.entries(project.status_counts ?? {}) as [Status, number][];
    const onSide = (side: Side) =>
        counts.filter(([status]) => sideOf(status) === side).reduce((sum, [, count]) => sum + count, 0);
    const done = onSide('done');

    return (
        <Link
            href={`/projects/${project.slug}`}
            className="grid gap-x-8 gap-y-3 px-5 py-5 -outline-offset-2 hover:bg-accent md:grid-cols-[minmax(0,1fr)_13rem] md:items-center"
        >
            <span className="flex min-w-0 flex-col gap-1.5">
                <span className="text-lg font-medium">{project.name}</span>
                <span className="flex flex-wrap gap-x-4 gap-y-1 text-sm">
                    {turns
                        .filter(({ side }) => onSide(side) > 0)
                        .map(({ side, label }) => (
                            <span key={side} className="inline-flex items-center gap-1.5">
                                <SideDot side={side} />
                                {onSide(side)} {label}
                            </span>
                        ))}
                    {total === 0 && <span className="text-muted-foreground">No tickets yet</span>}
                    {total > 0 && done === total && <span>Everything is done</span>}
                </span>
                <span className="text-sm text-muted-foreground">
                    {project.last_change_at ? 'Last change ' : 'Created '}
                    <When date={project.last_change_at ?? project.created_at} />
                </span>
            </span>
            {total > 0 && (
                <span className="flex max-w-52 flex-col gap-1.5 text-sm text-muted-foreground">
                    <ZipperTrack progress={done / total} teeth={18} />
                    {done} of {total} done
                </span>
            )}
        </Link>
    );
}

function NewProjectDialog() {
    const [open, setOpen] = useState(false);

    return (
        <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger asChild>
                <Button>
                    <PlusIcon />
                    New project
                </Button>
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>New project</DialogTitle>
                    <DialogDescription>Name it after the product whose API the agents will agree on.</DialogDescription>
                </DialogHeader>
                <Form action="/projects" method="post" className="flex flex-col gap-6">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex flex-col gap-2">
                                <Label htmlFor="project-name">Name</Label>
                                <Input id="project-name" name="name" required autoFocus placeholder="Shop" />
                                {errors.name && <p className="text-sm text-destructive">{errors.name}</p>}
                            </div>
                            <DialogFooter>
                                <Button type="submit" disabled={processing}>
                                    Create project
                                </Button>
                            </DialogFooter>
                        </>
                    )}
                </Form>
            </DialogContent>
        </Dialog>
    );
}
