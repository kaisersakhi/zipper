import { Link } from '@inertiajs/react';

import { cn } from '@/lib/utils';
import type { Project } from '@/types';

export default function ProjectTabs({ project, current }: { project: Project; current: 'tickets' | 'agents' }) {
    const tabs = [
        { key: 'tickets', label: 'Tickets', href: `/projects/${project.slug}` },
        { key: 'agents', label: 'Agents', href: `/projects/${project.slug}/agents` },
    ] as const;

    return (
        <nav aria-label="Project sections" className="-mt-4 flex gap-6 border-b text-sm">
            {tabs.map((tab) => (
                <Link
                    key={tab.key}
                    href={tab.href}
                    aria-current={current === tab.key ? 'page' : undefined}
                    className={cn(
                        '-mb-px border-b-2 border-transparent pb-2.5 text-muted-foreground hover:text-foreground',
                        current === tab.key && 'border-foreground text-foreground',
                    )}
                >
                    {tab.label}
                </Link>
            ))}
        </nav>
    );
}
