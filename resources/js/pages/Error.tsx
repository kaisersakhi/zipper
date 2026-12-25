import { Head, Link } from '@inertiajs/react';

import { Wordmark } from '@/components/ZipperMark';
import { Button } from '@/components/ui/button';

interface Props {
    error: {
        status: number;
        message: string;
    };
}

const explanations: Record<number, string> = {
    403: 'You do not have access to this page. Ask an admin if you need it.',
    404: 'This page does not exist, or it has been removed.',
    500: 'Something broke on our side. Try again in a moment.',
};

export default function Error({ error }: Props) {
    return (
        <div className="grid min-h-screen place-items-center px-6">
            <Head title={error.message} />
            <main className="flex w-full max-w-sm flex-col items-start gap-6">
                <Wordmark name="zipper" className="text-lg" />
                <div className="flex flex-col gap-2">
                    <h1 className="text-2xl font-semibold tracking-tight">{error.message}</h1>
                    <p className="text-muted-foreground">{explanations[error.status] ?? `Error ${error.status}.`}</p>
                </div>
                <Button asChild>
                    <Link href="/projects">Go to projects</Link>
                </Button>
            </main>
        </div>
    );
}
