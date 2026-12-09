import { Head, Link } from '@inertiajs/react';

import { AssistantChat } from '@/components/pms/ai-assistant/assistant-chat';
import { buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { GuestLayout } from '@/layouts/guest-layout';

type Guide = {
    propertyName: string;
    propertyAddress: string;
    propertyAbout?: string;
    contactPhone?: string;
    contactEmail?: string;
    checkInTime: string;
    checkOutTime: string;
    houseRules?: string;
    houseRuleItems?: string[];
};

export default function Lobby({ guide, chatUrl, walkInUrl }: { guide: Guide; chatUrl?: string; walkInUrl?: string }) {
    const contact = guide.contactEmail
        ? 'mailto:' + guide.contactEmail
        : guide.contactPhone
          ? 'tel:' + guide.contactPhone
          : undefined;
    return (
        <GuestLayout propertyName={guide.propertyName} subtitle="Property guide">
            <Head title={guide.propertyName} />
            <Card>
                <CardHeader className="flex flex-row items-center justify-between gap-2">
                    <CardTitle>Welcome to {guide.propertyName}</CardTitle>
                    {chatUrl && <AssistantChat url={chatUrl} contact={contact} persist />}
                </CardHeader>
                <CardContent className="grid gap-3 text-sm">
                    {guide.propertyAbout && <p>{guide.propertyAbout}</p>}
                    {guide.propertyAddress && <p>{guide.propertyAddress}</p>}
                    <p>
                        Check-in {guide.checkInTime} · Check-out {guide.checkOutTime}
                    </p>
                    {walkInUrl && (
                        <Link href={walkInUrl} className={buttonVariants({ className: 'self-start' })}>
                            Book a walk-in stay
                        </Link>
                    )}
                    {contact && (
                        <a className="underline" href={contact}>
                            Contact the property
                        </a>
                    )}
                </CardContent>
            </Card>
            {(guide.houseRules || guide.houseRuleItems?.length) && (
                <Card>
                    <CardHeader>
                        <CardTitle>House rules</CardTitle>
                    </CardHeader>
                    <CardContent className="grid gap-2 text-sm">
                        {guide.houseRules && <p className="whitespace-pre-wrap">{guide.houseRules}</p>}
                        {guide.houseRuleItems?.map((item) => (
                            <p key={item}>{item}</p>
                        ))}
                    </CardContent>
                </Card>
            )}
        </GuestLayout>
    );
}
