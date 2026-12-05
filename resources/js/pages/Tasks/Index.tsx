import { Form } from '@inertiajs/react';
import { Link } from '@inertiajs/react';

type Task = { id: number; title: string; done: boolean };

export default function Index({ tasks }: { tasks: Task[] }) {
    return <main className="mx-auto max-w-3xl px-6 py-16 text-zinc-900">
        <p className="text-sm font-semibold uppercase tracking-widest text-red-600">Laravel Go playground</p>
        <h1 className="mt-3 text-4xl font-bold">A small app, a full framework.</h1>
        <p className="mt-3 text-zinc-600">Postgres persistence, model queries, request validation, Inertia, sessions, cache, queued jobs and authentication.</p>
        <nav className="mt-5 flex gap-4 text-sm underline"><Link href="/mail">Try mail</Link><Form action="/logout" method="post"><button>Sign out</button></Form></nav>
        <Form action="/tasks" method="post" className="mt-10 flex gap-3">
            <input name="title" required maxLength={255} placeholder="A task to try" className="min-w-0 flex-1 rounded-lg border px-4 py-3" />
            <button className="rounded-lg bg-zinc-900 px-5 py-3 font-medium text-white">Add task</button>
        </Form>
        <ul className="mt-8 divide-y rounded-xl border">
            {tasks.map((task) => <li key={task.id} className="flex items-center gap-3 p-4">
                <Form action={`/tasks/${task.id}/toggle`} method="patch">
                    <button aria-label={task.done ? 'Reopen task' : 'Complete task'} className="size-5 rounded-full border">{task.done ? '✓' : ''}</button>
                </Form>
                <span className={task.done ? 'flex-1 text-zinc-400 line-through' : 'flex-1'}>{task.title}</span>
                <Form action={`/tasks/${task.id}`} method="delete"><button className="text-sm text-zinc-500">Delete</button></Form>
            </li>)}
            {tasks.length === 0 && <li className="p-6 text-center text-zinc-500">Add a task to exercise the full request-to-database flow.</li>}
        </ul>
    </main>;
}
