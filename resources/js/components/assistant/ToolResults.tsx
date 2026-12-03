import { Link } from '@inertiajs/react';
import type { ReactNode } from 'react';

import type { Project, Task, ToolResult, User } from '../../types';
import TaskStatusBadge from '../TaskStatusBadge';

// Every tool's result has a view here, so the chat shows the real data
// instead of relying on the model to repeat it.
const views: Record<string, (result: unknown) => ReactNode> = {
    list_tasks: (result) => <TaskTable tasks={result as Task[]} />,
    create_task: (result) => <TaskCard task={result as Task} heading="Task created" />,
    update_task_status: (result) => <TaskCard task={result as Task} heading="Status updated" />,
    assign_task: (result) => <TaskCard task={result as Task} heading="Task assigned" />,
    list_projects: (result) => <ProjectList projects={result as Project[]} />,
    create_project: (result) => <ProjectCard project={result as Project} />,
    list_users: (result) => <UserList users={result as User[]} />,
};

// Lookups the model makes to find IDs are folded away so they don't crowd the answer.
const lookups = new Set(['list_projects', 'list_users']);

export default function ToolResults({ results }: { results: ToolResult[] }) {
    const shown = results.filter((item) => !isFailure(item.result));
    const failures = results.filter((item) => isFailure(item.result));
    const main = shown.filter((item) => !lookups.has(item.name));
    const folded = main.length > 0 ? shown.filter((item) => lookups.has(item.name)) : [];
    const visible = main.length > 0 ? main : shown;

    return (
        <div className="flex w-full flex-col gap-2">
            {visible.map((item, index) => (
                <ResultView key={index} item={item} />
            ))}

            {folded.length > 0 && (
                <details className="text-xs text-zinc-500">
                    <summary className="cursor-pointer select-none">
                        Looked up {folded.map((item) => label(item.name)).join(', ')}
                    </summary>
                    <div className="mt-2 flex flex-col gap-2">
                        {folded.map((item, index) => (
                            <ResultView key={index} item={item} />
                        ))}
                    </div>
                </details>
            )}

            {failures.map((item, index) => (
                <span key={index} className="text-xs text-amber-700">
                    ⚠ {item.name} failed: {failureMessage(item.result)}
                </span>
            ))}
        </div>
    );
}

function ResultView({ item }: { item: ToolResult }) {
    const view = views[item.name];

    return view ? <>{view(item.result)}</> : <GenericResult result={item.result} />;
}

function isFailure(result: unknown): boolean {
    return typeof result === 'object' && result !== null && ('error' in result || 'validation_errors' in result);
}

function failureMessage(result: unknown): string {
    const failure = result as { error?: string; validation_errors?: Record<string, string[]> };
    if (failure.validation_errors) {
        return Object.entries(failure.validation_errors)
            .map(([field, messages]) => `${field.replaceAll('_', ' ')} ${messages.join(', ')}`)
            .join('; ');
    }

    return failure.error ?? 'unknown error';
}

function label(name: string): string {
    return name.replace(/^list_/, '').replaceAll('_', ' ');
}

function localToday(): string {
    const now = new Date();
    const month = String(now.getMonth() + 1).padStart(2, '0');
    const day = String(now.getDate()).padStart(2, '0');

    return `${now.getFullYear()}-${month}-${day}`;
}

function Card({ children }: { children: ReactNode }) {
    return (
        <div className="overflow-hidden rounded-xl border border-zinc-200 bg-white text-sm shadow-xs">{children}</div>
    );
}

function Empty({ children }: { children: ReactNode }) {
    return (
        <Card>
            <p className="px-4 py-3 text-zinc-500">{children}</p>
        </Card>
    );
}

function DueDate({ task, today }: { task: Task; today: string }) {
    const overdue = task.status !== 'done' && task.due_on !== null && task.due_on < today;

    return (
        <span className={overdue ? 'font-medium text-red-600' : 'text-zinc-500'}>
            {task.due_on ?? '—'}
            {overdue && ' (overdue)'}
        </span>
    );
}

function TaskTable({ tasks }: { tasks: Task[] }) {
    if (!Array.isArray(tasks) || tasks.length === 0) {
        return <Empty>No tasks found.</Empty>;
    }

    const today = localToday();

    return (
        <Card>
            <table className="w-full text-left">
                <thead className="bg-zinc-50 text-xs text-zinc-500">
                    <tr>
                        <th className="px-3 py-2 font-medium">#</th>
                        <th className="px-3 py-2 font-medium">Task</th>
                        <th className="px-3 py-2 font-medium">Project</th>
                        <th className="px-3 py-2 font-medium">Assignee</th>
                        <th className="px-3 py-2 font-medium">Status</th>
                        <th className="px-3 py-2 font-medium">Due</th>
                    </tr>
                </thead>
                <tbody className="divide-y divide-zinc-100">
                    {tasks.map((task) => (
                        <tr key={task.id}>
                            <td className="px-3 py-2 text-zinc-400">{task.id}</td>
                            <td className="px-3 py-2 font-medium">{task.title}</td>
                            <td className="px-3 py-2">{task.project?.name ?? '—'}</td>
                            <td className="px-3 py-2">{task.assignee?.name ?? '—'}</td>
                            <td className="px-3 py-2">
                                <TaskStatusBadge status={task.status} />
                            </td>
                            <td className="px-3 py-2 whitespace-nowrap">
                                <DueDate task={task} today={today} />
                            </td>
                        </tr>
                    ))}
                </tbody>
            </table>
            <div className="border-t border-zinc-100 bg-zinc-50 px-3 py-1.5 text-xs text-zinc-500">
                {tasks.length} task{tasks.length === 1 ? '' : 's'} ·{' '}
                <Link href="/tasks" className="underline-offset-2 hover:underline">
                    open Tasks
                </Link>
            </div>
        </Card>
    );
}

function TaskCard({ task, heading }: { task: Task; heading: string }) {
    return (
        <Card>
            <div className="flex items-start justify-between gap-4 px-4 py-3">
                <div className="flex flex-col gap-1">
                    <span className="text-xs font-medium tracking-wide text-emerald-700 uppercase">{heading}</span>
                    <span className="font-medium">
                        <span className="text-zinc-400">#{task.id}</span> {task.title}
                    </span>
                    {task.description && <span className="text-zinc-600">{task.description}</span>}
                    <span className="text-xs">
                        Due <DueDate task={task} today={localToday()} />
                        {task.assignee && <> · Assigned to {task.assignee.name}</>}
                    </span>
                </div>
                <TaskStatusBadge status={task.status} />
            </div>
        </Card>
    );
}

function ProjectList({ projects }: { projects: Project[] }) {
    if (!Array.isArray(projects) || projects.length === 0) {
        return <Empty>No projects found.</Empty>;
    }

    return (
        <Card>
            <ul className="divide-y divide-zinc-100">
                {projects.map((project) => (
                    <li key={project.id} className="flex items-baseline gap-2 px-3 py-2">
                        <span className="text-zinc-400">#{project.id}</span>
                        <Link href={`/tasks?project_id=${project.id}`} className="font-medium hover:underline">
                            {project.name}
                        </Link>
                        {project.description && <span className="truncate text-zinc-500">{project.description}</span>}
                    </li>
                ))}
            </ul>
        </Card>
    );
}

function ProjectCard({ project }: { project: Project }) {
    return (
        <Card>
            <div className="flex flex-col gap-1 px-4 py-3">
                <span className="text-xs font-medium tracking-wide text-emerald-700 uppercase">Project created</span>
                <span className="font-medium">
                    <span className="text-zinc-400">#{project.id}</span> {project.name}
                </span>
                {project.description && <span className="text-zinc-600">{project.description}</span>}
            </div>
        </Card>
    );
}

function UserList({ users }: { users: User[] }) {
    if (!Array.isArray(users) || users.length === 0) {
        return <Empty>No people found.</Empty>;
    }

    return (
        <Card>
            <ul className="divide-y divide-zinc-100">
                {users.map((user) => (
                    <li key={user.id} className="flex items-baseline gap-2 px-3 py-2">
                        <span className="text-zinc-400">#{user.id}</span>
                        <span className="font-medium">{user.name}</span>
                        <span className="text-zinc-500">{user.email}</span>
                    </li>
                ))}
            </ul>
        </Card>
    );
}

// GenericResult renders a tool without its own view as a readable list of fields.
function GenericResult({ result }: { result: unknown }) {
    const rows = Array.isArray(result) ? result : [result];

    return (
        <Card>
            <div className="divide-y divide-zinc-100">
                {rows.map((row, index) => (
                    <dl key={index} className="grid grid-cols-[max-content_1fr] gap-x-4 gap-y-1 px-4 py-3">
                        {typeof row === 'object' && row !== null ? (
                            Object.entries(row).map(([key, value]) => (
                                <div key={key} className="contents">
                                    <dt className="text-zinc-500">{key.replaceAll('_', ' ')}</dt>
                                    <dd className="break-words">{formatValue(value)}</dd>
                                </div>
                            ))
                        ) : (
                            <dd className="col-span-2">{formatValue(row)}</dd>
                        )}
                    </dl>
                ))}
            </div>
        </Card>
    );
}

function formatValue(value: unknown): string {
    if (value === null || value === undefined || value === '') {
        return '—';
    }
    if (typeof value === 'object') {
        const named = value as { name?: unknown; title?: unknown };
        const label = named.name ?? named.title;
        return typeof label === 'string' ? label : JSON.stringify(value);
    }

    return typeof value === 'string' ? value : JSON.stringify(value);
}
