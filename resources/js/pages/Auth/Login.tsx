import { Form, Link } from '@inertiajs/react';

export default function Login() {
    return (
        <main className="mx-auto flex min-h-screen max-w-md flex-col justify-center px-6 py-12">
            <h1 className="text-3xl font-semibold tracking-tight text-zinc-900">Sign in</h1>
            <p className="mt-2 text-sm text-zinc-600">Use your email and password to access your account.</p>

            <Form action="/login" method="post" className="mt-8 space-y-5">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <label htmlFor="email" className="block text-sm font-medium text-zinc-800">Email</label>
                            <input id="email" name="email" type="email" autoComplete="email" required className="mt-1 w-full rounded-md border border-zinc-300 px-3 py-2 text-zinc-900 shadow-sm focus:border-zinc-600 focus:outline-none" />
                            {errors.email && <p className="mt-1 text-sm text-red-600">{errors.email}</p>}
                        </div>
                        <div>
                            <label htmlFor="password" className="block text-sm font-medium text-zinc-800">Password</label>
                            <input id="password" name="password" type="password" autoComplete="current-password" required className="mt-1 w-full rounded-md border border-zinc-300 px-3 py-2 text-zinc-900 shadow-sm focus:border-zinc-600 focus:outline-none" />
                            {errors.password && <p className="mt-1 text-sm text-red-600">{errors.password}</p>}
                        </div>
                        <label className="flex items-center gap-2 text-sm text-zinc-700">
                            <input type="checkbox" name="remember" value="1" className="rounded border-zinc-300" />
                            Remember me
                        </label>
                        <button type="submit" disabled={processing} className="w-full rounded-md bg-zinc-900 px-4 py-2 font-medium text-white hover:bg-zinc-700 disabled:opacity-60">
                            {processing ? 'Signing in…' : 'Sign in'}
                        </button>
                    </>
                )}
            </Form>

            <p className="mt-6 text-sm text-zinc-600">New here? <Link href="/register" className="font-medium text-zinc-900 underline">Create an account</Link></p>
        </main>
    );
}
