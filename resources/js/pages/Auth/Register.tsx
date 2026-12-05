import { Form, Link } from '@inertiajs/react';

export default function Register() {
    return <main className="mx-auto max-w-md px-6 py-16"><h1 className="text-3xl font-bold">Create account</h1><Form action="/register" method="post" className="mt-8 grid gap-4"><input name="name" required maxLength={255} placeholder="Name" className="rounded-lg border p-3" /><input name="email" type="email" required placeholder="Email" className="rounded-lg border p-3" /><input name="password" type="password" required minLength={8} placeholder="Password (8+ characters)" className="rounded-lg border p-3" /><input name="password_confirmation" type="password" required placeholder="Confirm password" className="rounded-lg border p-3" /><button className="rounded-lg bg-zinc-900 p-3 text-white">Register</button></Form><p className="mt-6">Have an account? <Link href="/login" className="underline">Sign in</Link></p></main>;
}
