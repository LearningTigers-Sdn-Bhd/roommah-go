import { Head } from '@inertiajs/react';
import { TransfersBoard } from '@/components/pms/transport/transfer-board';
import { AppLayout } from '@/layouts/app-layout';
import type { DispatchProps, TransferBoard } from '@/types/transport';

export default function Transfers(props: DispatchProps & { board: TransferBoard }) {
    return (
        <AppLayout title="Transfers">
            <Head title="Transfers" />
            <TransfersBoard key={props.date} {...props} />
        </AppLayout>
    );
}
