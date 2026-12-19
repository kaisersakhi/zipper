import { Form, Link, usePage } from '@inertiajs/react';
import { UserPlusIcon } from 'lucide-react';

import { Button } from '@/components/ui/button';
import { Checkbox } from '@/components/ui/checkbox';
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
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import AppLayout from '@/layouts/AppLayout';
import type { SharedProps, User } from '@/types';

interface Invitation {
    id: number;
    email: string;
    admin: boolean;
    accepted_at: string | null;
    created_at: string;
    invited_by?: User | null;
}

export default function Invitations({ invitations }: { invitations: Invitation[] }) {
    const me = usePage<SharedProps>().props.auth.user;

    return (
        <AppLayout
            title="Invite list"
            description="Only these Google accounts can sign in. Removing someone signs them out on their next page load."
        >
            <Form
                action="/admin/invitations"
                method="post"
                resetOnSuccess
                transform={(data) => ({ ...data, admin: data.admin === 'on' })}
                className="flex flex-wrap items-start gap-4 rounded-lg border bg-card p-5"
            >
                {({ errors, processing }) => (
                    <>
                        <div className="flex min-w-64 grow flex-col gap-2">
                            <Label htmlFor="invite-email">Google email</Label>
                            <Input id="invite-email" type="email" name="email" required placeholder="name@gmail.com" />
                            {errors.email && <p className="text-sm text-destructive">{errors.email}</p>}
                        </div>
                        <div className="mt-[30px] flex items-center gap-2">
                            <Checkbox id="invite-admin" name="admin" />
                            <Label htmlFor="invite-admin" className="font-normal">
                                Can manage the invite list and projects
                            </Label>
                        </div>
                        <Button type="submit" disabled={processing} className="mt-[22px]">
                            <UserPlusIcon />
                            Add to list
                        </Button>
                    </>
                )}
            </Form>

            <div className="overflow-hidden rounded-lg border bg-card">
                <Table>
                    <TableHeader>
                        <TableRow>
                            <TableHead className="pl-5">Email</TableHead>
                            <TableHead>Role</TableHead>
                            <TableHead>Signed in</TableHead>
                            <TableHead>Added by</TableHead>
                            <TableHead className="pr-5" />
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {invitations.map((invitation) => (
                            <TableRow key={invitation.id}>
                                <TableCell className="py-3 pl-5 font-medium">{invitation.email}</TableCell>
                                <TableCell className="py-3">{invitation.admin ? 'Admin' : 'Member'}</TableCell>
                                <TableCell className="py-3 text-muted-foreground">
                                    {invitation.accepted_at
                                        ? new Date(invitation.accepted_at).toLocaleDateString()
                                        : 'Not yet'}
                                </TableCell>
                                <TableCell className="py-3 text-muted-foreground">
                                    {invitation.invited_by?.email ?? 'Console'}
                                </TableCell>
                                <TableCell className="py-3 pr-5 text-right">
                                    {invitation.email !== me?.email && <RemoveDialog invitation={invitation} />}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </div>
        </AppLayout>
    );
}

function RemoveDialog({ invitation }: { invitation: Invitation }) {
    return (
        <Dialog>
            <DialogTrigger asChild>
                <Button variant="ghost" size="sm" className="text-destructive hover:text-destructive">
                    Remove
                </Button>
            </DialogTrigger>
            <DialogContent>
                <DialogHeader>
                    <DialogTitle>Remove {invitation.email}?</DialogTitle>
                    <DialogDescription>
                        They are signed out on their next page load and cannot sign in again unless they are added back.
                    </DialogDescription>
                </DialogHeader>
                <DialogFooter>
                    <DialogClose asChild>
                        <Button variant="outline">Keep them</Button>
                    </DialogClose>
                    <Button variant="destructive" asChild>
                        <Link href={`/admin/invitations/${invitation.id}`} method="delete" as="button">
                            Remove from list
                        </Link>
                    </Button>
                </DialogFooter>
            </DialogContent>
        </Dialog>
    );
}
