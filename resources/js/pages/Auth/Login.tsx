import { Form, Link } from '@inertiajs/react';

export default function Login() {
    return <main className="mx-auto max-w-md px-6 py-16"><h1 className="text-3xl font-bold">Sign in</h1><Form action="/login" method="post" className="mt-8 grid gap-4"><input name="email" type="email" required placeholder="Email" className="rounded-lg border p-3" /><input name="password" type="password" required placeholder="Password" className="rounded-lg border p-3" /><button className="rounded-lg bg-zinc-900 p-3 text-white">Sign in</button></Form><p className="mt-6">New here? <Link href="/register" className="underline">Create an account</Link></p></main>;
}
