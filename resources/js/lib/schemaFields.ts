export interface SchemaField {
    name: string;
    depth: number;
    type: string;
    notes: string[];
}

type Schema = Record<string, unknown>;

function isSchema(value: unknown): value is Schema {
    return typeof value === 'object' && value !== null && !Array.isArray(value);
}

const formats: Record<string, string> = {
    date: 'date',
    'date-time': 'date and time',
    time: 'time',
    email: 'email address',
    uri: 'link',
    uuid: 'unique id',
};

const types: Record<string, string> = {
    string: 'text',
    integer: 'whole number',
    number: 'number',
    boolean: 'yes or no',
    object: 'group of fields',
};

/** Unwraps "this or null" so a nullable field reads like the field it is. */
function resolve(schema: Schema): { schema: Schema; nullable: boolean } {
    const variants = [schema.anyOf, schema.oneOf].find(Array.isArray)?.filter(isSchema) ?? [];
    const real = variants.filter((variant) => variant.type !== 'null');
    if (real.length === 1 && real[0]) {
        const inner = resolve(real[0]);

        return {
            schema: { description: schema.description, ...inner.schema },
            nullable: inner.nullable || real.length < variants.length,
        };
    }

    if (Array.isArray(schema.type)) {
        const kinds = schema.type.filter((type) => type !== 'null');

        return {
            schema: { ...schema, type: kinds.length === 1 ? kinds[0] : kinds },
            nullable: kinds.length < schema.type.length,
        };
    }

    return { schema, nullable: schema.nullable === true };
}

function typeName(schema: Schema): string {
    if (Array.isArray(schema.type)) {
        return schema.type.map((type) => types[String(type)] ?? String(type)).join(' or ');
    }
    if (schema.type === 'array' || schema.items) {
        const item = isSchema(schema.items) ? resolve(schema.items).schema : null;

        return item ? `list, each a ${typeName(item)}` : 'list';
    }
    if (typeof schema.format === 'string' && formats[schema.format]) {
        return formats[schema.format]!;
    }
    if (schema.properties) {
        return 'group of fields';
    }

    return typeof schema.type === 'string' ? (types[schema.type] ?? schema.type) : 'see raw schema';
}

function childrenOf(schema: Schema): Schema | null {
    const { schema: real } = resolve(schema);
    if (isSchema(real.properties)) return real;

    return isSchema(real.items) ? childrenOf(real.items) : null;
}

/** Flattens a JSON Schema into rows a person can read, nested fields following their parent. */
export function schemaFields(schema: unknown, depth = 0): SchemaField[] {
    const parent = isSchema(schema) ? childrenOf(schema) : null;
    if (!parent || !isSchema(parent.properties)) return [];

    const required = Array.isArray(parent.required) ? parent.required : null;

    // The server sends keys in a different order each time, so sort them to keep the list still...
    const properties = Object.entries(parent.properties).sort(([a], [b]) => a.localeCompare(b));

    return properties.flatMap(([name, value]) => {
        if (!isSchema(value)) return [];

        const { schema: field, nullable } = resolve(value);
        const notes: string[] = [];
        if (typeof field.description === 'string') notes.push(field.description);
        if (Array.isArray(field.enum)) notes.push(`One of: ${field.enum.map(String).join(', ')}`);
        if (nullable) notes.push('Can be empty');
        if (required && !required.includes(name)) notes.push('May be left out');

        return [{ name, depth, type: typeName(field), notes }, ...schemaFields(field, depth + 1)];
    });
}

export function isList(schema: unknown): boolean {
    return isSchema(schema) && resolve(schema).schema.type === 'array';
}
