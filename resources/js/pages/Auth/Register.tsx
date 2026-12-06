import { Form, Link } from '@inertiajs/react';

export default function Register() {
    return (
        <main className="mx-auto flex min-h-screen max-w-md flex-col justify-center px-6 py-12">
            <h1 className="text-3xl font-semibold tracking-tight text-zinc-900">Create your account</h1>
            <p className="mt-2 text-sm text-zinc-600">Enter your details to get started.</p>

            <Form action="/register" method="post" className="mt-8 space-y-5">
                {({ errors, processing }) => (
                    <>
                        <div>
                            <label htmlFor="name" className="block text-sm font-medium text-zinc-800">Name</label>
                            <input id="name" name="name" type="text" autoComplete="name" required className="mt-1 w-full rounded-md border border-zinc-300 px-3 py-2 text-zinc-900 shadow-sm focus:border-zinc-600 focus:outline-none" />
                            {errors.name && <p className="mt-1 text-sm text-red-600">{errors.name}</p>}
                        </div>
                        <div>
                            <label htmlFor="email" className="block text-sm font-medium text-zinc-800">Email</label>
                            <input id="email" name="email" type="email" autoComplete="email" required className="mt-1 w-full rounded-md border border-zinc-300 px-3 py-2 text-zinc-900 shadow-sm focus:border-zinc-600 focus:outline-none" />
                            {errors.email && <p className="mt-1 text-sm text-red-600">{errors.email}</p>}
                        </div>
                        <div>
                            <label htmlFor="password" className="block text-sm font-medium text-zinc-800">Password</label>
                            <input id="password" name="password" type="password" autoComplete="new-password" required className="mt-1 w-full rounded-md border border-zinc-300 px-3 py-2 text-zinc-900 shadow-sm focus:border-zinc-600 focus:outline-none" />
                            {errors.password && <p className="mt-1 text-sm text-red-600">{errors.password}</p>}
                        </div>
                        <div>
                            <label htmlFor="password_confirmation" className="block text-sm font-medium text-zinc-800">Confirm password</label>
                            <input id="password_confirmation" name="password_confirmation" type="password" autoComplete="new-password" required className="mt-1 w-full rounded-md border border-zinc-300 px-3 py-2 text-zinc-900 shadow-sm focus:border-zinc-600 focus:outline-none" />
                        </div>
                        <button type="submit" disabled={processing} className="w-full rounded-md bg-zinc-900 px-4 py-2 font-medium text-white hover:bg-zinc-700 disabled:opacity-60">
                            {processing ? 'Creating account…' : 'Create account'}
                        </button>
                    </>
                )}
            </Form>

            <p className="mt-6 text-sm text-zinc-600">Already registered? <Link href="/login" className="font-medium text-zinc-900 underline">Sign in</Link></p>
        </main>
    );
}
