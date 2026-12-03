export interface User {
    id: number;
    name: string;
    email: string;
    email_verified_at: string | null;
    created_at: string;
    updated_at: string;
}

export type NotificationStatus = 'pending' | 'sent' | 'failed';

export interface Notification {
    id: number;
    user_id: number;
    type: string;
    channel: string;
    status: NotificationStatus;
    body: string | null;
    error: string | null;
    sent_at: string | null;
    created_at: string;
    updated_at: string;
    user?: User;
}

export interface Project {
    id: number;
    name: string;
    description: string | null;
    tasks_count?: number;
    created_at?: string;
}

export type TaskStatus = 'todo' | 'in_progress' | 'done';

export interface Task {
    id: number;
    project_id: number;
    assignee_id: number | null;
    title: string;
    description: string | null;
    status: TaskStatus;
    due_on: string | null;
    project?: Project;
    assignee?: User;
}

export interface ChatMessage {
    id: number;
    role: 'user' | 'assistant';
    content: string;
    tools: string[] | null;
    tool_results: ToolResult[] | null;
    created_at: string;
}

export interface ToolResult {
    name: string;
    result: unknown;
}

export interface Conversation {
    id: number;
    title: string;
    updated_at: string;
    messages?: ChatMessage[];
}

export interface PaginationLink {
    url: string | null;
    label: string;
    page?: number;
    active: boolean;
}

export interface Paginated<T> {
    data: T[];
    links: PaginationLink[];
    current_page: number;
    last_page: number;
    from: number | null;
    to: number | null;
    total: number;
}

declare module '@inertiajs/core' {
    export interface InertiaConfig {
        flashDataType: {
            toast?: string;
        };
        sharedPageProps: {
            name: string;
            auth: { user: User | null };
        };
    }
}
