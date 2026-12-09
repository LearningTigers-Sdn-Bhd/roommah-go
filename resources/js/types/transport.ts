export type Mode = 'boat' | 'road';
export type Direction = 'in' | 'out';
export type BoardDirection = Direction | 'both';
export type ChargeType = 'per_person' | 'private' | 'included' | 'own';
export type Option = { value: string; label: string };
export type Named = { id: number; name: string; active: boolean };

export type Vehicle = Named & {
    mode: Mode;
    registration: string | null;
    seats: number | null;
};

export type CrewMember = Named & {
    phone: string | null;
    works_for: string | null;
};

export type Fare = Named & {
    code: string;
    amount: string | null;
    charging_unit: 'per_guest' | 'per_item';
    auto_add: boolean;
    used_by: number;
};

export type Route = Named & {
    mode: Mode;
    place: string;
    minutes: number | null;
    seats: number | null;
    per_person_charge_item_id: number | null;
    private_charge_item_id: number | null;
    default_vehicle_id: number | null;
};

export type RouteRow = Route & {
    per_person_fare: string | null;
    private_fare: string | null;
    vehicle_name: string | null;
    departures: number;
};

export type Departure = {
    id: number;
    direction: Direction;
    leaves_at: string;
    arrives_at: string;
    pickup_point: string | null;
    seats: number | null;
    charge_item_id: number | null;
    default_vehicle_id: number | null;
    active: boolean;
    in_charge_id: number | null;
    assistant_ids: number[] | null;
    legs: number;
    runs: number;
};

export type RunCrew = { id: number; name: string; in_charge: boolean };
export type Sailing = {
    key: string;
    run_id: number | null;
    departure_id: number | null;
    direction: Direction;
    leaves_at: string;
    arrives_at: string;
    changed: boolean;
    place: string;
    vehicle_id: number | null;
    vehicle_name: string | null;
    limit: number | null;
    main: boolean;
    extra: boolean;
    cancelled: boolean;
    route_archived: boolean;
    boats: number;
    crew: RunCrew[];
    pax: number;
};

export type Leg = {
    id: number;
    stay_id: number;
    mode: Mode;
    direction: Direction;
    charge_type: ChargeType;
    route_id: number | null;
    departure_id: number | null;
    run_id: number | null;
    time: string | null;
    flight_number: string | null;
    bags: number | null;
    note: string | null;
};

export type LegSlot = {
    mode: Mode;
    direction: Direction;
    label: string;
    date: string;
    editable: boolean;
    leg: Leg | null;
    route_name: string | null;
    charge_types: Option[];
    assigned: Sailing | null;
    departures: Sailing[];
};

export type GuestRow = {
    stay_id: number;
    reference: string;
    direction: Direction;
    status: string;
    adults: number;
    children: number;
    guest: string;
    phone: string | null;
    source: string;
    room: string;
};

export type LegRow = GuestRow &
    Leg & {
        run_key: string;
        charge_label: string;
        route_name: string | null;
        route_minutes: number | null;
        place: string | null;
        ticked: boolean;
        vehicle_id: number | null;
        vehicle_name: string | null;
        vehicle_registration: string | null;
        vehicle_seats: number | null;
        driver_id: number | null;
        driver_name: string | null;
        driver_works_for: string | null;
    };

export type Job = {
    id: number;
    job_type: string;
    leaves_at: string;
    vehicle_id: number | null;
    vehicle_name: string | null;
    done_at: string | null;
    note: string | null;
    crew: RunCrew[];
};

export type DispatchProps = {
    base: string;
    date: string;
    mode: Mode;
    directions: Option[];
    canManage: boolean;
    canDispatch: boolean;
    vehicles?: Vehicle[];
    crew?: CrewMember[];
    jobTypes?: Option[];
};

export type BoatBoard = { legs: LegRow[]; jobs: Job[]; sailings: Sailing[]; not_set: GuestRow[] };
export type TransferBoard = { legs: LegRow[]; jobs: Job[] };
