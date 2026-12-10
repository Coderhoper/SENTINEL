# Live device inventory API

The first live dashboard integration endpoint is:

`GET /v1/devices`

## Server configuration

Set these variables in the Go API runtime (never in browser code):

- `SUPABASE_URL`: project URL.
- `SUPABASE_PUBLISHABLE_KEY` (or legacy `SUPABASE_ANON_KEY`): used by Supabase Auth token verification.
- `SUPABASE_SERVICE_ROLE_KEY`: server-only key used by the inventory store and existing pairing service.

Use the current Supabase secret key instead of the legacy service-role key when the project has migrated to the new key format; update the server configuration name and authorization header handling together before switching. Never put a secret/service key in the dashboard, Android app, or desktop agent.

## Request

Send the signed-in operator's Supabase access token:

```http
GET /v1/devices
Authorization: Bearer <supabase-access-token>
```

Successful response:

```json
{
  "devices": [
    {
      "id": "device-uuid",
      "device_name": "Workstation",
      "platform": "windows",
      "status": "active",
      "created_at": "2026-12-10T10:00:00Z"
    }
  ]
}
```

The API takes the owner ID from the verified Supabase identity and applies `user_id=eq.<authenticated-user-id>` to the database query. The endpoint caps results at 200 devices and returns an empty array when the account has no enrolled devices.

## Supabase Data API requirement

The Go service reads `public.devices` through Supabase's PostgREST endpoint. Confirm that `devices` is exposed to the Data API in the project's Data API settings. RLS remains enabled; the service credential is server-only and the query also enforces owner filtering in application code.

## Current scope

This endpoint provides inventory metadata only. Device status freshness still depends on the existing pairing/enrollment data. The signed desktop-agent heartbeat endpoint is `POST /v1/agent/heartbeat`. It verifies an Ed25519 signature using the enrolled device public key, rejects stale timestamps and invalid/replayed UUID nonces, and records device status through the `record_device_heartbeat` database function. The database function and nonce table are defined in `supabase/migrations/20261210130000_device_heartbeat.sql`.

Apply that migration manually before enabling heartbeat ingestion. The API requires the server-only `SUPABASE_SERVICE_ROLE_KEY`. The agent sends only device ID, OS/runtime identification, and agent version; it does not send file contents, location, or remote commands. No migration is applied and no hosted Supabase settings are changed by this code change.
