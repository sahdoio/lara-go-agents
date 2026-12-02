import { Form, Link } from '@inertiajs/react';

import type { User } from '../types';

interface Props {
    action: string;
    method: 'post' | 'put';
    user?: User;
    submitLabel: string;
}

export default function UserForm({ action, method, user, submitLabel }: Props) {
    const editing = user !== undefined;

    return (
        <Form
            action={action}
            method={method}
            resetOnSuccess={['password', 'password_confirmation']}
            className="flex max-w-xl flex-col gap-5 rounded-lg border border-zinc-200 bg-white p-6"
        >
            {({ errors, processing }) => (
                <>
                    <Field label="Name" name="name" defaultValue={user?.name} error={errors.name} />
                    <Field label="Email" name="email" type="email" defaultValue={user?.email} error={errors.email} />
                    <Field
                        label={editing ? 'New password (leave blank to keep the current one)' : 'Password'}
                        name="password"
                        type="password"
                        error={errors.password}
                    />
                    <Field label="Confirm password" name="password_confirmation" type="password" />

                    <div className="flex items-center gap-3">
                        <button
                            type="submit"
                            disabled={processing}
                            className="rounded-md bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-700 disabled:opacity-50"
                        >
                            {submitLabel}
                        </button>
                        <Link href="/users" className="text-sm text-zinc-600 hover:text-zinc-900">
                            Cancel
                        </Link>
                    </div>
                </>
            )}
        </Form>
    );
}

interface FieldProps {
    label: string;
    name: string;
    type?: string;
    defaultValue?: string;
    error?: string;
}

function Field({ label, name, type = 'text', defaultValue, error }: FieldProps) {
    return (
        <label className="flex flex-col gap-1.5 text-sm">
            <span className="font-medium text-zinc-700">{label}</span>
            <input
                name={name}
                type={type}
                defaultValue={defaultValue}
                className="rounded-md border border-zinc-300 px-3 py-2 outline-none focus:border-zinc-900 focus:ring-1 focus:ring-zinc-900"
            />
            {error && <span className="text-red-600">{error}</span>}
        </label>
    );
}
