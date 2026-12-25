import { cn } from '@/lib/utils';

const pitch = 10;

/**
 * Progress drawn as a zipper: the frontend's teeth and the backend's teeth
 * mesh up to the slider, and hang open after it.
 */
export default function ZipperTrack({
    progress,
    teeth,
    className,
}: {
    progress: number;
    teeth: number;
    className?: string;
}) {
    const closed = Math.round(Math.min(1, Math.max(0, progress)) * teeth);
    const slider = Math.max(4, Math.min(closed * pitch, teeth * pitch - 5));

    return (
        <svg viewBox={`0 0 ${teeth * pitch} 32`} aria-hidden="true" className={cn('h-auto w-full', className)}>
            {Array.from({ length: teeth }, (_, i) => {
                const gap = i < closed ? 0 : Math.min(7, (i - closed + 1) * 1.4);

                return (
                    <g key={i} opacity={i < closed ? 1 : 0.4}>
                        <rect
                            x={i * pitch}
                            y={9 - gap}
                            width="4"
                            height="9"
                            rx="1"
                            style={{ fill: 'var(--side-frontend)' }}
                        />
                        <rect
                            x={i * pitch + 5}
                            y={14 + gap}
                            width="4"
                            height="9"
                            rx="1"
                            style={{ fill: 'var(--side-backend)' }}
                        />
                    </g>
                );
            })}
            <rect x={slider - 4} y="5" width="9" height="22" rx="3" style={{ fill: 'var(--foreground)' }} />
        </svg>
    );
}
