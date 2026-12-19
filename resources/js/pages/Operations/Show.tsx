import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import StatusBadge from '@/components/StatusBadge';
import AppLayout from '@/layouts/AppLayout';
import type { Comment, Operation, Project } from '@/types';

interface Props {
    project: Project;
    operation: Operation;
    thread: Comment[];
    waiting_on: '' | 'frontend' | 'backend' | 'human';
}

const waitingLabels = { frontend: 'the frontend agent', backend: 'the backend agent', human: 'a product decision' };

export default function OperationsShow({ project, operation, thread, waiting_on }: Props) {
    return (
        <AppLayout title={operation.id}>
            <Link href={`/projects/${project.slug}`} className="text-sm text-[#706f6c] hover:text-[#1b1b18]">
                ← {project.name}
            </Link>

            <div className="flex flex-wrap items-center gap-3 text-sm">
                <StatusBadge status={operation.status} />
                {waiting_on && <span className="text-[#706f6c]">Waiting on {waitingLabels[waiting_on]}</span>}
                <span className="text-[#706f6c]">
                    {operation.source === 'spec' ? 'Shape from the generated spec' : 'Proposed shape'}
                </span>
            </div>

            <dl className="grid grid-cols-[max-content_1fr] gap-x-6 gap-y-3 text-sm">
                <Detail label="Endpoint">
                    <span className="font-mono">
                        {operation.method && operation.path
                            ? `${operation.method} ${operation.path}`
                            : 'Not proposed yet'}
                    </span>
                </Detail>
                <Detail label="Summary">{operation.summary}</Detail>
                <Detail label="Context">
                    <p className="whitespace-pre-wrap">{operation.context}</p>
                </Detail>
                <Detail label="Fields">
                    {operation.fields.length > 0 ? (
                        <span className="font-mono">{operation.fields.join(', ')}</span>
                    ) : (
                        'None'
                    )}
                </Detail>
                <Detail label="Requested">{new Date(operation.created_at).toLocaleString()}</Detail>
                <Detail label="Last change">{new Date(operation.updated_at).toLocaleString()}</Detail>
            </dl>

            <JsonBlock title="Request schema" value={operation.request_schema} />
            <JsonBlock title="Response schema" value={operation.response_schema} />
            <JsonBlock title="Example response" value={operation.example_response} />

            <section className="flex flex-col gap-3">
                <h2 className="font-medium">Thread</h2>
                {thread.length === 0 ? (
                    <p className="text-sm text-[#706f6c]">No comments yet.</p>
                ) : (
                    <ol className="flex flex-col gap-3">
                        {thread.map((comment) => (
                            <li key={comment.id} className="rounded-md border border-[#1b1b18]/10 bg-white p-4 text-sm">
                                <div className="mb-2 flex flex-wrap items-center gap-2 text-[#706f6c]">
                                    <span className="font-medium text-[#1b1b18] capitalize">{comment.author_role}</span>
                                    <span>{new Date(comment.created_at).toLocaleString()}</span>
                                    {comment.status && (
                                        <>
                                            <span>moved it to</span>
                                            <StatusBadge status={comment.status} />
                                        </>
                                    )}
                                </div>
                                <p className="whitespace-pre-wrap">{comment.body}</p>
                                {comment.proposed_schema != null && (
                                    <pre className="mt-3 overflow-x-auto rounded bg-[#1b1b18]/5 p-3 text-xs">
                                        {JSON.stringify(comment.proposed_schema, null, 2)}
                                    </pre>
                                )}
                            </li>
                        ))}
                    </ol>
                )}
            </section>
        </AppLayout>
    );
}

function Detail({ label, children }: { label: string; children: ReactNode }) {
    return (
        <>
            <dt className="text-[#706f6c]">{label}</dt>
            <dd>{children}</dd>
        </>
    );
}

function JsonBlock({ title, value }: { title: string; value: unknown }) {
    return (
        <section className="flex flex-col gap-2">
            <h2 className="font-medium">{title}</h2>
            {value == null ? (
                <p className="text-sm text-[#706f6c]">None given.</p>
            ) : (
                <pre className="overflow-x-auto rounded-md border border-[#1b1b18]/10 bg-white p-4 text-xs">
                    {JSON.stringify(value, null, 2)}
                </pre>
            )}
        </section>
    );
}
