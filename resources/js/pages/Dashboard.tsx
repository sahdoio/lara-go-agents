import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

import AppLayout from '../layouts/AppLayout';
import type { Conversation, Notification, NotificationStatus, Task, TaskStatus, User } from '../types';

interface TaskSummary {
    todo: number;
    in_progress: number;
    done: number;
    overdue: number;
}

interface Props {
    userCount: number;
    latestUsers: User[];
    taskSummary: TaskSummary;
    myTasks: Task[];
    recentNotifications: Notification[];
    failedNotifications: number;
    recentConversations: Conversation[];
    today: string;
}

const statusSegments: { status: TaskStatus; label: string; bar: string; dot: string }[] = [
    { status: 'done', label: 'Done', bar: 'bg-emerald-500', dot: 'bg-emerald-500' },
    { status: 'in_progress', label: 'In progress', bar: 'bg-sky-500', dot: 'bg-sky-500' },
    { status: 'todo', label: 'To do', bar: 'bg-zinc-300', dot: 'bg-zinc-300' },
];

const notificationDots: Record<NotificationStatus, string> = {
    pending: 'bg-amber-400',
    sent: 'bg-emerald-500',
    failed: 'bg-rose-500',
};

export default function Dashboard({
    userCount,
    latestUsers,
    taskSummary,
    myTasks,
    recentNotifications,
    failedNotifications,
    recentConversations,
    today,
}: Props) {
    const user = usePage().props.auth.user;
    const totalTasks = taskSummary.todo + taskSummary.in_progress + taskSummary.done;
    const openTasks = taskSummary.todo + taskSummary.in_progress;
    const completion = totalTasks ? Math.round((taskSummary.done / totalTasks) * 100) : 0;

    return (
        <AppLayout
            title="Dashboard"
            actions={
                <Link
                    href="/conversations"
                    className="inline-flex items-center gap-2 rounded-lg bg-zinc-900 px-4 py-2 text-sm font-medium text-white shadow-sm transition hover:bg-zinc-700"
                >
                    <SparkIcon />
                    Ask the assistant
                </Link>
            }
        >
            <section className="relative overflow-hidden rounded-2xl bg-linear-to-br from-zinc-900 via-zinc-800 to-indigo-900 px-8 py-7 text-white shadow-sm">
                <div className="absolute -top-16 -right-16 size-56 rounded-full bg-indigo-500/20 blur-3xl" />
                <div className="relative">
                    <p className="text-sm text-zinc-300">{formatLongDate(today)}</p>
                    <h2 className="mt-1 text-2xl font-semibold">
                        {greeting()}
                        {user ? `, ${user.name.split(' ')[0]}` : ''}
                    </h2>
                    <p className="mt-2 max-w-xl text-sm text-zinc-300">
                        {myTasks.length > 0
                            ? `You have ${pluralize(myTasks.length, 'open task')} assigned to you.`
                            : 'Nothing assigned to you right now. Enjoy the calm.'}
                        {taskSummary.overdue > 0 &&
                            ` ${pluralize(taskSummary.overdue, 'task')} across the team are overdue.`}
                    </p>
                </div>
            </section>

            <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
                <StatCard label="Users" value={userCount} href="/users" icon={<UsersIcon />} tone="indigo" />
                <StatCard
                    label="Open tasks"
                    value={openTasks}
                    hint={`${taskSummary.in_progress} in progress`}
                    href="/tasks"
                    icon={<CheckIcon />}
                    tone="sky"
                />
                <StatCard
                    label="Overdue"
                    value={taskSummary.overdue}
                    hint={taskSummary.overdue ? 'Needs attention' : 'All on schedule'}
                    href="/tasks"
                    icon={<ClockIcon />}
                    tone={taskSummary.overdue ? 'rose' : 'emerald'}
                />
                <StatCard
                    label="Failed notifications"
                    value={failedNotifications}
                    hint={failedNotifications ? 'Check delivery' : 'Delivery healthy'}
                    href="/notifications"
                    icon={<BellIcon />}
                    tone={failedNotifications ? 'amber' : 'emerald'}
                />
            </div>

            <div className="grid gap-6 xl:grid-cols-3">
                <Card title="Task progress" href="/tasks" className="xl:col-span-2">
                    <div className="px-6 py-5">
                        <div className="flex items-end justify-between">
                            <div>
                                <div className="text-3xl font-semibold tabular-nums">{completion}%</div>
                                <div className="text-sm text-zinc-500">
                                    {taskSummary.done} of {totalTasks} tasks completed
                                </div>
                            </div>
                        </div>
                        <div className="mt-4 flex h-2.5 overflow-hidden rounded-full bg-zinc-100">
                            {statusSegments.map(({ status, bar }) => (
                                <div
                                    key={status}
                                    className={`${bar} transition-all`}
                                    style={{ width: totalTasks ? `${(taskSummary[status] / totalTasks) * 100}%` : 0 }}
                                />
                            ))}
                        </div>
                        <div className="mt-4 flex flex-wrap gap-x-6 gap-y-2 text-sm">
                            {statusSegments.map(({ status, label, dot }) => (
                                <Link
                                    key={status}
                                    href="/tasks"
                                    data={{ status }}
                                    className="flex items-center gap-2 text-zinc-600 hover:text-zinc-900"
                                >
                                    <span className={`size-2 rounded-full ${dot}`} />
                                    {label}
                                    <span className="font-medium text-zinc-900 tabular-nums">
                                        {taskSummary[status]}
                                    </span>
                                </Link>
                            ))}
                        </div>
                    </div>

                    <div className="border-t border-zinc-100">
                        <h3 className="px-6 pt-4 text-xs font-medium tracking-wide text-zinc-500 uppercase">
                            Assigned to you
                        </h3>
                        {myTasks.length === 0 ? (
                            <Empty>No open tasks assigned to you.</Empty>
                        ) : (
                            <ul className="divide-y divide-zinc-100 pb-1">
                                {myTasks.map((task) => (
                                    <li key={task.id} className="flex items-center gap-4 px-6 py-3 text-sm">
                                        <span
                                            className={`size-2 shrink-0 rounded-full ${
                                                task.status === 'in_progress' ? 'bg-sky-500' : 'bg-zinc-300'
                                            }`}
                                        />
                                        <div className="min-w-0 flex-1">
                                            <div className="truncate font-medium">{task.title}</div>
                                            <div className="truncate text-zinc-500">{task.project?.name}</div>
                                        </div>
                                        <DueBadge dueOn={task.due_on} today={today} />
                                    </li>
                                ))}
                            </ul>
                        )}
                    </div>
                </Card>

                <Card title="Assistant" href="/conversations">
                    <div className="px-6 py-5">
                        <p className="text-sm text-zinc-600">
                            Ask about tasks, create new ones or assign work in plain language.
                        </p>
                        <Link
                            href="/conversations"
                            className="mt-4 flex items-center gap-2 rounded-lg border border-zinc-200 px-4 py-2.5 text-sm text-zinc-500 transition hover:border-zinc-300 hover:bg-zinc-50"
                        >
                            <SparkIcon />
                            What's overdue this week?
                        </Link>
                    </div>
                    {recentConversations.length > 0 && (
                        <ul className="divide-y divide-zinc-100 border-t border-zinc-100">
                            {recentConversations.map((conversation) => (
                                <li key={conversation.id}>
                                    <Link
                                        href={`/conversations/${conversation.id}`}
                                        className="flex items-center justify-between gap-4 px-6 py-3 text-sm transition hover:bg-zinc-50"
                                    >
                                        <span className="truncate">{conversation.title}</span>
                                        <span className="shrink-0 text-xs text-zinc-400">
                                            {timeAgo(conversation.updated_at)}
                                        </span>
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>
            </div>

            <div className="grid gap-6 xl:grid-cols-2">
                <Card title="Recent notifications" href="/notifications">
                    {recentNotifications.length === 0 ? (
                        <Empty>No notifications yet.</Empty>
                    ) : (
                        <ul className="divide-y divide-zinc-100">
                            {recentNotifications.map((notification) => (
                                <li key={notification.id} className="flex items-start gap-3 px-6 py-3 text-sm">
                                    <span
                                        className={`mt-1.5 size-2 shrink-0 rounded-full ${notificationDots[notification.status]}`}
                                        title={notification.status}
                                    />
                                    <div className="min-w-0 flex-1">
                                        <div className="flex items-center justify-between gap-4">
                                            <span className="font-medium">{notification.user?.name}</span>
                                            <span className="shrink-0 text-xs text-zinc-400">
                                                {timeAgo(notification.created_at)}
                                            </span>
                                        </div>
                                        <div className="truncate text-zinc-500">
                                            {notification.body ?? notification.type.replace('_', ' ')}
                                        </div>
                                    </div>
                                </li>
                            ))}
                        </ul>
                    )}
                </Card>

                <Card title="Latest users" href="/users">
                    <ul className="divide-y divide-zinc-100">
                        {latestUsers.map((latest) => (
                            <li key={latest.id} className="flex items-center gap-3 px-6 py-3 text-sm">
                                <Avatar name={latest.name} />
                                <div className="min-w-0 flex-1">
                                    <div className="truncate font-medium">{latest.name}</div>
                                    <div className="truncate text-zinc-500">{latest.email}</div>
                                </div>
                                <span className="shrink-0 text-xs text-zinc-400">{timeAgo(latest.created_at)}</span>
                            </li>
                        ))}
                    </ul>
                </Card>
            </div>
        </AppLayout>
    );
}

const tones = {
    indigo: 'bg-indigo-50 text-indigo-600',
    sky: 'bg-sky-50 text-sky-600',
    rose: 'bg-rose-50 text-rose-600',
    amber: 'bg-amber-50 text-amber-600',
    emerald: 'bg-emerald-50 text-emerald-600',
};

function StatCard({
    label,
    value,
    hint,
    href,
    icon,
    tone,
}: {
    label: string;
    value: number;
    hint?: string;
    href: string;
    icon: ReactNode;
    tone: keyof typeof tones;
}) {
    return (
        <Link
            href={href}
            className="group rounded-xl border border-zinc-200 bg-white p-5 shadow-xs transition hover:-translate-y-0.5 hover:shadow-md"
        >
            <div className="flex items-center justify-between">
                <span className="text-sm text-zinc-500">{label}</span>
                <span className={`flex size-9 items-center justify-center rounded-lg ${tones[tone]}`}>{icon}</span>
            </div>
            <div className="mt-3 text-3xl font-semibold tabular-nums">{value}</div>
            {hint && <div className="mt-1 text-xs text-zinc-500">{hint}</div>}
        </Link>
    );
}

function Card({
    title,
    href,
    className = '',
    children,
}: {
    title: string;
    href: string;
    className?: string;
    children: ReactNode;
}) {
    return (
        <section className={`overflow-hidden rounded-xl border border-zinc-200 bg-white shadow-xs ${className}`}>
            <div className="flex items-center justify-between border-b border-zinc-100 px-6 py-4">
                <h2 className="font-medium">{title}</h2>
                <Link href={href} className="text-sm text-zinc-500 transition hover:text-zinc-900">
                    View all →
                </Link>
            </div>
            {children}
        </section>
    );
}

function Empty({ children }: { children: ReactNode }) {
    return <p className="px-6 py-8 text-center text-sm text-zinc-400">{children}</p>;
}

function Avatar({ name }: { name: string }) {
    const initials = name
        .split(' ')
        .slice(0, 2)
        .map((part) => part[0])
        .join('')
        .toUpperCase();

    return (
        <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-linear-to-br from-indigo-500 to-sky-500 text-xs font-semibold text-white">
            {initials}
        </span>
    );
}

function DueBadge({ dueOn, today }: { dueOn: string | null; today: string }) {
    if (!dueOn) {
        return <span className="text-xs text-zinc-400">No due date</span>;
    }

    const overdue = dueOn < today;
    const dueToday = dueOn === today;

    return (
        <span
            className={`shrink-0 rounded-full px-2.5 py-0.5 text-xs font-medium ring-1 ring-inset ${
                overdue
                    ? 'bg-rose-50 text-rose-700 ring-rose-200'
                    : dueToday
                      ? 'bg-amber-50 text-amber-700 ring-amber-200'
                      : 'bg-zinc-50 text-zinc-600 ring-zinc-200'
            }`}
        >
            {overdue ? 'Overdue · ' : dueToday ? 'Today' : ''}
            {!dueToday && formatShortDate(dueOn)}
        </span>
    );
}

function greeting() {
    const hour = new Date().getHours();
    if (hour < 12) return 'Good morning';
    if (hour < 18) return 'Good afternoon';
    return 'Good evening';
}

function pluralize(count: number, word: string) {
    return `${count} ${word}${count === 1 ? '' : 's'}`;
}

function parseDate(value: string) {
    return new Date(`${value.slice(0, 10)}T00:00:00`);
}

function formatLongDate(value: string) {
    return parseDate(value).toLocaleDateString(undefined, { weekday: 'long', month: 'long', day: 'numeric' });
}

function formatShortDate(value: string) {
    return parseDate(value).toLocaleDateString(undefined, { month: 'short', day: 'numeric' });
}

function timeAgo(value: string) {
    const seconds = Math.round((Date.now() - new Date(value).getTime()) / 1000);
    const units: [Intl.RelativeTimeFormatUnit, number][] = [
        ['day', 86400],
        ['hour', 3600],
        ['minute', 60],
    ];
    const format = new Intl.RelativeTimeFormat(undefined, { numeric: 'auto' });

    for (const [unit, size] of units) {
        if (seconds >= size) {
            return format.format(-Math.floor(seconds / size), unit);
        }
    }

    return 'just now';
}

function Icon({ children }: { children: ReactNode }) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={1.8}
            strokeLinecap="round"
            strokeLinejoin="round"
            className="size-4.5"
            aria-hidden
        >
            {children}
        </svg>
    );
}

function UsersIcon() {
    return (
        <Icon>
            <path d="M16 21v-2a4 4 0 0 0-4-4H6a4 4 0 0 0-4 4v2" />
            <circle cx="9" cy="7" r="4" />
            <path d="M22 21v-2a4 4 0 0 0-3-3.87M16 3.13a4 4 0 0 1 0 7.75" />
        </Icon>
    );
}

function CheckIcon() {
    return (
        <Icon>
            <path d="M9 11l3 3L22 4" />
            <path d="M21 12v7a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h11" />
        </Icon>
    );
}

function ClockIcon() {
    return (
        <Icon>
            <circle cx="12" cy="12" r="10" />
            <path d="M12 6v6l4 2" />
        </Icon>
    );
}

function BellIcon() {
    return (
        <Icon>
            <path d="M18 8A6 6 0 0 0 6 8c0 7-3 9-3 9h18s-3-2-3-9" />
            <path d="M13.73 21a2 2 0 0 1-3.46 0" />
        </Icon>
    );
}

function SparkIcon() {
    return (
        <Icon>
            <path d="M12 3l1.9 5.8L20 10l-6.1 1.2L12 17l-1.9-5.8L4 10l6.1-1.2z" />
        </Icon>
    );
}
