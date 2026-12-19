import { Form, Link, usePage } from '@inertiajs/react';

import AppLayout from '@/layouts/AppLayout';
import type { Project, SharedProps } from '@/types';

export default function ProjectsIndex({ projects }: { projects: Project[] }) {
    const user = usePage<SharedProps>().props.auth.user;

    return (
        <AppLayout title="Projects">
            {user?.admin && (
                <Form action="/projects" method="post" resetOnSuccess className="flex flex-wrap items-start gap-3">
                    {({ errors, processing }) => (
                        <>
                            <div className="flex grow flex-col gap-1">
                                <input
                                    name="name"
                                    required
                                    placeholder="New project name"
                                    aria-label="Project name"
                                    className="rounded-md border border-[#1b1b18]/20 px-3 py-1.5 text-sm"
                                />
                                {errors.name && <p className="text-sm text-red-700">{errors.name}</p>}
                            </div>
                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-[#1b1b18] px-3 py-1.5 text-sm font-medium text-white hover:bg-black disabled:opacity-50"
                            >
                                Create project
                            </button>
                        </>
                    )}
                </Form>
            )}

            {projects.length === 0 ? (
                <p className="text-sm text-[#706f6c]">No projects yet.</p>
            ) : (
                <ul className="flex flex-col divide-y divide-[#1b1b18]/10 rounded-md border border-[#1b1b18]/10 bg-white">
                    {projects.map((project) => (
                        <li key={project.id}>
                            <Link
                                href={`/projects/${project.slug}`}
                                className="flex items-center justify-between px-4 py-3 text-sm hover:bg-[#1b1b18]/[0.03]"
                            >
                                <span className="font-medium">{project.name}</span>
                                <span className="text-[#706f6c]">{project.operations_count ?? 0} tickets</span>
                            </Link>
                        </li>
                    ))}
                </ul>
            )}
        </AppLayout>
    );
}
