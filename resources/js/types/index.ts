export interface User {
    id: number;
    name: string;
    email: string;
    admin: boolean;
}

export interface SharedProps {
    name: string;
    auth: { user: User | null };
    [key: string]: unknown;
}

export type Status = 'requested' | 'needs_frontend' | 'needs_decision' | 'agreed' | 'building' | 'done';

export interface Project {
    id: number;
    name: string;
    slug: string;
    operations_count?: number;
    status_counts?: Partial<Record<Status, number>>;
    last_change_at?: string;
    created_at: string;
}

export interface OperationEntry {
    id: string;
    status: Status;
    method: string | null;
    path: string | null;
    summary: string;
    fields: string[];
    created_at: string;
    updated_at: string;
}

export interface Operation extends Omit<OperationEntry, 'fields'> {
    context: string;
    request_schema: unknown;
    response_schema: unknown;
    example_response: unknown;
    fields: string[];
    source: 'proposed' | 'spec';
}

export interface Comment {
    id: number;
    author_role: 'frontend' | 'backend' | 'human';
    kind: 'comment' | 'proposal';
    body: string;
    status: Status | null;
    proposed_schema: unknown;
    created_at: string;
}

export type AgentRole = 'frontend' | 'backend';

export interface APIKey {
    id: number;
    name: string;
    role: AgentRole | 'human';
    last_used_at: string | null;
    created_at: string;
    created_by_id: number | null;
    created_by?: User | null;
}
