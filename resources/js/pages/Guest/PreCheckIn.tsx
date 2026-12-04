import { Form, Head, Link } from '@inertiajs/react';

import { StatusBadge } from '@/components/pms/status-badge';
import { Button, buttonVariants } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select';
import { GuestLayout } from '@/layouts/guest-layout';
import type { BadgeData, EnumOption } from '@/types/pms';

type Props = {
    propertyName: string;
    stay: {
        reference: string;
        arrivalDate: string;
        departureDate: string;
        nights: number;
        unitName: string;
        unitTypeName: string;
    };
    guest: {
        name: string;
        email: string | null;
        phone: string | null;
        nationalityCode: string | null;
        dateOfBirth: string | null;
        addressLine1: string | null;
        city: string | null;
        countryCode: string | null;
    };
    card: {
        number: string;
        status: BadgeData;
        isSigned: boolean;
        vehiclePlate: string | null;
        expectedArrivalTime: string | null;
        remarks: string | null;
    };
    documents: {
        id: number;
        docType: string;
        maskedNumber: string;
        hasFrontScan: boolean;
        hasBackScan: boolean;
    }[];
    docTypes: EnumOption[];
    urls: {
        saveDetails: string;
        uploadDocument: string;
        registrationCard: string;
    };
};

export default function GuestPreCheckIn({ propertyName, stay, guest, card, documents, docTypes, urls }: Props) {
    return (
        <GuestLayout propertyName={propertyName}>
            <Head title={`Pre-check-in · ${stay.reference}`} />

            <Card>
                <CardHeader className="flex flex-row items-center justify-between gap-2">
                    <div>
                        <CardTitle>Your stay ({stay.reference})</CardTitle>
                        <CardDescription className="tabular-nums">
                            {stay.arrivalDate} to {stay.departureDate} ({stay.nights} nights) · {stay.unitTypeName}
                            {stay.unitName ? ` (${stay.unitName})` : ''}
                        </CardDescription>
                    </div>
                    <StatusBadge badge={card.status} />
                </CardHeader>
                <CardContent className="flex items-center justify-between gap-2 text-sm">
                    <span className="font-mono text-xs text-muted-foreground">Card {card.number}</span>
                    <Link href={urls.registrationCard} className={buttonVariants({ size: 'sm' })}>
                        {card.isSigned ? 'View signed registration card' : 'Continue to registration card'}
                    </Link>
                </CardContent>
            </Card>

            {!card.isSigned && (
                <>
                    <Card>
                        <CardHeader>
                            <CardTitle>1. Guest details</CardTitle>
                            <CardDescription>Confirm your contact and arrival information.</CardDescription>
                        </CardHeader>
                        <CardContent>
                            <Form action={urls.saveDetails} method="post" className="grid gap-3 sm:grid-cols-2">
                                {({ processing, errors }) => (
                                    <>
                                        <div className="flex flex-col gap-1 sm:col-span-2">
                                            <Label htmlFor="guest_name">Full name</Label>
                                            <Input id="guest_name" name="name" defaultValue={guest.name} required />
                                            {errors.name && <p className="text-xs text-destructive">{errors.name}</p>}
                                        </div>
                                        <div className="flex flex-col gap-1">
                                            <Label htmlFor="guest_email">Email</Label>
                                            <Input
                                                id="guest_email"
                                                name="email"
                                                type="email"
                                                defaultValue={guest.email ?? ''}
                                            />
                                        </div>
                                        <div className="flex flex-col gap-1">
                                            <Label htmlFor="guest_phone">Phone</Label>
                                            <Input id="guest_phone" name="phone" defaultValue={guest.phone ?? ''} />
                                        </div>
                                        <div className="flex flex-col gap-1">
                                            <Label htmlFor="nationality_code">Nationality (2-letter code)</Label>
                                            <Input
                                                id="nationality_code"
                                                name="nationality_code"
                                                placeholder="MY"
                                                defaultValue={guest.nationalityCode ?? ''}
                                            />
                                        </div>
                                        <div className="flex flex-col gap-1">
                                            <Label htmlFor="expected_arrival_time">Expected arrival time</Label>
                                            <Input
                                                id="expected_arrival_time"
                                                name="expected_arrival_time"
                                                placeholder="15:30"
                                                defaultValue={card.expectedArrivalTime ?? ''}
                                            />
                                        </div>
                                        <div className="flex flex-col gap-1">
                                            <Label htmlFor="vehicle_plate">Vehicle plate (optional)</Label>
                                            <Input
                                                id="vehicle_plate"
                                                name="vehicle_plate"
                                                defaultValue={card.vehiclePlate ?? ''}
                                            />
                                        </div>
                                        <div className="flex flex-col gap-1">
                                            <Label htmlFor="city">City</Label>
                                            <Input id="city" name="city" defaultValue={guest.city ?? ''} />
                                        </div>
                                        <div className="flex flex-col gap-1 sm:col-span-2">
                                            <Label htmlFor="remarks">Special requests (optional)</Label>
                                            <Input id="remarks" name="remarks" defaultValue={card.remarks ?? ''} />
                                        </div>
                                        <div className="flex justify-end sm:col-span-2">
                                            <Button type="submit" loading={processing}>
                                                Save details
                                            </Button>
                                        </div>
                                    </>
                                )}
                            </Form>
                        </CardContent>
                    </Card>

                    <Card>
                        <CardHeader>
                            <CardTitle>2. Identity document</CardTitle>
                            <CardDescription>
                                Encrypted at rest and stored privately. Document numbers are masked after upload.
                            </CardDescription>
                        </CardHeader>
                        <CardContent className="flex flex-col gap-4">
                            {documents.length > 0 && (
                                <ul className="divide-y rounded-md border text-sm">
                                    {documents.map((doc) => (
                                        <li key={doc.id} className="flex items-center justify-between px-3 py-2">
                                            <span>
                                                {doc.docType} · <span className="font-mono">{doc.maskedNumber}</span>
                                            </span>
                                            <span className="text-xs text-muted-foreground">
                                                {doc.hasFrontScan ? 'Front scan saved' : 'Number saved'}
                                            </span>
                                        </li>
                                    ))}
                                </ul>
                            )}

                            <Form action={urls.uploadDocument} method="post" className="grid gap-3 sm:grid-cols-2">
                                {({ processing, errors }) => (
                                    <>
                                        <div className="flex flex-col gap-1">
                                            <Label htmlFor="doc_type">Document type</Label>
                                            <Select name="doc_type" items={docTypes} defaultValue={docTypes[0]?.value}>
                                                <SelectTrigger id="doc_type">
                                                    <SelectValue />
                                                </SelectTrigger>
                                                <SelectContent>
                                                    {docTypes.map((dt) => (
                                                        <SelectItem key={dt.value} value={dt.value}>
                                                            {dt.label}
                                                        </SelectItem>
                                                    ))}
                                                </SelectContent>
                                            </Select>
                                        </div>
                                        <div className="flex flex-col gap-1">
                                            <Label htmlFor="doc_number">Document number</Label>
                                            <Input id="doc_number" name="number" required />
                                            {errors.number && (
                                                <p className="text-xs text-destructive">{errors.number}</p>
                                            )}
                                        </div>
                                        <div className="flex flex-col gap-1 sm:col-span-2">
                                            <Label htmlFor="front_scan">ID photo or PDF (optional, max 10 MB)</Label>
                                            <Input
                                                id="front_scan"
                                                name="front_scan"
                                                type="file"
                                                accept="image/jpeg,image/png,image/webp,application/pdf"
                                            />
                                            {errors.front_scan && (
                                                <p className="text-xs text-destructive">{errors.front_scan}</p>
                                            )}
                                        </div>
                                        <div className="flex justify-end sm:col-span-2">
                                            <Button type="submit" variant="outline" loading={processing}>
                                                Upload ID document
                                            </Button>
                                        </div>
                                    </>
                                )}
                            </Form>
                        </CardContent>
                    </Card>
                </>
            )}
        </GuestLayout>
    );
}
