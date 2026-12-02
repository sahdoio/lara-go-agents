import { Link } from '@inertiajs/react';

import AppLayout from '../../layouts/AppLayout';
import type { Project, Task, TaskStatus } from '../../types';

interface Props {
    tasks: Task[];
    projects: Project[];
    filters: { project_id: number; status: TaskStatus | '' };
    today: string;
}

const statusLabels: Record<TaskStatus, string> = {
    todo: 'To do',
    in_progress: 'In progress',
    done: 'Done',
};

const badges: Record<TaskStatus, string> = {
    todo: 'bg-zinc-100 text-zinc-700 ring-zinc-200',
    in_progress: 'bg-sky-50 text-sky-700 ring-sky-200',
    done: 'bg-emerald-50 text-emerald-700 ring-emerald-200',
};

export default function Index({ tasks, projects, filters, today }: Props) {
    const query = (changes: Partial<Props['filters']>) => {
        const next = { ...filters, ...changes };
        return {
            ...(next.project_id ? { project_id: next.project_id } : {}),
            ...(next.status ? { status: next.status } : {}),
        };
    };

    return (
        <AppLayout
            title="Tasks"
            actions={
                <Link
                    href="/conversations"
                    className="rounded-md bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-700"
                >
                    Ask the assistant
                </Link>
            }
        >
            <div className="flex flex-wrap gap-6">
                <Tabs
                    items={[
                        { label: 'All projects', active: !filters.project_id, data: query({ project_id: 0 }) },
                        ...projects.map((project) => ({
                            label: project.name,
                            active: filters.project_id === project.id,
                            data: query({ project_id: project.id }),
                        })),
                    ]}
                />
                <Tabs
                    items={[
                        { label: 'Any status', active: !filters.status, data: query({ status: '' }) },
                        ...(Object.keys(statusLabels) as TaskStatus[]).map((status) => ({
                            label: statusLabels[status],
                            active: filters.status === status,
                            data: query({ status }),
                        })),
                    ]}
                />
            </div>

            <div className="overflow-hidden rounded-lg border border-zinc-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="bg-zinc-50 text-zinc-500">
                        <tr>
                            <th className="px-5 py-3 font-medium">ID</th>
                            <th className="px-5 py-3 font-medium">Task</th>
                            <th className="px-5 py-3 font-medium">Project</th>
                            <th className="px-5 py-3 font-medium">Assignee</th>
                            <th className="px-5 py-3 font-medium">Status</th>
                            <th className="px-5 py-3 font-medium">Due</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-zinc-100">
                        {tasks.length === 0 && (
                            <tr>
                                <td colSpan={6} className="px-5 py-8 text-center text-zinc-500">
                                    No tasks yet. Ask the assistant to create one.
                                </td>
                            </tr>
                        )}
                        {tasks.map((task) => {
                            const overdue = task.status !== 'done' && task.due_on !== null && task.due_on < today;

                            return (
                                <tr key={task.id}>
                                    <td className="px-5 py-3 text-zinc-500">{task.id}</td>
                                    <td className="px-5 py-3 font-medium">{task.title}</td>
                                    <td className="px-5 py-3">{task.project?.name}</td>
                                    <td className="px-5 py-3">{task.assignee?.name ?? '—'}</td>
                                    <td className="px-5 py-3">
                                        <span
                                            className={`rounded-full px-2 py-0.5 text-xs font-medium ring-1 ${badges[task.status]}`}
                                        >
                                            {statusLabels[task.status]}
                                        </span>
                                    </td>
                                    <td
                                        className={`px-5 py-3 ${overdue ? 'font-medium text-red-600' : 'text-zinc-500'}`}
                                    >
                                        {task.due_on ?? '—'}
                                        {overdue && ' (overdue)'}
                                    </td>
                                </tr>
                            );
                        })}
                    </tbody>
                </table>
            </div>
        </AppLayout>
    );
}

interface Tab {
    label: string;
    active: boolean;
    data: Record<string, string | number>;
}

function Tabs({ items }: { items: Tab[] }) {
    return (
        <nav className="flex flex-wrap gap-2">
            {items.map((item) => (
                <Link
                    key={item.label}
                    href="/tasks"
                    data={item.data}
                    className={`rounded-md px-3 py-1.5 text-sm font-medium ${
                        item.active
                            ? 'bg-zinc-900 text-white'
                            : 'border border-zinc-200 bg-white text-zinc-600 hover:bg-zinc-100'
                    }`}
                >
                    {item.label}
                </Link>
            ))}
        </nav>
    );
}
