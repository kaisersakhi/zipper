import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table';
import { isList, schemaFields } from '@/lib/schemaFields';

/** A JSON Schema as a list of fields in plain words, with the original one click away. */
export default function SchemaFields({ schema }: { schema: unknown }) {
    const fields = schemaFields(schema);

    if (fields.length === 0) {
        return <RawJSON value={schema} />;
    }

    return (
        <div className="flex flex-col gap-3">
            {isList(schema) && <p className="text-sm text-muted-foreground">A list. Each item in it has:</p>}
            <div className="overflow-hidden rounded-lg border bg-card">
                <Table>
                    <TableHeader>
                        <TableRow className="hover:bg-transparent">
                            <TableHead className="pl-4">Field</TableHead>
                            <TableHead className="w-full pr-4">What it holds</TableHead>
                        </TableRow>
                    </TableHeader>
                    <TableBody>
                        {fields.map((field, i) => (
                            <TableRow key={i} className="hover:bg-transparent">
                                <TableCell
                                    className="py-2.5 pr-6 align-top font-mono"
                                    style={{ paddingLeft: `${1 + field.depth * 1.25}rem` }}
                                >
                                    {field.name}
                                </TableCell>
                                <TableCell className="py-2.5 pr-4 align-top whitespace-normal">
                                    {field.type}
                                    {field.notes.map((note) => (
                                        <div key={note} className="text-muted-foreground">
                                            {note}
                                        </div>
                                    ))}
                                </TableCell>
                            </TableRow>
                        ))}
                    </TableBody>
                </Table>
            </div>
            <details className="text-sm">
                <summary className="w-fit cursor-pointer rounded-sm text-muted-foreground hover:text-foreground">
                    Raw JSON Schema
                </summary>
                <div className="mt-3">
                    <RawJSON value={schema} />
                </div>
            </details>
        </div>
    );
}

export function RawJSON({ value }: { value: unknown }) {
    return (
        <pre
            tabIndex={0}
            className="max-h-[32rem] overflow-auto rounded-lg border bg-card p-4 font-mono text-xs leading-relaxed"
        >
            {JSON.stringify(value, null, 2)}
        </pre>
    );
}
