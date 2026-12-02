import { Link, useForm } from '@inertiajs/react';
import { useEffect, useRef, type FormEvent, type KeyboardEvent } from 'react';

import AppLayout from '../../layouts/AppLayout';
import type { ChatMessage, Conversation } from '../../types';

interface Props {
    conversations: Conversation[];
    conversation: Conversation | null;
}

const examples = [
    'What tasks are overdue?',
    'Create a task "Review the deploy" in Infra for Test User, due Friday',
    'Mark the footer links task as done',
];

export default function Index({ conversations, conversation }: Props) {
    const form = useForm({ content: '' });
    const pending = useRef('');
    const bottom = useRef<HTMLDivElement>(null);
    const messages = conversation?.messages ?? [];

    useEffect(() => {
        bottom.current?.scrollIntoView({ behavior: 'smooth' });
    }, [messages.length, form.processing]);

    function submit(event?: FormEvent) {
        event?.preventDefault();
        if (form.processing || form.data.content.trim() === '') {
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

    return (
        <AppLayout title={conversation?.title ?? 'Assistant'}>
            <div className="flex h-[calc(100vh-11rem)] gap-6">
                <aside className="flex w-64 shrink-0 flex-col gap-2">
                    <Link
                        href="/conversations"
                        className="rounded-md border border-zinc-200 bg-white px-3 py-2 text-center text-sm font-medium hover:bg-zinc-100"
                    >
                        New chat
                    </Link>
                    <nav className="flex flex-col gap-1 overflow-y-auto">
                        {conversations.map((item) => (
                            <Link
                                key={item.id}
                                href={`/conversations/${item.id}`}
                                className={`truncate rounded-md px-3 py-2 text-sm ${
                                    item.id === conversation?.id
                                        ? 'bg-zinc-900 text-white'
                                        : 'text-zinc-600 hover:bg-zinc-100'
                                }`}
                            >
                                {item.title}
                            </Link>
                        ))}
                    </nav>
                </aside>

                <section className="flex flex-1 flex-col overflow-hidden rounded-lg border border-zinc-200 bg-white">
                    <div className="flex flex-1 flex-col gap-4 overflow-y-auto p-6">
                        {messages.length === 0 && !form.processing && (
                            <div className="m-auto flex max-w-md flex-col items-center gap-4 text-center">
                                <p className="text-sm text-zinc-500">
                                    Ask the assistant about projects and tasks. It can list, create, assign, and update
                                    them for you.
                                </p>
                                <div className="flex flex-col gap-2">
                                    {examples.map((example) => (
                                        <button
                                            key={example}
                                            type="button"
                                            onClick={() => form.setData('content', example)}
                                            className="rounded-md border border-zinc-200 px-3 py-2 text-left text-sm text-zinc-700 hover:bg-zinc-50"
                                        >
                                            {example}
                                        </button>
                                    ))}
                                </div>
                            </div>
                        )}

                        {messages.map((message) => (
                            <Bubble key={message.id} message={message} />
                        ))}

                        {form.processing && (
                            <>
                                <Bubble message={{ role: 'user', content: pending.current, tools: null }} />
                                <div className="self-start rounded-lg bg-zinc-100 px-4 py-2 text-sm text-zinc-500">
                                    Thinking…
                                </div>
                            </>
                        )}
                        <div ref={bottom} />
                    </div>

                    <form onSubmit={submit} className="flex flex-col gap-2 border-t border-zinc-200 p-4">
                        <div className="flex items-end gap-3">
                            <textarea
                                value={form.data.content}
                                onChange={(event) => form.setData('content', event.target.value)}
                                onKeyDown={onKeyDown}
                                rows={2}
                                placeholder="Message the assistant… (Enter to send, Shift+Enter for a new line)"
                                className="flex-1 resize-none rounded-md border border-zinc-300 px-3 py-2 text-sm outline-none focus:border-zinc-900 focus:ring-1 focus:ring-zinc-900"
                            />
                            <button
                                type="submit"
                                disabled={form.processing}
                                className="rounded-md bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-700 disabled:opacity-50"
                            >
                                Send
                            </button>
                        </div>
                        {form.errors.content && <span className="text-sm text-red-600">{form.errors.content}</span>}
                    </form>
                </section>
            </div>
        </AppLayout>
    );
}

function Bubble({ message }: { message: Pick<ChatMessage, 'role' | 'content' | 'tools'> }) {
    const mine = message.role === 'user';

    return (
        <div className={`flex max-w-[75%] flex-col gap-1 ${mine ? 'self-end items-end' : 'self-start'}`}>
            <div
                className={`rounded-lg px-4 py-2 text-sm whitespace-pre-wrap ${
                    mine ? 'bg-zinc-900 text-white' : 'bg-zinc-100 text-zinc-900'
                }`}
            >
                {message.content}
            </div>
            {message.tools && message.tools.length > 0 && (
                <div className="flex flex-wrap gap-1">
                    {message.tools.map((tool, index) => (
                        <span
                            key={index}
                            className="rounded bg-violet-50 px-1.5 py-0.5 font-mono text-[11px] text-violet-700"
                        >
                            {tool}
                        </span>
                    ))}
                </div>
            )}
        </div>
    );
}
