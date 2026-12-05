import { Form, Link } from '@inertiajs/react';

type User = { name: string; email: string } | null;
export default function MailDemo({ user }: { user: User }) {
    return <main className="mx-auto max-w-2xl px-6 py-16"><Link href="/" className="text-sm underline">← Tasks</Link><h1 className="mt-6 text-3xl font-bold">Mail</h1><p className="mt-3 text-zinc-600">Laravel Go includes log, Resend, Amazon SES and failover mailers. Local mail uses the log mailer, so no external account or credentials are needed.</p>{user ? <Form action="/mail" method="post" className="mt-8"><p>Send a sample message to <strong>{user.email}</strong>.</p><button className="mt-4 rounded-lg bg-zinc-900 px-5 py-3 text-white">Send sample email</button></Form> : <p className="mt-8">Sign in to send a sample. <Link href="/login" className="underline">Sign in</Link></p>}</main>;
}
