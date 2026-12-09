import { Head } from '@inertiajs/react';
import { BoatsBoard } from '@/components/pms/transport/boat-board';
import { AppLayout } from '@/layouts/app-layout';
import type { BoatBoard, DispatchProps } from '@/types/transport';

export default function Boats(props: DispatchProps & { board: BoatBoard }) {
    return (
        <AppLayout title="Boat trips">
            <Head title="Boat trips" />
            <BoatsBoard key={props.date} {...props} />
        </AppLayout>
    );
}
