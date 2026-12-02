import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

const menu = [
    { label: 'Dashboard', href: '/dashboard' },
    { label: 'Users', href: '/users' },
    { label: 'Tasks', href: '/tasks' },
    { label: 'Assistant', href: '/conversations' },
    { label: 'Notifications', href: '/notifications' },
];

interface Props {
    title: string;
    actions?: ReactNode;
    children: ReactNode;
}

export default function AppLayout({ title, actions, children }: Props) {
    const { props, url, flash } = usePage();
    const user = props.auth.user;

    return (
        <div className="flex min-h-screen bg-zinc-50 text-zinc-900">
            <aside className="flex w-60 shrink-0 flex-col border-r border-zinc-200 bg-white">
                <div className="px-6 py-5 text-lg font-semibold">{props.name}</div>

                <nav className="flex flex-1 flex-col gap-1 px-3">
                    {menu.map((item) => {
                        const active =
                            url === item.href || url.startsWith(`${item.href}/`) || url.startsWith(`${item.href}?`);

                        return (
                            <Link
                                key={item.href}
                                href={item.href}
                                className={`rounded-md px-3 py-2 text-sm font-medium transition ${
                                    active ? 'bg-zinc-900 text-white' : 'text-zinc-600 hover:bg-zinc-100'
                                }`}
                            >
                                {item.label}
                            </Link>
                        );
                    })}
                </nav>

                {user && (
                    <div className="flex flex-col gap-2 border-t border-zinc-200 px-6 py-4">
                        <div className="text-sm">
                            <div className="font-medium">{user.name}</div>
                            <div className="truncate text-zinc-500">{user.email}</div>
                        </div>
                        <Link
                            href="/logout"
                            method="post"
                            as="button"
                            className="self-start text-sm text-zinc-500 underline-offset-4 hover:text-zinc-900 hover:underline"
                        >
                            Log out
                        </Link>
                    </div>
                )}
            </aside>

            <main className="flex flex-1 flex-col">
                <header className="flex items-center justify-between border-b border-zinc-200 bg-white px-8 py-5">
                    <h1 className="text-xl font-semibold">{title}</h1>
                    {actions}
                </header>

                <div className="flex flex-col gap-6 p-8">
                    {typeof flash.toast === 'string' && (
                        <div
                            role="status"
                            className="rounded-md border border-emerald-200 bg-emerald-50 px-4 py-3 text-sm text-emerald-800"
                        >
                            {flash.toast}
                        </div>
                    )}
                    {children}
                </div>
            </main>
        </div>
    );
}
