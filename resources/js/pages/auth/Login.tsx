import { Form, usePage } from '@inertiajs/react';

export default function Login() {
    const { name } = usePage().props;

    return (
        <div className="flex min-h-screen items-center justify-center bg-zinc-50 px-6 text-zinc-900">
            <div className="flex w-full max-w-sm flex-col gap-6">
                <div className="text-center">
                    <div className="text-lg font-semibold">{name}</div>
                    <p className="text-sm text-zinc-500">Sign in to your account</p>
                </div>

                <Form
                    action="/login"
                    method="post"
                    resetOnError={['password']}
                    className="flex flex-col gap-4 rounded-lg border border-zinc-200 bg-white p-6"
                >
                    {({ errors, processing }) => (
                        <>
                            <label className="flex flex-col gap-1.5 text-sm">
                                <span className="font-medium text-zinc-700">Email</span>
                                <input
                                    name="email"
                                    type="email"
                                    autoComplete="username"
                                    autoFocus
                                    className="rounded-md border border-zinc-300 px-3 py-2 outline-none focus:border-zinc-900 focus:ring-1 focus:ring-zinc-900"
                                />
                                {errors.email && <span className="text-red-600">{errors.email}</span>}
                            </label>

                            <label className="flex flex-col gap-1.5 text-sm">
                                <span className="font-medium text-zinc-700">Password</span>
                                <input
                                    name="password"
                                    type="password"
                                    autoComplete="current-password"
                                    className="rounded-md border border-zinc-300 px-3 py-2 outline-none focus:border-zinc-900 focus:ring-1 focus:ring-zinc-900"
                                />
                                {errors.password && <span className="text-red-600">{errors.password}</span>}
                            </label>

                            <label className="flex items-center gap-2 text-sm text-zinc-600">
                                <input name="remember" type="checkbox" value="true" />
                                Remember me
                            </label>

                            <button
                                type="submit"
                                disabled={processing}
                                className="rounded-md bg-zinc-900 px-4 py-2 text-sm font-medium text-white hover:bg-zinc-700 disabled:opacity-50"
                            >
                                Log in
                            </button>
                        </>
                    )}
                </Form>
            </div>
        </div>
    );
}
