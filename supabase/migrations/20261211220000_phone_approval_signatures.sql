-- Server-verifiable phone approval keys and one-time pairing challenges.
create table if not exists public.trusted_phone_keys (
    id uuid primary key default gen_random_uuid(),
    user_id uuid not null references auth.users(id) on delete cascade,
    public_key text not null,
    key_fingerprint text not null,
    status text not null default 'active' check (status in ('active','revoked')),
    created_at timestamptz not null default now(),
    last_used_at timestamptz,
    unique(user_id,key_fingerprint),
    unique(id,user_id)
);
create index if not exists trusted_phone_keys_user_status_idx
    on public.trusted_phone_keys(user_id,status);

create unique index if not exists trusted_phone_keys_one_active_per_user
    on public.trusted_phone_keys(user_id) where status='active';

create or replace function public.register_trusted_phone_key(
    p_user_id uuid,
    p_public_key text,
    p_key_fingerprint text
) returns void
language plpgsql
security definer
set search_path = ''
as $$
begin
  update public.trusted_phone_keys
  set status='revoked'
  where user_id=p_user_id and status='active'
    and key_fingerprint <> p_key_fingerprint;

  insert into public.trusted_phone_keys(user_id,public_key,key_fingerprint,status)
  values(p_user_id,p_public_key,p_key_fingerprint,'active')
  on conflict(user_id,key_fingerprint)
  do update set public_key=excluded.public_key,status='active';
end;
$$;

revoke all on function public.register_trusted_phone_key(uuid,text,text)
from public, anon, authenticated;
grant execute on function public.register_trusted_phone_key(uuid,text,text)
to service_role;


create table if not exists public.phone_approval_challenges (
    id uuid primary key default gen_random_uuid(),
    user_id uuid not null references auth.users(id) on delete cascade,
    pairing_session_id uuid not null references public.pairing_sessions(id) on delete cascade,
    challenge_hash text not null,
    pairing_code_hash text not null,
    expires_at timestamptz not null,
    consumed_at timestamptz,
    created_at timestamptz not null default now(),
    check (expires_at > created_at)
);
create index if not exists phone_approval_challenges_expiry_idx
    on public.phone_approval_challenges(expires_at);

alter table public.trusted_phone_keys enable row level security;
alter table public.phone_approval_challenges enable row level security;
revoke all on public.trusted_phone_keys, public.phone_approval_challenges from anon, authenticated;
grant all on public.trusted_phone_keys, public.phone_approval_challenges to service_role;

create or replace function public.consume_phone_approval_and_approve(
    p_challenge_id uuid,
    p_challenge_hash text,
    p_user_id uuid,
    p_session_id uuid,
    p_code_hash text
) returns jsonb
language plpgsql
security definer
set search_path = ''
as $$
declare c public.phone_approval_challenges%rowtype;
begin
  select * into c
  from public.phone_approval_challenges
  where id=p_challenge_id
  for update;

  if not found
     or c.user_id <> p_user_id
     or c.pairing_session_id <> p_session_id
     or c.challenge_hash <> p_challenge_hash
     or c.pairing_code_hash <> p_code_hash
     or c.consumed_at is not null
     or c.expires_at <= now() then
    return jsonb_build_object('status','challenge_rejected');
  end if;

  update public.phone_approval_challenges
  set consumed_at=now()
  where id=p_challenge_id;

  return public.approve_pairing_session(p_session_id,p_code_hash,p_user_id);
end;
$$;

revoke all on function public.consume_phone_approval_and_approve(uuid,text,uuid,uuid,text)
from public, anon, authenticated;
grant execute on function public.consume_phone_approval_and_approve(uuid,text,uuid,uuid,text)
to service_role;
