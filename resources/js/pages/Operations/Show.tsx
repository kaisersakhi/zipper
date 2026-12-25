import type { ReactNode } from 'react';

import BackLink from '@/components/BackLink';
import SchemaFields, { RawJSON } from '@/components/SchemaFields';
import StatusBadge, { nextSteps } from '@/components/StatusBadge';
import When from '@/components/When';
import ZipperTrack from '@/components/ZipperTrack';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import AppLayout from '@/layouts/AppLayout';
import { fullDate, shortDate } from '@/lib/dates';
import { cn } from '@/lib/utils';
import type { Comment, Operation, Project } from '@/types';

interface Props {
    project: Project;
    operation: Operation;
    thread: Comment[];
}

export default function OperationsShow({ project, operation, thread }: Props) {
    return (
        <AppLayout
            title={`${operation.summary} in ${project.name}`}
            heading={operation.summary}
            description={<span className="font-mono text-sm">{operation.id}</span>}
            above={<BackLink href={`/projects/${project.slug}`}>{project.name}</BackLink>}
        >
            <Progress operation={operation} thread={thread} />

            <div className="grid gap-x-12 gap-y-8 lg:grid-cols-[minmax(0,1fr)_17rem]">
                <section className="flex flex-col gap-2">
                    <h2 className="text-lg font-semibold">Why it is needed</h2>
                    <p className="max-w-[70ch] leading-relaxed whitespace-pre-wrap">{operation.context}</p>
                </section>
                <dl className="flex flex-col gap-4 text-sm lg:border-l lg:pl-6">
                    <Fact label="Created">
                        <When date={operation.created_at} />
                        <span className="block text-muted-foreground">{fullDate(operation.created_at)}</span>
                    </Fact>
                    <Fact label="Last status change">
                        <When date={operation.updated_at} />
                        <span className="block text-muted-foreground">{fullDate(operation.updated_at)}</span>
                    </Fact>
                    <Fact label="Endpoint">
                        {operation.method && operation.path ? (
                            <span className="font-mono break-words">
                                {operation.method} {operation.path}
                            </span>
                        ) : (
                            'Not proposed yet'
                        )}
                    </Fact>
                </dl>
            </div>

            <Thread thread={thread} />

            <section className="flex flex-col gap-3">
                <div className="flex flex-col gap-1">
                    <h2 className="text-lg font-semibold">Data it uses</h2>
                    <p className="text-sm text-muted-foreground">
                        {operation.source === 'spec'
                            ? 'Taken from the backend’s real code.'
                            : 'Proposed by the frontend agent.'}
                    </p>
                </div>
                <Tabs defaultValue="response">
                    <TabsList>
                        <TabsTrigger value="response">Comes back</TabsTrigger>
                        <TabsTrigger value="request">Gets sent</TabsTrigger>
                        <TabsTrigger value="example">Example</TabsTrigger>
                    </TabsList>
                    <TabsContent value="response">
                        <Shape value={operation.response_schema} missing="No response has been described yet." />
                    </TabsContent>
                    <TabsContent value="request">
                        <Shape
                            value={operation.request_schema}
                            missing="Nothing needs to be sent, or it has not been described yet."
                        />
                    </TabsContent>
                    <TabsContent value="example">
                        {operation.example_response == null ? (
                            <Missing>No example has been given yet.</Missing>
                        ) : (
                            <RawJSON value={operation.example_response} />
                        )}
                    </TabsContent>
                </Tabs>
            </section>
        </AppLayout>
    );
}

function Progress({ operation, thread }: { operation: Operation; thread: Comment[] }) {
    const { status } = operation;
    const agreed = thread.findLast((comment) => comment.status === 'agreed');
    const current = status === 'done' ? 2 : status === 'agreed' || status === 'building' ? 1 : 0;
    const progress = [0.04, 0.5, 1][current] ?? 0;
    const steps = [
        { label: 'Asked for', date: operation.created_at },
        { label: 'Agreed', date: agreed?.created_at },
        { label: 'Done', date: operation.updated_at },
    ];

    return (
        <section aria-label="Progress" className="flex flex-col gap-6 rounded-lg border bg-card p-6">
            <div className="flex flex-col items-start gap-2">
                <StatusBadge status={status} />
                <p className="max-w-[65ch] text-pretty">{nextSteps[status]}</p>
            </div>
            <div className="flex flex-col gap-3">
                <ZipperTrack progress={progress} teeth={64} className="max-sm:hidden" />
                <ZipperTrack progress={progress} teeth={26} className="sm:hidden" />
                <ol className="grid grid-cols-3 text-sm">
                    {steps.map((step, i) => (
                        <li
                            key={step.label}
                            aria-current={i === current ? 'step' : undefined}
                            className="flex flex-col text-muted-foreground first:text-left last:text-right [&:nth-child(2)]:text-center"
                        >
                            <span className={cn(i <= current && 'font-medium text-foreground')}>{step.label}</span>
                            <span>{i > current ? 'Not yet' : step.date && shortDate(step.date)}</span>
                        </li>
                    ))}
                </ol>
            </div>
        </section>
    );
}

function Shape({ value, missing }: { value: unknown; missing: string }) {
    return value == null ? <Missing>{missing}</Missing> : <SchemaFields schema={value} />;
}

function Missing({ children }: { children: string }) {
    return <p className="rounded-lg border border-dashed border-input p-6 text-sm text-muted-foreground">{children}</p>;
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
    return (
        <div className="flex flex-col gap-1">
            <dt className="text-muted-foreground">{label}</dt>
            <dd>{children}</dd>
        </div>
    );
}

/**
 * The conversation drawn as a zipper: frontend comments on the left, backend
 * comments on the right, and human decisions on the seam where they meet.
 */
function Thread({ thread }: { thread: Comment[] }) {
    return (
        <section aria-labelledby="thread-heading" className="flex flex-col gap-4">
            <h2 id="thread-heading" className="text-lg font-semibold">
                Conversation
            </h2>

            {thread.length === 0 ? (
                <p className="text-sm text-muted-foreground">
                    Nobody has commented yet. Questions and answers between the agents appear here.
                </p>
            ) : (
                <ol className="relative flex flex-col gap-3 md:before:absolute md:before:inset-y-0 md:before:left-1/2 md:before:w-px md:before:-translate-x-1/2 md:before:bg-border">
                    {thread.map((comment) => (
                        <ThreadItem key={comment.id} comment={comment} />
                    ))}
                </ol>
            )}
        </section>
    );
}

const authors: Record<Comment['author_role'], string> = {
    frontend: 'Frontend agent',
    backend: 'Backend agent',
    human: 'A person',
};

const edge: Record<Comment['author_role'], string> = {
    frontend: 'border-l-frontend md:mr-[calc(50%+1.25rem)]',
    backend: 'border-l-backend md:ml-[calc(50%+1.25rem)]',
    human: 'border-l-human md:mx-auto md:max-w-md',
};

function ThreadItem({ comment }: { comment: Comment }) {
    return (
        <li className={cn('relative rounded-lg border border-l-4 bg-card p-4 text-sm', edge[comment.author_role])}>
            <div className="mb-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-muted-foreground">
                <span className="font-medium text-foreground">{authors[comment.author_role]}</span>
                <When date={comment.created_at} />
            </div>
            <p className="leading-relaxed whitespace-pre-wrap">{comment.body}</p>
            {comment.status && (
                <p className="mt-3 flex flex-wrap items-center gap-2 text-muted-foreground">
                    {comment.status !== 'done' && 'Next:'} <StatusBadge status={comment.status} />
                </p>
            )}
            {comment.proposed_schema != null && (
                <pre className="mt-3 overflow-x-auto rounded-md bg-background p-3 font-mono text-xs">
                    {JSON.stringify(comment.proposed_schema, null, 2)}
                </pre>
            )}
        </li>
    );
}
