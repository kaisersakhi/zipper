import { router, usePage } from '@inertiajs/react';
import { useState } from 'react';

/**
 * Keeps a list's filters in the URL, so they survive opening a ticket and
 * going back, and a filtered list can be shared as a link.
 */
export function useQueryState<T extends Record<string, string>>(defaults: T) {
    const { url } = usePage();
    const [path = '', query = ''] = url.split('?');
    const [values, setValues] = useState<T>(() => {
        const params = new URLSearchParams(query);

        return { ...defaults, ...Object.fromEntries([...params].filter(([key]) => key in defaults)) };
    });

    function update(changes: Partial<T>) {
        const next = { ...values, ...changes };
        setValues(next);

        const params = new URLSearchParams(Object.entries(next).filter(([key, value]) => value !== defaults[key]));
        const search = params.toString();
        router.replace({ url: search ? `${path}?${search}` : path, preserveState: true, preserveScroll: true });
    }

    return [values, update] as const;
}

/** Reads a value from the URL as one of the known options, ignoring anything else. */
export function optionOr<K extends string>(options: Record<K, unknown>, value: string, fallback: K): K {
    return Object.hasOwn(options, value) ? (value as K) : fallback;
}
