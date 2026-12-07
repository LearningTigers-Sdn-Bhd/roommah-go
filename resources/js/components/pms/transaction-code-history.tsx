export type CodeVersion = {
    code: string;
    name: string;
    effective_from: string | null;
    recorded_on: string;
    changed_by: string | null;
};

export type CatalogueHistory = Record<string, CodeVersion[]>;

export function TransactionCodeHistory({ history }: { history: CodeVersion[] }) {
    return (
        <>
            <p className="text-sm text-muted-foreground">Past reports will show the new code.</p>
            {history.length >= 2 && (
                <details className="text-sm">
                    <summary className="cursor-pointer">Code history ({history.length})</summary>
                    <ul className="mt-2 grid gap-1 text-muted-foreground">
                        {history.map((version) => (
                            <li
                                key={`${version.effective_from ?? version.recorded_on}-${version.code}-${version.name}`}
                            >
                                {version.effective_from
                                    ? `From ${version.effective_from}`
                                    : `Recorded ${version.recorded_on}`}
                                {' · '}
                                <span className="font-mono">{version.code}</span>
                                {' · '}
                                {version.name}
                                {version.changed_by
                                    ? ` · ${version.changed_by}`
                                    : version.effective_from && ' · Original'}
                            </li>
                        ))}
                    </ul>
                </details>
            )}
        </>
    );
}
