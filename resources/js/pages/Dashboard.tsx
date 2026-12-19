import { usePage } from '@inertiajs/react';

import AppLayout from '@/layouts/AppLayout';
import type { SharedProps } from '@/types';

export default function Dashboard() {
    const user = usePage<SharedProps>().props.auth.user;

    return (
        <AppLayout title="Dashboard">
            <p className="text-sm text-[#706f6c]">
                Signed in as {user?.name}. Product decisions raised by the agents will appear here.
            </p>
        </AppLayout>
    );
}
