import { Head, Link } from '@inertiajs/react';

import { buttonVariants } from '@/components/ui/button';
import { PublicLayout } from '@/layouts/public-layout';

export default function Pricing() {
    return (
        <PublicLayout>
            <Head title="Roommah pricing" />
            <section className="flex max-w-2xl flex-col gap-5">
                <h1 className="text-4xl font-semibold tracking-tight sm:text-5xl">Pricing</h1>
                <p className="text-lg text-muted-foreground">
                    Pricing is being prepared. Tell us how many units you manage and which channels you use, and we’ll
                    follow up about your setup.
                </p>
                <Link href="/contact" className={buttonVariants({ className: 'self-start' })}>
                    Ask about pricing
                </Link>
            </section>
        </PublicLayout>
    );
}
