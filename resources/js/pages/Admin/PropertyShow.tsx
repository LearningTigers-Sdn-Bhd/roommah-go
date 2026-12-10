import { OverviewTab, type OverviewProps } from '@/components/pms/admin/property/overview-tab';
import { PropertyShell } from '@/components/pms/admin/property/shell';

export default function PropertyShow(props: OverviewProps) {
    return (
        <PropertyShell shell={props.shell} tab="overview">
            <OverviewTab {...props} />
        </PropertyShell>
    );
}
