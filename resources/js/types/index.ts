export interface User {
    id: number;
    name: string;
    email: string;
    admin: boolean;
}

export interface SharedProps {
    name: string;
    auth: { user: User | null };
    [key: string]: unknown;
}
