import { Link, router, usePage } from '@inertiajs/react';

import Pagination from '../../components/Pagination';
import AppLayout from '../../layouts/AppLayout';
import type { Paginated, User } from '../../types';

interface Props {
    users: Paginated<User>;
}

export default function Index({ users }: Props) {
    const currentUser = usePage().props.auth.user;

    function destroy(user: User) {
        if (confirm(`Delete ${user.name}?`)) {
            router.delete(`/users/${user.id}`, { preserveScroll: true });
        }
    }

    return (
        <AppLayout
            title="Users"
            actions={
                <Link
                    href="/users/create"
                    className="rounded-md bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-700"
                >
                    New user
                </Link>
            }
        >
            <div className="overflow-hidden rounded-lg border border-zinc-200 bg-white">
                <table className="w-full text-left text-sm">
                    <thead className="bg-zinc-50 text-zinc-500">
                        <tr>
                            <th className="px-5 py-3 font-medium">ID</th>
                            <th className="px-5 py-3 font-medium">Name</th>
                            <th className="px-5 py-3 font-medium">Email</th>
                            <th className="px-5 py-3 font-medium">Created</th>
                            <th className="px-5 py-3" />
                        </tr>
                    </thead>
                    <tbody className="divide-y divide-zinc-100">
                        {users.data.map((user) => (
                            <tr key={user.id}>
                                <td className="px-5 py-3 text-zinc-500">{user.id}</td>
                                <td className="px-5 py-3 font-medium">{user.name}</td>
                                <td className="px-5 py-3">{user.email}</td>
                                <td className="px-5 py-3 text-zinc-500">
                                    {new Date(user.created_at).toLocaleDateString()}
                                </td>
                                <td className="px-5 py-3">
                                    <div className="flex justify-end gap-3">
                                        <Link
                                            href={`/users/${user.id}/edit`}
                                            className="text-zinc-600 hover:text-zinc-900"
                                        >
                                            Edit
                                        </Link>
                                        {user.id !== currentUser?.id && (
                                            <button
                                                type="button"
                                                onClick={() => destroy(user)}
                                                className="text-red-600 hover:text-red-800"
                                            >
                                                Delete
                                            </button>
                                        )}
                                    </div>
                                </td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>

            <div className="flex items-center justify-between">
                <span className="text-sm text-zinc-500">
                    {users.total > 0 ? `Showing ${users.from}–${users.to} of ${users.total}` : 'No users'}
                </span>
                <Pagination links={users.links} />
            </div>
        </AppLayout>
    );
}
