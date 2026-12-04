import { Badge } from '@/components/ui/badge';
import type { BadgeData, Tone } from '@/types/pms';

const toneVariant: Record<Tone, 'secondary' | 'info' | 'success' | 'warning' | 'error'> = {
    neutral: 'secondary',
    info: 'info',
    success: 'success',
    warning: 'warning',
    danger: 'error',
};

export function StatusBadge({ badge }: { badge: BadgeData }) {
    return <Badge variant={toneVariant[badge.tone]}>{badge.label}</Badge>;
}
