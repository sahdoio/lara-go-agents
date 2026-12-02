import { Link } from '@inertiajs/react';

import Pagination from '../../components/Pagination';
import AppLayout from '../../layouts/AppLayout';
import type { Notification, NotificationStatus, Paginated } from '../../types';

interface Props {
    notifications: Paginated<Notification>;
    filters: { status: NotificationStatus | '' };
}

const tabs: { label: string; status: NotificationStatus | '' }[] = [
    { label: 'All', status: '' },
    { label: 'Pending', status: 'pending' },
    { label: 'Sent', status: 'sent' },
    { label: 'Failed', status: 'failed' },
];

const badges: Record<NotificationStatus, string> = {
    pending: 'bg-amber-50 text-amber-700 ring-amber-200',
    sent: 'bg-emerald-50 text-emerald-700 ring-emerald-200',
    failed: 'bg-red-50 text-red-700 ring-red-200',
};

export default function Index({ notifications, filters }: Props) {
    return (
        <AppLayout title="Notifications">
            <nav className="flex gap-2">
                {tabs.map((tab) => (
                    <Link
                        key={tab.label}
                        href="/notifications"
                        data={tab.status ? { status: tab.status } : {}}
                        className={`rounded-md px-3 py-1.5 text-sm font-medium ${
                            filters.status === tab.status
                                ? 'bg-zinc-900 text-white'
                                : 'border border-zinc-200 bg-white text-zinc-600 hover:bg-zinc-100'
                        }`}
                    >
                        {tab.label}
                    </Link>
                ))}
            </nav>

            <div className="overflow-hidden rounded-lg border border-zinc-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="bg-zinc-50 text-zinc-500">
                        <tr>
                            <th className="px-5 py-3 font-medium">ID</th>
                            <th className="px-5 py-3 font-medium">User</th>
                            <th className="px-5 py-3 font-medium">Type</th>
                            <th className="px-5 py-3 font-medium">Channel</th>
                            <th className="px-5 py-3 font-medium">Status</th>
                            <th className="px-5 py-3 font-medium">Created</th>
                            <th className="px-5 py-3 font-medium">Sent</th>
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-zinc-100">
                        {notifications.data.map((notification) => (
                            <tr key={notification.id} className="align-top">
                                <td className="px-5 py-3 text-zinc-500">{notification.id}</td>
                                <td className="px-5 py-3">
                                    <div className="font-medium">{notification.user?.name}</div>
                                    <div className="text-zinc-500">{notification.user?.email}</div>
                                </td>
                                <td className="px-5 py-3">
                                    <div>{notification.type}</div>
                                    {notification.body && (
                                        <p className="mt-1 max-w-sm text-xs whitespace-pre-line text-zinc-500">
                                            {notification.body}
                                        </p>
                                    )}
                                </td>
                                <td className="px-5 py-3">{notification.channel}</td>
                                <td className="px-5 py-3">
                                    <span
                                        className={`rounded-full px-2 py-0.5 text-xs font-medium ring-1 ${badges[notification.status]}`}
                                    >
                                        {notification.status}
                                    </span>
                                    {notification.error && (
                                        <div className="mt-1 max-w-xs text-xs break-words text-red-600">
                                            {notification.error}
                                        </div>
                                    )}
                                </td>
                                <td className="px-5 py-3 text-zinc-500">{formatDate(notification.created_at)}</td>
                                <td className="px-5 py-3 text-zinc-500">
                                    {notification.sent_at ? formatDate(notification.sent_at) : '—'}
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <div className="flex items-center justify-between">
                <span className="text-sm text-zinc-500">
                    {notifications.total > 0
                        ? `Showing ${notifications.from}–${notifications.to} of ${notifications.total}`
                        : 'No notifications'}
                </span>
                <Pagination links={notifications.links} />
            </div>
        </AppLayout>
    );
}

function formatDate(value: string) {
    return new Date(value).toLocaleString();
}
