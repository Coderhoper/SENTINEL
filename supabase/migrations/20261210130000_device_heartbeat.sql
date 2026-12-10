-- Device-authenticated heartbeat replay protection and atomic status update.
-- Review and apply manually to the dedicated Sentinel Supabase project.
create table if not exists public.device_heartbeat_nonces (
    device_id uuid not null references public.devices(id) on delete cascade,
    nonce uuid not null,
    observed_at timestamptz not null,
    created_at timestamptz not null default now(),
    primary key (device_id, nonce)
);
alter table public.device_heartbeat_nonces enable row level security;
revoke all on public.device_heartbeat_nonces from anon, authenticated;

create or replace function public.record_device_heartbeat(
    p_device_id uuid, p_nonce uuid, p_observed_at timestamptz,
    p_os_version text, p_agent_version text
) returns void language plpgsql security definer
set search_path = public, pg_temp
as $$
declare v_user_id uuid;
begin
    if p_observed_at < now() - interval '2 minutes' or p_observed_at > now() + interval '30 seconds' then
        raise exception 'heartbeat timestamp outside accepted window' using errcode = '22023';
    end if;
    select user_id into v_user_id from public.devices
      where id = p_device_id and status = 'active' for update;
    if v_user_id is null then raise exception 'device is not active' using errcode = '42501'; end if;
    insert into public.device_heartbeat_nonces(device_id,nonce,observed_at) values(p_device_id,p_nonce,p_observed_at);
    update public.devices set last_seen_at=p_observed_at,
      agent_version=left(coalesce(p_agent_version,''),50),updated_at=now() where id=p_device_id;
    insert into public.device_status(device_id,user_id,is_online,os_version,agent_version,observed_at)
      values(p_device_id,v_user_id,true,left(coalesce(p_os_version,''),120),left(coalesce(p_agent_version,''),50),p_observed_at);
end;
$$;
revoke all on function public.record_device_heartbeat(uuid,uuid,timestamptz,text,text) from public,anon,authenticated;
grant execute on function public.record_device_heartbeat(uuid,uuid,timestamptz,text,text) to service_role;
