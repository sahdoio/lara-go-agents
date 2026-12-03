import type { TaskStatus } from '../types';

export const statusLabels: Record<TaskStatus, string> = {
    todo: 'To do',
    in_progress: 'In progress',
    done: 'Done',
};

const badges: Record<TaskStatus, string> = {
    todo: 'bg-zinc-100 text-zinc-700 ring-zinc-200',
    in_progress: 'bg-sky-50 text-sky-700 ring-sky-200',
    done: 'bg-emerald-50 text-emerald-700 ring-emerald-200',
};

export default function TaskStatusBadge({ status }: { status: TaskStatus }) {
    return (
        <span className={`rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap ring-1 ${badges[status]}`}>
            {statusLabels[status]}
        </span>
    );
}
