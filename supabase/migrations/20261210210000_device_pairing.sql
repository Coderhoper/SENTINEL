-- Short-lived desktop pairing sessions. The phone must be authenticated to approve.
create table if not exists public.pairing_sessions (
    id uuid primary key default gen_random_uuid(),
    device_name text not null check (char_length(device_name) between 1 and 100),
    platform text not null check (platform in ('windows','ubuntu')),
    public_key text not null,
    pairing_code_hash text not null,
    poll_secret_hash text not null,
    status text not null default 'pending' check (status in ('pending','approved','claimed','expired','rejected')),
    user_id uuid references auth.users(id) on delete cascade,
    device_id uuid references public.devices(id) on delete set null,
    created_at timestamptz not null default now(),
    expires_at timestamptz not null,
    approved_at timestamptz,
    claimed_at timestamptz,
    attempts integer not null default 0 check (attempts between 0 and 10),
    check (expires_at > created_at)
);
create index if not exists pairing_sessions_expiry_idx on public.pairing_sessions(expires_at);
alter table public.pairing_sessions enable row level security;
revoke all on public.pairing_sessions from anon, authenticated;
grant all on public.pairing_sessions to service_role;

create or replace function public.approve_pairing_session(p_session_id uuid, p_code_hash text, p_user_id uuid)
returns jsonb
language plpgsql
security definer
set search_path = ''
as $$
declare s public.pairing_sessions%rowtype; new_device_id uuid;
begin
  select * into s from public.pairing_sessions where id=p_session_id for update;
  if not found then raise exception 'pairing session not found'; end if;
  if s.status <> 'pending' or s.expires_at <= now() or s.attempts >= 5 then
    if s.expires_at<=now() then update public.pairing_sessions set status='expired' where id=p_session_id; return jsonb_build_object('status','expired'); end if;
    return jsonb_build_object('status','unavailable');
  end if;
  if s.pairing_code_hash <> p_code_hash then
    update public.pairing_sessions set attempts=attempts+1 where id=p_session_id;
    return jsonb_build_object('status','rejected');
  end if;
  insert into public.devices(user_id,device_name,platform,public_key,status,enrolled_at)
  values(p_user_id,s.device_name,s.platform,s.public_key,'active',now())
  returning id into new_device_id;
  update public.pairing_sessions set status='approved',user_id=p_user_id,device_id=new_device_id,approved_at=now()
  where id=p_session_id;
  return jsonb_build_object('status','approved','device_id',new_device_id);
end;
$$;

create or replace function public.claim_pairing_session(p_session_id uuid, p_poll_secret_hash text)
returns jsonb
language plpgsql
security definer
set search_path = ''
as $$
declare s public.pairing_sessions%rowtype;
begin
  select * into s from public.pairing_sessions where id=p_session_id for update;
  if not found or s.poll_secret_hash <> p_poll_secret_hash then
    raise exception 'pairing credentials rejected';
  end if;

  -- A response can be lost after the transaction commits. Permit the same
  -- high-entropy poll secret to retrieve the same enrollment result on retry.
  if s.status='claimed' then
    return jsonb_build_object(
      'status','claimed',
      'device_id',s.device_id,
      'device_name',s.device_name,
      'platform',s.platform,
      'public_key',s.public_key
    );
  end if;

  -- Approval creates an active device row. If the desktop never claims before
  -- the five-minute session expiry, revoke that orphaned enrollment.
  if s.expires_at<=now() then
    if s.status='approved' and s.device_id is not null then
      update public.devices
      set status='revoked',updated_at=now()
      where id=s.device_id and user_id=s.user_id and status='active';
    end if;
    if s.status in ('pending','approved') then
      update public.pairing_sessions set status='expired' where id=p_session_id;
    end if;
    return jsonb_build_object('status','expired');
  end if;

  if s.status='pending' then return jsonb_build_object('status','pending'); end if;
  if s.status<>'approved' then return jsonb_build_object('status',s.status); end if;

  update public.pairing_sessions set status='claimed',claimed_at=now() where id=p_session_id;
  return jsonb_build_object(
    'status','claimed',
    'device_id',s.device_id,
    'device_name',s.device_name,
    'platform',s.platform,
    'public_key',s.public_key
  );
end;
$$;

revoke all on function public.approve_pairing_session(uuid,text,uuid) from public, anon, authenticated;
revoke all on function public.claim_pairing_session(uuid,text) from public, anon, authenticated;
grant execute on function public.approve_pairing_session(uuid,text,uuid) to service_role;
grant execute on function public.claim_pairing_session(uuid,text) to service_role;
