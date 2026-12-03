import { Link, usePage } from '@inertiajs/react';
import type { ReactNode } from 'react';

export const githubUrl = 'https://github.com/sahdoio/lara-go-agents';

const menu = [
    { label: 'Dashboard', href: '/dashboard' },
    { label: 'Users', href: '/users' },
    { label: 'Projects', href: '/projects' },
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
                <Link href="/dashboard" className="flex items-center gap-2.5 px-6 py-5">
                    <img src="/favicon.svg" alt="" className="size-7 rounded-lg" />
                    <span className="text-lg font-semibold tracking-tight">{props.name}</span>
                </Link>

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

                <div className="px-3 pb-3">
                    <a
                        href={githubUrl}
                        target="_blank"
                        rel="noreferrer"
                        className="flex items-center gap-2.5 rounded-lg border border-zinc-200 px-3 py-2 text-sm font-medium text-zinc-600 transition hover:border-zinc-300 hover:bg-zinc-50 hover:text-zinc-900"
                    >
                        <GitHubIcon />
                        View on GitHub
                        <span className="ml-auto text-zinc-400">↗</span>
                    </a>
                </div>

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

export function GitHubIcon({ className = 'size-4' }: { className?: string }) {
    return (
        <svg viewBox="0 0 16 16" fill="currentColor" className={className} aria-hidden>
            <path d="M8 0C3.58 0 0 3.58 0 8c0 3.54 2.29 6.53 5.47 7.59.4.07.55-.17.55-.38 0-.19-.01-.82-.01-1.49-2.01.37-2.53-.49-2.69-.94-.09-.23-.48-.94-.82-1.13-.28-.15-.68-.52-.01-.53.63-.01 1.08.58 1.23.82.72 1.21 1.87.87 2.33.66.07-.52.28-.87.51-1.07-1.78-.2-3.64-.89-3.64-3.95 0-.87.31-1.59.82-2.15-.08-.2-.36-1.02.08-2.12 0 0 .67-.21 2.2.82.64-.18 1.32-.27 2-.27.68 0 1.36.09 2 .27 1.53-1.04 2.2-.82 2.2-.82.44 1.1.16 1.92.08 2.12.51.56.82 1.27.82 2.15 0 3.07-1.87 3.75-3.65 3.95.29.25.54.73.54 1.48 0 1.07-.01 1.93-.01 2.2 0 .21.15.46.55.38A8.013 8.013 0 0016 8c0-4.42-3.58-8-8-8z" />
        </svg>
    );
}
