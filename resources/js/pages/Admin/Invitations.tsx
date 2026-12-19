import { Form, Link, usePage } from '@inertiajs/react';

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
        <AppLayout title="Invite list">
            <p className="text-sm text-[#706f6c]">
                Only these Google accounts can sign in. Removing someone signs them out on their next page load.
            </p>

            <Form
                action="/admin/invitations"
                method="post"
                resetOnSuccess
                transform={(data) => ({ ...data, admin: data.admin === 'on' })}
                className="flex flex-wrap items-start gap-3"
            >
                {({ errors, processing }) => (
                    <>
                        <div className="flex grow flex-col gap-1">
                            <input
                                type="email"
                                name="email"
                                required
                                placeholder="name@gmail.com"
                                aria-label="Google email"
                                className="rounded-md border border-[#1b1b18]/20 px-3 py-1.5 text-sm"
                            />
                            {errors.email && <p className="text-sm text-red-700">{errors.email}</p>}
                        </div>
                        <label className="flex items-center gap-2 py-1.5 text-sm">
                            <input type="checkbox" name="admin" />
                            Admin
                        </label>
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-[#1b1b18] px-3 py-1.5 text-sm font-medium text-white hover:bg-black disabled:opacity-50"
                        >
                            Add to list
                        </button>
                    </>
                )}
            </Form>

            <table className="w-full text-left text-sm">
                <thead className="text-[#706f6c]">
                    <tr className="border-b border-[#1b1b18]/10">
                        <th className="py-2 font-normal">Email</th>
                        <th className="py-2 font-normal">Role</th>
                        <th className="py-2 font-normal">Status</th>
                        <th className="py-2 font-normal">Added by</th>
                        <th />
                    </tr>
                </thead>
                <tbody>
                    {invitations.map((invitation) => (
                        <tr key={invitation.id} className="border-b border-[#1b1b18]/10">
                            <td className="py-2">{invitation.email}</td>
                            <td className="py-2">{invitation.admin ? 'Admin' : 'Member'}</td>
                            <td className="py-2">{invitation.accepted_at ? 'Signed in' : 'Not signed in yet'}</td>
                            <td className="py-2 text-[#706f6c]">{invitation.invited_by?.email ?? 'Console'}</td>
                            <td className="py-2 text-right">
                                {invitation.email !== me?.email && (
                                    <Link
                                        href={`/admin/invitations/${invitation.id}`}
                                        method="delete"
                                        as="button"
                                        onBefore={() => confirm(`Remove ${invitation.email}? They will be signed out.`)}
                                        className="text-red-700 hover:underline"
                                    >
                                        Remove
                                    </Link>
                                )}
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
        </AppLayout>
    );
}
