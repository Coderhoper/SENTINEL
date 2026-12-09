-- Sentinel foundation schema.
-- Apply only to a NEW, dedicated Sentinel Supabase project.
-- All sensitive mutations are performed through the authenticated Go backend.
-- The mobile client receives read-only access scoped by auth.uid().

create extension if not exists pgcrypto;

create table if not exists public.profiles (
    user_id uuid primary key references auth.users(id) on delete cascade,
    display_name text,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now()
);

create table if not exists public.devices (
    id uuid primary key default gen_random_uuid(),
    user_id uuid not null references auth.users(id) on delete cascade,
    device_name text not null check (char_length(device_name) between 1 and 100),
    platform text not null check (platform in ('windows', 'ubuntu')),
    agent_version text,
    public_key text not null,
    status text not null default 'pending' check (status in ('pending', 'active', 'revoked')),
    enrolled_at timestamptz,
    last_seen_at timestamptz,
    created_at timestamptz not null default now(),
    updated_at timestamptz not null default now(),
    unique (id, user_id)
);
create index if not exists devices_user_id_idx on public.devices(user_id);

create table if not exists public.device_status (
    id uuid primary key default gen_random_uuid(),
    device_id uuid not null references public.devices(id) on delete cascade,
    user_id uuid not null references auth.users(id) on delete cascade,
    is_online boolean not null default false,
    os_version text,
    agent_version text,
    cpu_percent numeric(5,2) check (cpu_percent between 0 and 100),
    memory_used_bytes bigint check (memory_used_bytes >= 0),
    memory_total_bytes bigint check (memory_total_bytes >= 0),
    disk_free_bytes bigint check (disk_free_bytes >= 0),
    disk_total_bytes bigint check (disk_total_bytes >= 0),
    battery_percent numeric(5,2) check (battery_percent between 0 and 100),
    observed_at timestamptz not null default now()
);
create index if not exists device_status_device_observed_idx
    on public.device_status(device_id, observed_at desc);

create table if not exists public.locations (
    id uuid primary key default gen_random_uuid(),
    device_id uuid not null references public.devices(id) on delete cascade,
    user_id uuid not null references auth.users(id) on delete cascade,
    source text not null check (source in ('os_location', 'wifi_positioning', 'ip_approximation')),
    latitude double precision check (latitude between -90 and 90),
    longitude double precision check (longitude between -180 and 180),
    accuracy_meters double precision check (accuracy_meters >= 0),
    observed_at timestamptz not null,
    created_at timestamptz not null default now()
);
create index if not exists locations_device_observed_idx
    on public.locations(device_id, observed_at desc);

-- Store a logical identifier and display label only. Actual filesystem paths stay
-- encrypted in the local agent configuration and are never exposed by this table.
create table if not exists public.protected_roots (
    id uuid primary key default gen_random_uuid(),
    device_id uuid not null references public.devices(id) on delete cascade,
    user_id uuid not null references auth.users(id) on delete cascade,
    root_label text not null check (char_length(root_label) between 1 and 100),
    root_token text not null,
    enabled boolean not null default true,
    created_at timestamptz not null default now(),
    unique (device_id, root_token)
);
create index if not exists protected_roots_device_idx on public.protected_roots(device_id);

create table if not exists public.access_requests (
    id uuid primary key default gen_random_uuid(),
    device_id uuid not null references public.devices(id) on delete cascade,
    user_id uuid not null references auth.users(id) on delete cascade,
    operation text not null check (operation in ('list_files', 'download_file', 'upload_file', 'move_to_quarantine', 'lock_device')),
    resource_token text,
    status text not null default 'pending' check (status in ('pending', 'approved', 'rejected', 'expired', 'cancelled')),
    requested_at timestamptz not null default now(),
    expires_at timestamptz not null,
    decided_at timestamptz,
    decision_device_id uuid,
    check (expires_at > requested_at)
);
create index if not exists access_requests_user_status_idx
    on public.access_requests(user_id, status, requested_at desc);

create table if not exists public.commands (
    id uuid primary key default gen_random_uuid(),
    device_id uuid not null references public.devices(id) on delete cascade,
    user_id uuid not null references auth.users(id) on delete cascade,
    access_request_id uuid references public.access_requests(id),
    command_type text not null check (command_type in ('heartbeat', 'collect_status', 'report_location', 'lock_device', 'list_files', 'download_file', 'upload_file', 'move_to_quarantine')),
    payload jsonb not null default '{}'::jsonb,
    nonce uuid not null default gen_random_uuid(),
    status text not null default 'queued' check (status in ('queued', 'delivered', 'running', 'succeeded', 'failed', 'rejected', 'expired', 'cancelled')),
    signature text,
    created_at timestamptz not null default now(),
    expires_at timestamptz not null,
    delivered_at timestamptz,
    completed_at timestamptz,
    unique (device_id, nonce),
    check (expires_at > created_at)
);
create index if not exists commands_device_queue_idx
    on public.commands(device_id, status, created_at);

create table if not exists public.command_results (
    id uuid primary key default gen_random_uuid(),
    command_id uuid not null references public.commands(id) on delete cascade,
    device_id uuid not null references public.devices(id) on delete cascade,
    user_id uuid not null references auth.users(id) on delete cascade,
    result_code text not null,
    safe_summary text,
    created_at timestamptz not null default now()
);
create index if not exists command_results_command_idx on public.command_results(command_id);

create table if not exists public.security_events (
    id uuid primary key default gen_random_uuid(),
    device_id uuid references public.devices(id) on delete set null,
    user_id uuid not null references auth.users(id) on delete cascade,
    event_type text not null,
    severity text not null default 'info' check (severity in ('info', 'warning', 'critical')),
    summary text not null,
    metadata jsonb not null default '{}'::jsonb,
    occurred_at timestamptz not null default now()
);
create index if not exists security_events_user_occurred_idx
    on public.security_events(user_id, occurred_at desc);

create table if not exists public.file_transfers (
    id uuid primary key default gen_random_uuid(),
    device_id uuid not null references public.devices(id) on delete cascade,
    user_id uuid not null references auth.users(id) on delete cascade,
    direction text not null check (direction in ('download_from_device', 'upload_to_device')),
    file_name text not null,
    size_bytes bigint check (size_bytes >= 0),
    status text not null default 'pending' check (status in ('pending', 'in_progress', 'completed', 'failed', 'cancelled')),
    created_at timestamptz not null default now(),
    completed_at timestamptz
);
create index if not exists file_transfers_user_created_idx
    on public.file_transfers(user_id, created_at desc);

create table if not exists public.trusted_sessions (
    id uuid primary key default gen_random_uuid(),
    user_id uuid not null references auth.users(id) on delete cascade,
    phone_key_fingerprint text not null,
    device_label text not null,
    status text not null default 'active' check (status in ('active', 'revoked')),
    created_at timestamptz not null default now(),
    last_used_at timestamptz,
    revoked_at timestamptz
);
create index if not exists trusted_sessions_user_status_idx
    on public.trusted_sessions(user_id, status);

create table if not exists public.backup_jobs (
    id uuid primary key default gen_random_uuid(),
    device_id uuid not null references public.devices(id) on delete cascade,
    user_id uuid not null references auth.users(id) on delete cascade,
    root_token text not null,
    status text not null default 'scheduled' check (status in ('scheduled', 'running', 'completed', 'failed', 'cancelled')),
    schedule text,
    last_run_at timestamptz,
    created_at timestamptz not null default now()
);
create index if not exists backup_jobs_user_status_idx on public.backup_jobs(user_id, status);

-- Defense in depth: RLS on every table in the exposed public schema.
alter table public.profiles enable row level security;
alter table public.devices enable row level security;
alter table public.device_status enable row level security;
alter table public.locations enable row level security;
alter table public.protected_roots enable row level security;
alter table public.access_requests enable row level security;
alter table public.commands enable row level security;
alter table public.command_results enable row level security;
alter table public.security_events enable row level security;
alter table public.file_transfers enable row level security;
alter table public.trusted_sessions enable row level security;
alter table public.backup_jobs enable row level security;

-- No anonymous access. Mobile client is read-only in this foundation phase.
revoke all on public.profiles, public.devices, public.device_status, public.locations,
    public.protected_roots, public.access_requests, public.commands, public.command_results,
    public.security_events, public.file_transfers, public.trusted_sessions, public.backup_jobs
from anon, authenticated;

grant select on public.profiles, public.devices, public.device_status, public.locations,
    public.protected_roots, public.access_requests, public.commands, public.command_results,
    public.security_events, public.file_transfers, public.trusted_sessions, public.backup_jobs
to authenticated;

create policy "profile owner can read profile"
on public.profiles for select to authenticated
using ((select auth.uid()) = user_id);

create policy "device owner can read devices"
on public.devices for select to authenticated
using ((select auth.uid()) = user_id);

create policy "device owner can read status"
on public.device_status for select to authenticated
using ((select auth.uid()) = user_id);

create policy "device owner can read locations"
on public.locations for select to authenticated
using ((select auth.uid()) = user_id);

create policy "device owner can read protected root labels"
on public.protected_roots for select to authenticated
using ((select auth.uid()) = user_id);

create policy "device owner can read access requests"
on public.access_requests for select to authenticated
using ((select auth.uid()) = user_id);

create policy "device owner can read commands"
on public.commands for select to authenticated
using ((select auth.uid()) = user_id);

create policy "device owner can read command results"
on public.command_results for select to authenticated
using ((select auth.uid()) = user_id);

create policy "device owner can read security events"
on public.security_events for select to authenticated
using ((select auth.uid()) = user_id);

create policy "device owner can read file transfer history"
on public.file_transfers for select to authenticated
using ((select auth.uid()) = user_id);

create policy "user can read own trusted sessions"
on public.trusted_sessions for select to authenticated
using ((select auth.uid()) = user_id);

create policy "device owner can read backup jobs"
on public.backup_jobs for select to authenticated
using ((select auth.uid()) = user_id);

-- No client-side INSERT/UPDATE/DELETE policies are intentionally provided.
-- Backend mutations must enforce ownership and operation-specific authorization.
