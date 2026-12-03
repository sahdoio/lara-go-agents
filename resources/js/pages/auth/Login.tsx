import { Form, usePage } from '@inertiajs/react';
import { useState, type ReactNode } from 'react';

import { GitHubIcon, githubUrl } from '../../layouts/AppLayout';

export default function Login() {
    const { name } = usePage().props;
    const [showPassword, setShowPassword] = useState(false);

    return (
        <div className="flex min-h-screen bg-white text-zinc-900">
            <div className="relative flex flex-1 flex-col px-6 py-8 sm:px-12">
                <div className="pointer-events-none absolute inset-0 bg-[radial-gradient(circle_at_1px_1px,var(--color-zinc-200)_1px,transparent_0)] bg-size-[24px_24px] mask-[radial-gradient(ellipse_at_top_left,black,transparent_70%)]" />

                <div className="relative flex items-center gap-2.5">
                    <img src="/favicon.svg" alt="" className="size-8 rounded-lg" />
                    <span className="text-lg font-semibold tracking-tight">{name}</span>
                </div>

                <div className="relative m-auto w-full max-w-sm py-12">
                    <h1 className="text-3xl font-semibold tracking-tight">Welcome back</h1>
                    <p className="mt-2 text-sm text-zinc-500">Sign in to manage your projects with your AI copilot.</p>

                    <Form
                        action="/login"
                        method="post"
                        resetOnError={['password']}
                        className="mt-8 flex flex-col gap-5"
                    >
                        {({ errors, processing }) => (
                            <>
                                <Field label="Email" error={errors.email}>
                                    <input
                                        name="email"
                                        type="email"
                                        autoComplete="username"
                                        autoFocus
                                        placeholder="you@example.com"
                                        className={inputClass}
                                    />
                                </Field>

                                <Field label="Password" error={errors.password}>
                                    <div className="relative">
                                        <input
                                            name="password"
                                            type={showPassword ? 'text' : 'password'}
                                            autoComplete="current-password"
                                            placeholder="••••••••"
                                            className={`${inputClass} w-full pr-16`}
                                        />
                                        <button
                                            type="button"
                                            onClick={() => setShowPassword((shown) => !shown)}
                                            className="absolute inset-y-0 right-0 px-4 text-xs font-medium text-zinc-500 hover:text-zinc-900"
                                        >
                                            {showPassword ? 'Hide' : 'Show'}
                                        </button>
                                    </div>
                                </Field>

                                <label className="flex items-center gap-2.5 text-sm text-zinc-600 select-none">
                                    <input
                                        name="remember"
                                        type="checkbox"
                                        value="true"
                                        className="size-4 rounded border-zinc-300 accent-indigo-600"
                                    />
                                    Remember me
                                </label>

                                <button
                                    type="submit"
                                    disabled={processing}
                                    className="group mt-1 flex items-center justify-center gap-2 rounded-xl bg-linear-to-r from-indigo-600 to-sky-500 px-4 py-3 text-sm font-semibold text-white shadow-lg shadow-indigo-500/25 transition hover:shadow-indigo-500/40 hover:brightness-110 active:scale-[0.99] disabled:opacity-60"
                                >
                                    {processing ? (
                                        <span className="size-4 animate-spin rounded-full border-2 border-white/40 border-t-white" />
                                    ) : (
                                        <>
                                            Sign in
                                            <span className="transition group-hover:translate-x-0.5">→</span>
                                        </>
                                    )}
                                </button>
                            </>
                        )}
                    </Form>
                </div>

                <div className="relative flex items-center justify-between text-xs text-zinc-400">
                    <span>
                        © {new Date().getFullYear()} {name}
                    </span>
                    <a
                        href={githubUrl}
                        target="_blank"
                        rel="noreferrer"
                        className="flex items-center gap-1.5 transition hover:text-zinc-900"
                    >
                        <GitHubIcon className="size-3.5" />
                        Source on GitHub
                    </a>
                </div>
            </div>

            <Showcase />
        </div>
    );
}

const inputClass =
    'rounded-xl border border-zinc-200 bg-white/80 px-4 py-3 text-sm shadow-xs outline-none transition placeholder:text-zinc-400 focus:border-indigo-400 focus:ring-4 focus:ring-indigo-500/10';

function Field({ label, error, children }: { label: string; error?: string; children: ReactNode }) {
    return (
        <label className="flex flex-col gap-2 text-sm">
            <span className="font-medium text-zinc-700">{label}</span>
            {children}
            {error && <span className="text-rose-600">{error}</span>}
        </label>
    );
}

const bars = [38, 52, 45, 64, 58, 76, 70, 88, 82, 94];

function Showcase() {
    return (
        <div
            aria-hidden
            className="relative hidden w-[52%] overflow-hidden bg-zinc-950 lg:flex lg:flex-col lg:justify-center lg:px-14"
        >
            <div className="absolute -top-40 -right-32 size-[34rem] rounded-full bg-indigo-600/30 blur-3xl" />
            <div className="absolute -bottom-40 -left-24 size-[28rem] rounded-full bg-sky-500/20 blur-3xl" />
            <div className="absolute inset-0 bg-[linear-gradient(to_right,rgb(255_255_255/0.04)_1px,transparent_1px),linear-gradient(to_bottom,rgb(255_255_255/0.04)_1px,transparent_1px)] bg-size-[48px_48px]" />

            <div className="relative mx-auto w-full max-w-lg">
                <div className="rounded-2xl border border-white/10 bg-white/5 p-6 shadow-2xl backdrop-blur-md">
                    <div className="flex items-start justify-between">
                        <div>
                            <div className="text-xs text-zinc-400">Tasks completed</div>
                            <div className="mt-1 text-3xl font-semibold text-white tabular-nums">1,284</div>
                        </div>
                        <span className="rounded-full bg-emerald-400/10 px-2.5 py-1 text-xs font-medium text-emerald-300 ring-1 ring-emerald-400/20">
                            +24.5%
                        </span>
                    </div>
                    <AreaChart />
                    <div className="mt-2 flex justify-between text-[10px] text-zinc-500">
                        {['Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat', 'Sun'].map((day) => (
                            <span key={day}>{day}</span>
                        ))}
                    </div>
                </div>

                <div className="mt-5 grid grid-cols-5 gap-5">
                    <div className="col-span-3 rounded-2xl border border-white/10 bg-white/5 p-5 backdrop-blur-md">
                        <div className="text-xs text-zinc-400">Throughput</div>
                        <div className="mt-4 flex h-24 items-end gap-1.5">
                            {bars.map((height, index) => (
                                <div
                                    key={index}
                                    className="flex-1 rounded-t-sm bg-linear-to-t from-indigo-500/40 to-sky-400"
                                    style={{ height: `${height}%`, opacity: 0.45 + index * 0.055 }}
                                />
                            ))}
                        </div>
                    </div>
                    <div className="col-span-2 flex flex-col items-center justify-center rounded-2xl border border-white/10 bg-white/5 p-5 backdrop-blur-md">
                        <Ring percent={72} />
                        <div className="mt-2 text-xs text-zinc-400">On schedule</div>
                    </div>
                </div>

                <div className="mt-5 flex items-start gap-3 rounded-2xl border border-white/10 bg-white/5 p-4 backdrop-blur-md">
                    <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-linear-to-br from-indigo-500 to-sky-500 text-sm text-white">
                        ✦
                    </span>
                    <div className="text-sm text-zinc-300">
                        Created <span className="font-medium text-white">“Review the deploy”</span> in Infra, assigned
                        to you, due Friday.
                    </div>
                </div>

                <h2 className="mt-10 text-2xl font-semibold tracking-tight text-white">Your tasks, on autopilot.</h2>
                <p className="mt-2 text-sm text-zinc-400">
                    Plan, assign and track work, or just ask the assistant to do it for you.
                </p>
            </div>
        </div>
    );
}

function AreaChart() {
    const line = 'M0 70 C30 64 45 52 70 55 S115 30 140 36 S185 50 210 32 S255 12 280 18 S320 8 340 4';

    return (
        <svg viewBox="0 0 340 90" className="mt-5 h-28 w-full" preserveAspectRatio="none">
            <defs>
                <linearGradient id="login-area" x1="0" y1="0" x2="0" y2="1">
                    <stop offset="0" stopColor="#6366f1" stopOpacity="0.45" />
                    <stop offset="1" stopColor="#6366f1" stopOpacity="0" />
                </linearGradient>
                <linearGradient id="login-line" x1="0" y1="0" x2="1" y2="0">
                    <stop offset="0" stopColor="#818cf8" />
                    <stop offset="1" stopColor="#38bdf8" />
                </linearGradient>
            </defs>
            {[22, 45, 68].map((y) => (
                <line key={y} x1="0" x2="340" y1={y} y2={y} stroke="white" strokeOpacity="0.06" />
            ))}
            <path d={`${line} L340 90 L0 90 Z`} fill="url(#login-area)" />
            <path d={line} fill="none" stroke="url(#login-line)" strokeWidth="2.5" strokeLinecap="round" />
            <circle cx="340" cy="4" r="4" fill="#38bdf8" />
        </svg>
    );
}

function Ring({ percent }: { percent: number }) {
    const circumference = 2 * Math.PI * 30;

    return (
        <div className="relative size-20">
            <svg viewBox="0 0 72 72" className="size-20 -rotate-90">
                <circle cx="36" cy="36" r="30" fill="none" stroke="white" strokeOpacity="0.08" strokeWidth="7" />
                <circle
                    cx="36"
                    cy="36"
                    r="30"
                    fill="none"
                    stroke="#38bdf8"
                    strokeWidth="7"
                    strokeLinecap="round"
                    strokeDasharray={circumference}
                    strokeDashoffset={circumference * (1 - percent / 100)}
                />
            </svg>
            <span className="absolute inset-0 flex items-center justify-center text-sm font-semibold text-white">
                {percent}%
            </span>
        </div>
    );
}
