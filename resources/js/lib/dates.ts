const units = [
    ['year', 365 * 24 * 60 * 60],
    ['month', 30 * 24 * 60 * 60],
    ['week', 7 * 24 * 60 * 60],
    ['day', 24 * 60 * 60],
    ['hour', 60 * 60],
    ['minute', 60],
] as const;

function largestUnit(date: string) {
    const seconds = Math.max(0, (Date.now() - new Date(date).getTime()) / 1000);
    const unit = units.find(([, size]) => seconds >= size);

    return unit && { name: unit[0], count: Math.floor(seconds / unit[1]) };
}

/** "3 hours ago" */
export function ago(date: string): string {
    const unit = largestUnit(date);

    return unit ? new Intl.RelativeTimeFormat('en', { numeric: 'always' }).format(-unit.count, unit.name) : 'just now';
}

/** "3 hours" */
export function duration(date: string): string {
    const unit = largestUnit(date);

    return unit
        ? new Intl.NumberFormat('en', { style: 'unit', unit: unit.name, unitDisplay: 'long' }).format(unit.count)
        : 'less than a minute';
}

export function shortDate(date: string): string {
    const sameYear = new Date(date).getFullYear() === new Date().getFullYear();

    return new Date(date).toLocaleDateString('en', {
        month: 'short',
        day: 'numeric',
        year: sameYear ? undefined : 'numeric',
    });
}

export function fullDate(date: string): string {
    return new Date(date).toLocaleString('en', { dateStyle: 'medium', timeStyle: 'short' });
}

/** Whole calendar days in the reader's time zone, so 11pm yesterday is 1 even at 1am. */
export function calendarDaysSince(date: string): number {
    const midnight = (d: Date) => new Date(d.getFullYear(), d.getMonth(), d.getDate()).getTime();

    return Math.round((midnight(new Date()) - midnight(new Date(date))) / (24 * 60 * 60 * 1000));
}

/** The heading a date falls under in a list grouped by day. */
export function dayGroup(date: string): string {
    const days = calendarDaysSince(date);

    if (days <= 0) return 'Today';
    if (days === 1) return 'Yesterday';
    if (days < 7) return 'Last 7 days';
    if (days < 30) return 'Last 30 days';

    return new Date(date).toLocaleDateString('en', { month: 'long', year: 'numeric' });
}
