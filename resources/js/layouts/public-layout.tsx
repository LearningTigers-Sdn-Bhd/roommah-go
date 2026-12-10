import { Link } from '@inertiajs/react';
import { ArrowUp, ArrowUpRight } from 'lucide-react';
import { type ReactNode, useEffect, useState } from 'react';

import { Reveal } from '@/components/public/reveal';
import { publicWidth } from '@/components/public/public-styles';
import { cn } from '@/lib/utils';
import wordmark from '../../images/roommah-wordmark.png';

const sections = [
    { href: '#features', label: 'Features' },
    { href: '#pricing', label: 'Pricing' },
    { href: '#contact', label: 'Contact' },
];

export function PublicLayout({ children }: { children: ReactNode }) {
    const [scrolled, setScrolled] = useState(false);

    useEffect(() => {
        const update = () => setScrolled(window.scrollY > 24);

        update();
        window.addEventListener('scroll', update, { passive: true });
        return () => window.removeEventListener('scroll', update);
    }, []);

    return (
        <div
            id="top"
            className="marketing relative flex min-h-screen flex-col bg-background text-foreground [&_:is(a,summary):focus-visible]:outline-2 [&_:is(a,summary):focus-visible]:outline-offset-4 [&_:is(a,summary):focus-visible]:outline-ring"
        >
            <a
                href="#page-content"
                className="sr-only rounded-md bg-primary p-3 text-primary-foreground focus:not-sr-only focus:absolute focus:top-2 focus:left-2 focus:z-40"
            >
                Skip to content
            </a>
            <header
                data-scrolled={scrolled || undefined}
                className={cn(
                    'fixed inset-x-0 top-0 z-30 border-b border-transparent motion-safe:transition-colors motion-safe:duration-200',
                    scrolled &&
                        'border-(--nav-border) bg-(--home-light) text-(--home-shade) [--ring:var(--home-cobalt)]',
                )}
            >
                <div
                    aria-hidden="true"
                    className={cn(
                        'pointer-events-none absolute inset-x-0 top-0 -bottom-8 -z-10 bg-(image:--nav-scrim) motion-safe:transition-opacity motion-safe:duration-200',
                        scrolled && 'opacity-0',
                    )}
                />
                <div
                    className={cn(
                        publicWidth,
                        'grid items-center gap-x-3 gap-y-2 border-b py-3.5 motion-safe:transition-[padding] motion-safe:duration-200 sm:grid-cols-[1fr_auto_1fr] sm:py-5',
                        scrolled ? 'border-transparent py-1.5 sm:py-2.5' : 'border-(--home-light)/30',
                    )}
                >
                    <a href="#top" className="col-start-1 row-start-1 flex min-h-10 w-fit items-center">
                        <span className="sr-only">Roommah</span>
                        <span
                            aria-hidden="true"
                            className="roommah-wordmark-mask aspect-[660/118] w-36 bg-current mask-contain mask-center mask-no-repeat"
                        />
                    </a>
                    <nav
                        aria-label="Main navigation"
                        className="col-span-2 row-start-2 flex flex-wrap items-center gap-5 text-sm sm:col-span-1 sm:col-start-2 sm:row-start-1 sm:gap-8"
                    >
                        {sections.map(({ href, label }) => (
                            <a
                                key={href}
                                href={href}
                                className={cn(
                                    'py-1 font-medium underline-offset-4 hover:underline',
                                    scrolled && 'hover:text-(--home-cobalt)',
                                )}
                            >
                                {label}
                            </a>
                        ))}
                    </nav>
                    <Link
                        href="/login"
                        className={cn(
                            'col-start-2 row-start-1 inline-flex min-h-9 items-center gap-1.5 justify-self-end border border-transparent px-2.5 text-sm font-semibold sm:col-start-3',
                            scrolled
                                ? 'border-current hover:text-(--home-cobalt)'
                                : 'underline-offset-4 hover:underline',
                        )}
                    >
                        Sign in <ArrowUpRight className="size-4" aria-hidden="true" />
                    </Link>
                </div>
            </header>
            <main
                id="page-content"
                tabIndex={-1}
                className="flex flex-1 flex-col [&_[id]]:scroll-mt-26 sm:[&_[id]]:scroll-mt-20"
            >
                {children}
            </main>
            <footer className="border-t border-border bg-(--home-shade)">
                <Reveal
                    className={cn(
                        publicWidth,
                        'grid gap-x-8 gap-y-7 pt-10 pb-8 sm:grid-cols-2 lg:grid-cols-[1.5fr_1fr_1fr] lg:pt-14',
                    )}
                >
                    <div className="flex flex-col gap-3 sm:col-span-2 lg:col-span-1">
                        <a href="#top" className="w-fit">
                            <img src={wordmark} alt="Roommah" width={660} height={118} className="h-auto w-44" />
                        </a>
                        <p className="max-w-xs text-sm leading-relaxed text-muted-foreground">
                            Property management for homestays, serviced apartments and short-stay portfolios in Malaysia
                            and Southeast Asia.
                        </p>
                    </div>
                    <nav aria-label="Product" className="flex flex-col items-start gap-3 text-sm text-muted-foreground">
                        <h2 className="font-semibold text-foreground">Product</h2>
                        <a href="#features" className="hover:text-primary">
                            Features
                        </a>
                        <a href="#product-tour" className="hover:text-primary">
                            Interactive tour
                        </a>
                        <a href="#pricing" className="hover:text-primary">
                            Pricing &amp; setup
                        </a>
                    </nav>
                    <nav
                        aria-label="Help and account"
                        className="flex flex-col items-start gap-3 text-sm text-muted-foreground"
                    >
                        <h2 className="font-semibold text-foreground">Help &amp; account</h2>
                        <a href="#faq" className="hover:text-primary">
                            Common questions
                        </a>
                        <a href="#contact" className="hover:text-primary">
                            Send an enquiry
                        </a>
                        <Link href="/login" className="inline-flex items-center gap-1.5 hover:text-primary">
                            Staff sign in <ArrowUpRight className="size-3.5" aria-hidden="true" />
                        </Link>
                    </nav>
                    <div className="flex flex-wrap items-center justify-between gap-4 border-t border-border pt-5 text-sm text-muted-foreground sm:col-span-2 lg:col-span-3">
                        <small>© Roommah</small>
                        <a href="#top" className="inline-flex items-center gap-1.5 hover:text-primary">
                            Back to top <ArrowUp className="size-4" aria-hidden="true" />
                        </a>
                    </div>
                </Reveal>
            </footer>
        </div>
    );
}
