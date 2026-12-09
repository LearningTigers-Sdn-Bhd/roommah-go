import { numeric, selectOptions, TransportSelect, TransportToggle } from './fields';
import type { CrewMember, RunCrew } from '@/types/transport';

export function crewSelection(crew: RunCrew[] = []) {
    return {
        in_charge_id: crew.find((member) => member.in_charge)?.id ?? null,
        assistant_ids: crew.filter((member) => !member.in_charge).map((member) => member.id),
    };
}

export type CrewSelection = ReturnType<typeof crewSelection>;

export function CrewFields({
    crew,
    value,
    change,
    road,
}: {
    crew: CrewMember[];
    value: CrewSelection;
    change: (value: CrewSelection) => void;
    road?: boolean;
}) {
    const options = selectOptions(crew, value.in_charge_id);
    const assistants = crew.filter(
        (member) => member.id !== value.in_charge_id && (member.active || value.assistant_ids.includes(member.id)),
    );
    return (
        <div className="flex flex-col gap-3">
            <TransportSelect
                label={road ? 'Driver' : 'In charge'}
                name="in_charge_id"
                items={options}
                value={value.in_charge_id}
                empty={road ? 'No driver' : 'Nobody assigned'}
                change={(id) =>
                    change({
                        in_charge_id: numeric(id),
                        assistant_ids: id ? value.assistant_ids.filter((a) => String(a) !== id) : [],
                    })
                }
            />
            {!road && value.in_charge_id !== null && assistants.length > 0 && (
                <fieldset className="flex flex-col gap-2">
                    <legend className="mb-2 text-sm font-medium">Assistants</legend>
                    <div className="flex max-h-40 flex-wrap gap-3 overflow-auto">
                        {assistants.map((member) => (
                            <TransportToggle
                                key={member.id}
                                label={member.name}
                                name="assistant_ids"
                                checked={value.assistant_ids.includes(member.id)}
                                change={(checked) =>
                                    change({
                                        ...value,
                                        assistant_ids: checked
                                            ? [...value.assistant_ids, member.id]
                                            : value.assistant_ids.filter((id) => id !== member.id),
                                    })
                                }
                            />
                        ))}
                    </div>
                </fieldset>
            )}
        </div>
    );
}
