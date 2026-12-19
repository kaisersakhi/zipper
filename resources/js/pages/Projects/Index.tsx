import { Form, Link, usePage } from '@inertiajs/react';
import { ChevronRightIcon, PlusIcon } from 'lucide-react';
import { useState } from 'react';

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
import type { Project, SharedProps } from '@/types';

export default function ProjectsIndex({ projects }: { projects: Project[] }) {
    const user = usePage<SharedProps>().props.auth.user;

    return (
        <AppLayout
            title="Projects"
            description="Each project holds one API contract, shared by the agents connected to it."
            actions={user?.admin && <NewProjectDialog />}
        >
            {projects.length === 0 ? (
                <div className="rounded-lg border border-dashed p-10 text-center text-muted-foreground">
                    {user?.admin
                        ? 'No projects yet. Create one, then connect your agents to it.'
                        : 'No projects yet. Ask an admin to create one.'}
                </div>
            ) : (
                <ul className="divide-y overflow-hidden rounded-lg border bg-card">
                    {projects.map((project) => (
                        <li key={project.id}>
                            <Link
                                href={`/projects/${project.slug}`}
                                className="group flex items-center gap-4 px-5 py-4 hover:bg-accent focus-visible:bg-accent"
                            >
                                <div className="flex min-w-0 grow flex-col">
                                    <span className="font-medium">{project.name}</span>
                                    <span className="font-mono text-xs text-muted-foreground">{project.slug}</span>
                                </div>
                                <span className="text-sm text-muted-foreground">
                                    {project.operations_count === 1
                                        ? '1 ticket'
                                        : `${project.operations_count ?? 0} tickets`}
                                </span>
                                <ChevronRightIcon className="size-4 text-muted-foreground group-hover:text-foreground" />
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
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
