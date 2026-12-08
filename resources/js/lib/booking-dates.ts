export function addBookingDays(day: string, days: number): string {
    if (!day) return '';
    const date = new Date(`${day}T00:00:00Z`);
    date.setUTCDate(date.getUTCDate() + days);
    return date.toISOString().slice(0, 10);
}
