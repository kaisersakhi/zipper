import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';

interface Props<K extends string> {
    label: string;
    value: K;
    options: Record<K, { label: string }>;
    onChange: (value: K) => void;
}

/** A select that shows its own label, such as "Sort: Newest first". */
export default function OptionSelect<K extends string>({ label, value, options, onChange }: Props<K>) {
    return (
        <Select value={value} onValueChange={(next) => onChange(next as K)}>
            <SelectTrigger
                aria-label={label}
                className="justify-start bg-card max-sm:flex-1 max-sm:gap-1 max-sm:px-2.5 [&>svg]:ml-auto"
            >
                <span className="text-muted-foreground">{label}:</span>
                <SelectValue />
            </SelectTrigger>
            <SelectContent position="popper" align="end">
                {(Object.keys(options) as K[]).map((key) => (
                    <SelectItem key={key} value={key}>
                        {options[key].label}
                    </SelectItem>
                ))}
            </SelectContent>
        </Select>
    );
}
