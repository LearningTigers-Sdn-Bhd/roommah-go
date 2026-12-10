import { Link } from '@inertiajs/react';
import { ArrowLeft } from 'lucide-react';
import type { ReactNode } from 'react';

import { editorialHeading } from '@/components/public/public-styles';

import terrace from '../../images/roommah-terrace.webp';

export function AuthShell({
    title,
    description,
    children,
}: {
    title: string;
    description: string;
    children: ReactNode;
}) {
    return (
        <main className="grid min-h-dvh bg-background text-foreground lg:grid-cols-[1fr_1.08fr]">
            <div className="grid grid-rows-[auto_1fr]">
                <header className="flex items-center justify-between gap-3 px-5 py-5 sm:px-9 lg:px-10">
                    <Link
                        href="/"
                        className="inline-flex min-h-10 items-center focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring"
                    >
                        <span className="sr-only">Roommah home</span>
                        <span
                            aria-hidden="true"
                            className="roommah-wordmark-mask aspect-[660/118] w-32 bg-current mask-contain mask-center mask-no-repeat"
                        />
                    </Link>
                    <Link
                        href="/"
                        className="inline-flex min-h-10 items-center gap-1.5 text-sm font-medium text-muted-foreground underline-offset-4 hover:text-foreground hover:underline focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-ring"
                    >
                        <ArrowLeft className="size-4" aria-hidden="true" />
                        Back to site
                    </Link>
                </header>

                <section
                    aria-labelledby="auth-title"
                    className="mx-auto flex w-full max-w-md flex-col justify-center gap-6 px-5 pt-4 pb-12 sm:px-8 lg:gap-8 lg:pb-20"
                >
                    <div className="flex flex-col gap-3">
                        <h1 id="auth-title" className={editorialHeading}>
                            {title}
                        </h1>
                        <p className="text-sm leading-relaxed text-muted-foreground sm:text-base">{description}</p>
                    </div>
                    {children}
                </section>
            </div>
            <div aria-hidden="true" className="relative m-4 ml-0 hidden overflow-hidden rounded-2xl lg:block">
                <img
                    src={terrace}
                    alt=""
                    width={940}
                    height={1410}
                    className="absolute inset-0 size-full object-cover object-[center_57%]"
                />
            </div>
        </main>
    );
}
