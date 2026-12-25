import { Form, Link, usePage } from '@inertiajs/react';
import { KeyRoundIcon } from 'lucide-react';
import { useState } from 'react';

import BackLink from '@/components/BackLink';
import CopyButton from '@/components/CopyButton';
import ProjectTabs from '@/components/ProjectTabs';
import { SideDot } from '@/components/StatusBadge';
import When from '@/components/When';
import { Button } from '@/components/ui/button';
import {
    Dialog,
    DialogClose,
    DialogContent,
    DialogDescription,
    DialogFooter,
    DialogHeader,
    DialogTitle,
    DialogTrigger,
} from '@/components/ui/dialog';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/AppLayout';
import { agentPrompt } from '@/lib/agentPrompt';
import type { AgentRole, APIKey, Project, SharedProps } from '@/types';

interface Props {
    project: Project;
    keys: APIKey[];
    mcp_url: string;
}

interface NewKey {
    name: string;
    role: AgentRole;
    token: string;
}

function isNewKey(value: unknown): value is NewKey {
    return typeof value === 'object' && value !== null && 'token' in value && 'role' in value;
}

export default function ProjectsAgents({ project, keys, mcp_url }: Props) {
    const { props, flash } = usePage<SharedProps>();
    const user = props.auth.user;
    const newKey = isNewKey(flash.new_key) ? flash.new_key : null;

    return (
        <AppLayout
            title={`${project.name} agents`}
            heading={project.name}
            above={<BackLink href="/projects">Projects</BackLink>}
            description="Give each coding agent its own key. The key decides which project it works in and which side it plays."
        >
            <ProjectTabs project={project} current="agents" />

            {newKey && <NewKeyPanel project={project} newKey={newKey} mcpUrl={mcp_url} />}

            <section className="flex flex-col gap-4 rounded-lg border bg-card p-5">
                <div className="flex flex-col gap-1">
                    <h2 className="font-semibold">Connect an agent</h2>
                    <p className="text-sm text-muted-foreground">
                        Create a key, then paste the prompt you get into the agent working in that repository. It sets
                        itself up from there.
                    </p>
                </div>
                <Form
                    action={`/projects/${project.slug}/api-keys`}
                    method="post"
                    resetOnSuccess
                    className="flex flex-wrap items-start gap-3"
                >
                    {({ errors, processing }) => (
                        <>
                            <div className="flex min-w-56 grow flex-col gap-2">
                                <Label htmlFor="key-name">Name</Label>
                                <Input id="key-name" name="name" required placeholder="Kaiser's frontend agent" />
                                {errors.name && <p className="text-sm text-destructive">{errors.name}</p>}
                            </div>
                            <div className="flex flex-col gap-2">
                                <Label htmlFor="key-role">Side</Label>
                                <Select name="role" defaultValue="frontend">
                                    <SelectTrigger id="key-role" className="w-40">
                                        <SelectValue />
                                    </SelectTrigger>
                                    <SelectContent>
                                        <SelectItem value="frontend">
                                            <SideDot side="frontend" /> Frontend
                                        </SelectItem>
                                        <SelectItem value="backend">
                                            <SideDot side="backend" /> Backend
                                        </SelectItem>
                                    </SelectContent>
                                </Select>
                                {errors.role && <p className="text-sm text-destructive">{errors.role}</p>}
                            </div>
                            <Button type="submit" disabled={processing} className="mt-[22px]">
                                <KeyRoundIcon />
                                Create key
                            </Button>
                        </>
                    )}
                </Form>
            </section>

            <section className="flex flex-col gap-3">
                <h2 className="font-semibold">Keys</h2>
                {keys.length === 0 ? (
                    <p className="text-sm text-muted-foreground">No agents are connected to this project yet.</p>
                ) : (
                    <div className="overflow-hidden rounded-lg border bg-card">
                        <Table>
                            <TableHeader>
                                <TableRow>
                                    <TableHead className="pl-5">Name</TableHead>
                                    <TableHead>Side</TableHead>
                                    <TableHead>Created by</TableHead>
                                    <TableHead>Created</TableHead>
                                    <TableHead>Last used</TableHead>
                                    <TableHead className="pr-5" />
                                </TableRow>
                            </TableHeader>
                            <TableBody>
                                {keys.map((key) => (
                                    <TableRow key={key.id}>
                                        <TableCell className="py-3 pl-5 font-medium">{key.name}</TableCell>
                                        <TableCell className="py-3">
                                            <span className="inline-flex items-center gap-2 capitalize">
                                                {key.role !== 'human' && <SideDot side={key.role} />}
                                                {key.role}
                                            </span>
                                        </TableCell>
                                        <TableCell className="py-3 text-muted-foreground">
                                            {key.created_by?.email ?? 'Console'}
                                        </TableCell>
                                        <TableCell className="py-3 text-muted-foreground">
                                            <When date={key.created_at} />
                                        </TableCell>
                                        <TableCell className="py-3 text-muted-foreground">
                                            {key.last_used_at ? <When date={key.last_used_at} /> : 'Never'}
                                        </TableCell>
                                        <TableCell className="py-3 pr-5 text-right">
                                            {(user?.admin || key.created_by_id === user?.id) && (
                                                <RevokeDialog project={project} apiKey={key} />
                                            )}
                                        </TableCell>
                                    </TableRow>
                                ))}
                            </TableBody>
                        </Table>
                    </div>
                )}
            </section>
        </AppLayout>
    );
}

function NewKeyPanel({ project, newKey, mcpUrl }: { project: Project; newKey: NewKey; mcpUrl: string }) {
    const [showToken, setShowToken] = useState(false);
    const prompt = agentPrompt({ projectName: project.name, role: newKey.role, mcpUrl, token: newKey.token });

    return (
        <section
            aria-labelledby="new-key-heading"
            className="flex flex-col gap-4 rounded-lg border-2 border-human/50 bg-card p-5"
        >
            <div className="flex flex-wrap items-start justify-between gap-3">
                <div className="flex flex-col gap-1">
                    <h2 id="new-key-heading" className="font-semibold">
                        Paste this into your {newKey.role} agent
                    </h2>
                    <p className="text-sm text-muted-foreground">
                        The key for {newKey.name} is in the prompt. Copy it now: it is shown only once, and leaving this
                        page hides it for good.
                    </p>
                </div>
                <CopyButton text={prompt} label="Copy prompt" />
            </div>
            <pre className="max-h-80 overflow-auto rounded-md bg-background p-4 font-mono text-xs leading-relaxed whitespace-pre-wrap">
                {prompt}
            </pre>
            <div className="flex flex-wrap items-center gap-3 text-sm">
                <Button type="button" variant="ghost" size="sm" onClick={() => setShowToken((s) => !s)}>
                    {showToken ? 'Hide key' : 'Show only the key'}
                </Button>
                {showToken && (
                    <>
                        <code className="rounded bg-background px-2 py-1 font-mono">{newKey.token}</code>
                        <CopyButton text={newKey.token} label="Copy key" />
                    </>
                )}
            </div>
        </section>
    );
}

function RevokeDialog({ project, apiKey }: { project: Project; apiKey: APIKey }) {
    return (
        <Dialog>
            <DialogTrigger asChild>
                <Button variant="ghost" size="sm" className="text-destructive hover:text-destructive">
                    Revoke
                </Button>
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Revoke {apiKey.name}?</DialogTitle>
                    <DialogDescription>
                        Any agent using this key loses access to {project.name} immediately. Its tickets and comments
                        stay.
                    </DialogDescription>
                </DialogHeader>
                <DialogFooter>
                    <DialogClose asChild>
                        <Button variant="outline">Keep key</Button>
                    </DialogClose>
                    <Button variant="destructive" asChild>
                        <Link href={`/projects/${project.slug}/api-keys/${apiKey.id}`} method="delete" as="button">
                            Revoke key
                        </Link>
                    </Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    );
}
