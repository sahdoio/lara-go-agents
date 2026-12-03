import { Link, useForm } from '@inertiajs/react';
import { useEffect, useRef, type FormEvent, type KeyboardEvent, type ReactNode } from 'react';

import ToolResults from '../../components/assistant/ToolResults';
import AppLayout from '../../layouts/AppLayout';
import type { ChatMessage, Conversation } from '../../types';

interface Props {
    conversations: Conversation[];
    conversation: Conversation | null;
}

const examples = [
    { title: 'Check deadlines', prompt: 'What tasks are overdue?' },
    {
        title: 'Create a task',
        prompt: 'Create a task "Review the deploy" in Infra for Test User, due Friday',
    },
    { title: 'Update progress', prompt: 'Mark the footer links task as done' },
];

export default function Index({ conversations, conversation }: Props) {
    const form = useForm({ content: '' });
    const pending = useRef('');
    const bottom = useRef<HTMLDivElement>(null);
    const input = useRef<HTMLTextAreaElement>(null);
    const messages = conversation?.messages ?? [];
    const empty = messages.length === 0 && !form.processing;
    const canSend = !form.processing && form.data.content.trim() !== '';

    useEffect(() => {
        bottom.current?.scrollIntoView({ behavior: 'smooth' });
    }, [messages.length, form.processing]);

    useEffect(() => {
        const el = input.current;
        if (!el) {
            return;
        }
        el.style.height = 'auto';
        el.style.height = `${Math.min(el.scrollHeight, 200)}px`;
    }, [form.data.content]);

    function submit(event?: FormEvent) {
        event?.preventDefault();
        if (!canSend) {
            return;
        }

        pending.current = form.data.content;
        const url = conversation ? `/conversations/${conversation.id}/messages` : '/conversations';
        form.post(url, { preserveScroll: true, onSuccess: () => form.reset('content') });
    }

    function onKeyDown(event: KeyboardEvent<HTMLTextAreaElement>) {
        if (event.key === 'Enter' && !event.shiftKey) {
            event.preventDefault();
            submit();
        }
    }

    function pickExample(prompt: string) {
        form.setData('content', prompt);
        input.current?.focus();
    }

    return (
        <AppLayout title="Assistant">
            <div className="flex h-[calc(100vh-11rem)] overflow-hidden rounded-2xl border border-zinc-200 bg-white shadow-sm">
                <aside className="flex w-72 shrink-0 flex-col border-r border-zinc-100 bg-zinc-50/60">
                    <div className="p-3">
                        <Link
                            href="/conversations"
                            className="flex items-center justify-center gap-2 rounded-xl bg-zinc-900 px-4 py-2.5 text-sm font-medium text-white shadow-sm transition hover:bg-zinc-700 active:scale-[0.98]"
                        >
                            <PlusIcon />
                            New chat
                        </Link>
                    </div>

                    <div className="px-5 pt-2 pb-1 text-xs font-medium tracking-wide text-zinc-400 uppercase">
                        Recent
                    </div>
                    <nav className="flex flex-1 flex-col gap-0.5 overflow-y-auto px-3 pb-3">
                        {conversations.length === 0 && (
                            <p className="px-3 py-2 text-sm text-zinc-400">No conversations yet.</p>
                        )}
                        {conversations.map((item) => {
                            const active = item.id === conversation?.id;

                            return (
                                <Link
                                    key={item.id}
                                    href={`/conversations/${item.id}`}
                                    className={`group flex items-center gap-2.5 rounded-lg px-3 py-2 text-sm transition ${
                                        active
                                            ? 'bg-white font-medium text-zinc-900 shadow-xs ring-1 ring-zinc-200'
                                            : 'text-zinc-600 hover:bg-white/80 hover:text-zinc-900'
                                    }`}
                                >
                                    <ChatIcon className={active ? 'text-indigo-500' : 'text-zinc-400'} />
                                    <span className="truncate">{item.title}</span>
                                </Link>
                            );
                        })}
                    </nav>
                </aside>

                <section className="flex min-w-0 flex-1 flex-col">
                    {conversation && (
                        <div className="flex items-center gap-3 border-b border-zinc-100 px-6 py-3.5">
                            <AssistantAvatar />
                            <div className="min-w-0">
                                <div className="truncate text-sm font-medium">{conversation.title}</div>
                                <div className="text-xs text-zinc-400">Task assistant</div>
                            </div>
                        </div>
                    )}

                    <div className="flex-1 overflow-y-auto">
                        <div className="mx-auto flex max-w-3xl flex-col gap-6 px-6 py-8">
                            {empty && (
                                <div className="flex flex-col items-center pt-10 text-center">
                                    <div className="flex size-14 items-center justify-center rounded-2xl bg-linear-to-br from-indigo-500 to-sky-500 text-white shadow-lg shadow-indigo-500/20">
                                        <SparkIcon className="size-7" />
                                    </div>
                                    <h2 className="mt-5 text-2xl font-semibold tracking-tight">
                                        How can I help today?
                                    </h2>
                                    <p className="mt-2 max-w-md text-sm text-zinc-500">
                                        Ask about projects and tasks. I can list, create, assign and update them for
                                        you.
                                    </p>
                                    <div className="mt-8 grid w-full gap-3 sm:grid-cols-3">
                                        {examples.map((example) => (
                                            <button
                                                key={example.prompt}
                                                type="button"
                                                onClick={() => pickExample(example.prompt)}
                                                className="group rounded-2xl border border-zinc-200 bg-white p-4 text-left transition hover:-translate-y-0.5 hover:border-indigo-200 hover:shadow-md"
                                            >
                                                <div className="text-sm font-medium text-zinc-900">{example.title}</div>
                                                <div className="mt-1 line-clamp-2 text-xs text-zinc-500">
                                                    {example.prompt}
                                                </div>
                                            </button>
                                        ))}
                                    </div>
                                </div>
                            )}

                            {messages.map((message) => (
                                <Message key={message.id} message={message} />
                            ))}

                            {form.processing && (
                                <>
                                    <Message message={{ role: 'user', content: pending.current, tool_results: null }} />
                                    <Row assistant>
                                        <div className="flex items-center gap-1 rounded-2xl rounded-tl-md bg-zinc-100 px-4 py-3.5">
                                            <Dot delay="0ms" />
                                            <Dot delay="150ms" />
                                            <Dot delay="300ms" />
                                        </div>
                                    </Row>
                                </>
                            )}
                            <div ref={bottom} />
                        </div>
                    </div>

                    <div className="px-6 pb-5">
                        <form
                            onSubmit={submit}
                            className="mx-auto flex max-w-3xl items-end gap-2 rounded-3xl border border-zinc-200 bg-white p-2 pl-5 shadow-lg shadow-zinc-900/5 transition focus-within:border-indigo-300 focus-within:ring-4 focus-within:ring-indigo-500/10"
                        >
                            <textarea
                                ref={input}
                                value={form.data.content}
                                onChange={(event) => form.setData('content', event.target.value)}
                                onKeyDown={onKeyDown}
                                rows={1}
                                autoFocus
                                placeholder="Message the assistant…"
                                className="max-h-50 flex-1 resize-none self-center bg-transparent py-2 text-sm outline-none placeholder:text-zinc-400"
                            />
                            <button
                                type="submit"
                                disabled={!canSend}
                                aria-label="Send message"
                                className="flex size-10 shrink-0 items-center justify-center rounded-full bg-zinc-900 text-white transition hover:bg-indigo-600 active:scale-95 disabled:bg-zinc-200 disabled:text-zinc-400"
                            >
                                {form.processing ? <Spinner /> : <ArrowUpIcon />}
                            </button>
                        </form>
                        <div className="mx-auto mt-2 max-w-3xl text-center text-xs text-zinc-400">
                            {form.errors.content ? (
                                <span className="text-rose-600">{form.errors.content}</span>
                            ) : (
                                <>
                                    <Kbd>Enter</Kbd> to send · <Kbd>Shift</Kbd> + <Kbd>Enter</Kbd> for a new line
                                </>
                            )}
                        </div>
                    </div>
                </section>
            </div>
        </AppLayout>
    );
}

function Message({ message }: { message: Pick<ChatMessage, 'role' | 'content' | 'tool_results'> }) {
    const results = message.tool_results ?? [];

    if (message.role === 'user') {
        return (
            <div className="flex justify-end">
                <div className="max-w-[80%] rounded-2xl rounded-br-md bg-zinc-900 px-4 py-2.5 text-sm/6 whitespace-pre-wrap text-white shadow-sm">
                    {message.content}
                </div>
            </div>
        );
    }

    return (
        <Row assistant>
            <div className="flex min-w-0 flex-1 flex-col gap-3">
                {message.content && (
                    <div className="text-sm/6 whitespace-pre-wrap text-zinc-800">{message.content}</div>
                )}
                {results.length > 0 && <ToolResults results={results} />}
            </div>
        </Row>
    );
}

function Row({ assistant, children }: { assistant?: boolean; children: ReactNode }) {
    return (
        <div className="flex items-start gap-3">
            {assistant && <AssistantAvatar />}
            {children}
        </div>
    );
}

function AssistantAvatar() {
    return (
        <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-linear-to-br from-indigo-500 to-sky-500 text-white shadow-sm">
            <SparkIcon className="size-4" />
        </span>
    );
}

function Dot({ delay }: { delay: string }) {
    return <span className="size-1.5 animate-bounce rounded-full bg-zinc-400" style={{ animationDelay: delay }} />;
}

function Kbd({ children }: { children: ReactNode }) {
    return (
        <kbd className="rounded border border-zinc-200 bg-zinc-50 px-1 py-0.5 font-sans text-[10px] text-zinc-500">
            {children}
        </kbd>
    );
}

function Spinner() {
    return <span className="size-4 animate-spin rounded-full border-2 border-zinc-300 border-t-zinc-500" />;
}

function Icon({ className = 'size-4', children }: { className?: string; children: ReactNode }) {
    return (
        <svg
            viewBox="0 0 24 24"
            fill="none"
            stroke="currentColor"
            strokeWidth={2}
            strokeLinecap="round"
            strokeLinejoin="round"
            className={`shrink-0 ${className}`}
            aria-hidden
        >
            {children}
        </svg>
    );
}

function PlusIcon() {
    return (
        <Icon>
            <path d="M12 5v14M5 12h14" />
        </Icon>
    );
}

function ArrowUpIcon() {
    return (
        <Icon className="size-4.5">
            <path d="M12 19V5M5 12l7-7 7 7" />
        </Icon>
    );
}

function ChatIcon({ className }: { className: string }) {
    return (
        <Icon className={`size-4 ${className}`}>
            <path d="M21 15a2 2 0 0 1-2 2H7l-4 4V5a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2z" />
        </Icon>
    );
}

function SparkIcon({ className }: { className: string }) {
    return (
        <Icon className={className}>
            <path d="M12 3l1.9 5.8L20 10l-6.1 1.2L12 17l-1.9-5.8L4 10l6.1-1.2z" />
        </Icon>
    );
}
