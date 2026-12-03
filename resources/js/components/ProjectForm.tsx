import { Form, Link } from '@inertiajs/react';

import type { Project } from '../types';

interface Props {
    action: string;
    method: 'post' | 'put';
    project?: Project;
    submitLabel: string;
}

export default function ProjectForm({ action, method, project, submitLabel }: Props) {
    return (
        <Form
            action={action}
            method={method}
            className="flex max-w-xl flex-col gap-5 rounded-lg border border-zinc-200 bg-white p-6"
        >
            {({ errors, processing }) => (
                <>
                    <label className="flex flex-col gap-1.5 text-sm">
                        <span className="font-medium text-zinc-700">Name</span>
                        <input
                            name="name"
                            defaultValue={project?.name}
                            className="rounded-md border border-zinc-300 px-3 py-2 outline-none focus:border-zinc-900 focus:ring-1 focus:ring-zinc-900"
                        />
                        {errors.name && <span className="text-red-600">{errors.name}</span>}
                    </label>

                    <label className="flex flex-col gap-1.5 text-sm">
                        <span className="font-medium text-zinc-700">Description (optional)</span>
                        <textarea
                            name="description"
                            rows={4}
                            defaultValue={project?.description ?? ''}
                            className="rounded-md border border-zinc-300 px-3 py-2 outline-none focus:border-zinc-900 focus:ring-1 focus:ring-zinc-900"
                        />
                        {errors.description && <span className="text-red-600">{errors.description}</span>}
                    </label>

                    <div className="flex items-center gap-3">
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-700 disabled:opacity-50"
                        >
                            {submitLabel}
                        </button>
                        <Link href="/projects" className="text-sm text-zinc-600 hover:text-zinc-900">
                            Cancel
                        </Link>
                    </div>
                </>
            )}
        </Form>
    );
}
