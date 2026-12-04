import { AppearancePicker } from '@/components/pms/appearance-picker';
import { Button } from '@/components/ui/button';

const statuses = ['success', 'warning', 'info', 'destructive'] as const;

const statusClasses: Record<(typeof statuses)[number], string> = {
    success: 'bg-success text-success-foreground',
    warning: 'bg-warning text-warning-foreground',
    info: 'bg-info text-info-foreground',
    destructive: 'bg-destructive text-white',
};

// Local-only preview of the Roommah themes (see DESIGN.md). Registered only when APP_ENV=local.
export default function Show() {
    return (
        <main className="mx-auto flex min-h-screen max-w-3xl flex-col gap-8 p-8">
            <div className="h-32 rounded-xl" style={{ background: 'var(--gradient)' }} />
            <header className="flex flex-col gap-1">
                <h1 className="text-2xl font-semibold">Roommah design preview</h1>
                <p className="text-muted-foreground">
                    Pick a mode and a colour theme. Your choice is saved in this browser.
                </p>
            </header>
            <AppearancePicker />
            <section className="flex flex-col gap-3 rounded-xl border bg-card p-6 text-card-foreground">
                <h2 className="font-medium">Buttons</h2>
                <div className="flex flex-wrap gap-2">
                    <Button>Save booking</Button>
                    <Button variant="outline">Cancel</Button>
                    <Button variant="secondary">Secondary</Button>
                    <Button variant="ghost">Ghost</Button>
                    <Button variant="destructive">Delete</Button>
                    <Button loading>Saving</Button>
                </div>
            </section>
            <section className="flex flex-col gap-3 rounded-xl border bg-card p-6 text-card-foreground">
                <h2 className="font-medium">Status colours (same on every theme)</h2>
                <div className="flex flex-wrap gap-2">
                    {statuses.map((status) => (
                        <span
                            key={status}
                            className={`rounded-md px-2.5 py-1 text-sm capitalize ${statusClasses[status]}`}
                        >
                            {status}
                        </span>
                    ))}
                </div>
            </section>
        </main>
    );
}
