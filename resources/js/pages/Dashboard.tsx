import { Link } from '@inertiajs/react';

import AppLayout from '../layouts/AppLayout';
import type { User } from '../types';

interface Props {
    userCount: number;
    latestUsers: User[];
}

export default function Dashboard({ userCount, latestUsers }: Props) {
    return (
        <AppLayout title="Dashboard">
            <div className="grid gap-4 sm:grid-cols-3">
                <div className="rounded-lg border border-zinc-200 bg-white p-5">
                    <div className="text-sm text-zinc-500">Total users</div>
                    <div className="mt-1 text-3xl font-semibold">{userCount}</div>
                </div>
            </div>

            <section className="rounded-lg border border-zinc-200 bg-white">
                <div className="flex items-center justify-between border-b border-zinc-200 px-5 py-4">
                    <h2 className="font-medium">Latest users</h2>
                    <Link href="/users" className="text-sm text-zinc-600 hover:text-zinc-900">
                        View all
                    </Link>
                </div>
                <ul className="divide-y divide-zinc-100">
                    {latestUsers.map((user) => (
                        <li key={user.id} className="flex items-center justify-between px-5 py-3 text-sm">
                            <span className="font-medium">{user.name}</span>
                            <span className="text-zinc-500">{user.email}</span>
                        </li>
                    ))}
                </ul>
            </section>
        </AppLayout>
    );
}
