import { ago, duration, fullDate } from '@/lib/dates';

/** A date in relative words, with the exact time on hover. */
export default function When({ date, as = 'ago' }: { date: string; as?: 'ago' | 'duration' }) {
    return (
        <time dateTime={date} title={fullDate(date)}>
            {as === 'ago' ? ago(date) : duration(date)}
        </time>
    );
}
