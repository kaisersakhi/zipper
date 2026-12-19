import type { ReactNode } from 'react';

import BackLink from '@/components/BackLink';
import StatusBadge, { SideDot, sideLabels, type Side } from '@/components/StatusBadge';
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs';
import AppLayout from '@/layouts/AppLayout';
import { cn } from '@/lib/utils';
import type { Comment, Operation, Project } from '@/types';

interface Props {
    project: Project;
    operation: Operation;
    thread: Comment[];
    waiting_on: '' | 'frontend' | 'backend' | 'human';
}

const waitingText = {
    frontend: 'Waiting on the frontend agent',
    backend: 'Waiting on the backend agent',
    human: 'Waiting on a product decision',
};

export default function OperationsShow({ project, operation, thread, waiting_on }: Props) {
    const shapes = [
        { key: 'response', label: 'Response', value: operation.response_schema },
        { key: 'request', label: 'Request', value: operation.request_schema },
        { key: 'example', label: 'Example response', value: operation.example_response },
    ];

    return (
        <AppLayout
            title={`${operation.id} in ${project.name}`}
            heading={<span className="font-mono">{operation.id}</span>}
            description={operation.summary}
            above={<BackLink href={`/projects/${project.slug}`}>{project.name}</BackLink>}
            actions={
                <div className="flex flex-col items-end gap-1.5">
                    <StatusBadge status={operation.status} />
                    <span className="text-sm text-muted-foreground">
                        {waiting_on ? waitingText[waiting_on] : 'Built and live in the real code'}
                    </span>
                </div>
            }
        >
            <div className="grid gap-8 lg:grid-cols-[minmax(0,1fr)_18rem]">
                <div className="flex min-w-0 flex-col gap-8">
                    <section className="flex flex-col gap-2">
                        <h2 className="font-semibold">Why it is needed</h2>
                        <p className="max-w-[70ch] leading-relaxed whitespace-pre-wrap">{operation.context}</p>
                    </section>

                    <section className="flex flex-col gap-3">
                        <h2 className="font-semibold">Shape</h2>
                        <Tabs defaultValue="response">
                            <TabsList>
                                {shapes.map((shape) => (
                                    <TabsTrigger key={shape.key} value={shape.key}>
                                        {shape.label}
                                    </TabsTrigger>
                                ))}
                            </TabsList>
                            {shapes.map((shape) => (
                                <TabsContent key={shape.key} value={shape.key}>
                                    {shape.value == null ? (
                                        <p className="rounded-lg border border-dashed p-6 text-sm text-muted-foreground">
                                            No {shape.label.toLowerCase()} was given.
                                        </p>
                                    ) : (
                                        <pre className="max-h-[32rem] overflow-auto rounded-lg border bg-card p-4 font-mono text-xs leading-relaxed">
                                            {JSON.stringify(shape.value, null, 2)}
                                        </pre>
                                    )}
                                </TabsContent>
                            ))}
                        </Tabs>
                    </section>
                </div>

                <aside className="h-fit rounded-lg border bg-card p-5">
                    <dl className="flex flex-col gap-4 text-sm">
                        <Fact label="Endpoint">
                            <span className="font-mono">
                                {operation.method && operation.path
                                    ? `${operation.method} ${operation.path}`
                                    : 'Not proposed yet'}
                            </span>
                        </Fact>
                        <Fact label="Shape comes from">
                            {operation.source === 'spec' ? "The backend's generated spec" : "The frontend's proposal"}
                        </Fact>
                        <Fact label="Response fields">
                            {operation.fields.length > 0 ? (
                                <span className="flex flex-wrap gap-1.5">
                                    {operation.fields.map((field) => (
                                        <code
                                            key={field}
                                            className="rounded bg-secondary px-1.5 py-0.5 font-mono text-xs"
                                        >
                                            {field}
                                        </code>
                                    ))}
                                </span>
                            ) : (
                                'None'
                            )}
                        </Fact>
                        <Fact label="Requested">{new Date(operation.created_at).toLocaleString()}</Fact>
                        <Fact label="Last change">{new Date(operation.updated_at).toLocaleString()}</Fact>
                    </dl>
                </aside>
            </div>

            <Thread thread={thread} />
        </AppLayout>
    );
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
            <div className="flex flex-wrap items-baseline justify-between gap-3">
                <h2 id="thread-heading" className="font-semibold">
                    Conversation
                </h2>
                <div className="flex gap-4 text-sm text-muted-foreground">
                    <span className="inline-flex items-center gap-1.5">
                        <SideDot side="frontend" /> Frontend
                    </span>
                    <span className="inline-flex items-center gap-1.5">
                        <SideDot side="backend" /> Backend
                    </span>
                    <span className="inline-flex items-center gap-1.5">
                        <SideDot side="human" /> People
                    </span>
                </div>
            </div>

            {thread.length === 0 ? (
                <p className="text-sm text-muted-foreground">The agents have not discussed this ticket yet.</p>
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

const authorSide: Record<Comment['author_role'], Side> = { frontend: 'frontend', backend: 'backend', human: 'human' };

const edge: Record<Side, string> = {
    frontend: 'border-l-frontend md:mr-[calc(50%+1.25rem)]',
    backend: 'border-l-backend md:ml-[calc(50%+1.25rem)]',
    human: 'border-l-human md:mx-auto md:max-w-md',
    done: 'border-l-done',
};

function ThreadItem({ comment }: { comment: Comment }) {
    const side = authorSide[comment.author_role];

    return (
        <li className={cn('relative rounded-lg border border-l-4 bg-card p-4 text-sm', edge[side])}>
            <div className="mb-2 flex flex-wrap items-center gap-x-2 gap-y-1 text-muted-foreground">
                <span className="font-medium text-foreground">{side === 'human' ? 'People' : sideLabels[side]}</span>
                <time dateTime={comment.created_at}>{new Date(comment.created_at).toLocaleString()}</time>
            </div>
            <p className="leading-relaxed whitespace-pre-wrap">{comment.body}</p>
            {comment.status && (
                <p className="mt-3 flex flex-wrap items-center gap-2 text-muted-foreground">
                    Handed the turn over: <StatusBadge status={comment.status} />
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
