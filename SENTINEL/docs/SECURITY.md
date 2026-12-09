# Sentinel security model

## Assets
- Personal files and folder names
- Device location and activity
- Device identity keys
- Phone identity key
- Supabase sessions and backend secrets
- Remote-operation approvals and audit events

## Threats
- Stolen phone or laptop
- Stolen session token
- Compromised cloud account
- Replay or forged command
- Path traversal and symlink escape
- Malicious or tampered desktop agent
- Unauthorized database access
- Backend secret leakage

## Required controls
- Private GitHub repository.
- MFA on GitHub and Supabase accounts.
- Short-lived access tokens and refresh-token revocation.
- Android Keystore for phone signing keys.
- OS-protected storage for desktop private keys.
- Server-side signing key stored in a managed secret store.
- TLS for all network traffic.
- RLS on all public-schema tables.
- No anonymous grants or client-side mutation policies in the initial migration.
- Explicit ownership checks in the Go API.
- Typed command allowlist; never expose arbitrary shell execution.
- Strict path canonicalization and symlink handling.
- Short command expiry, nonce, signature, device binding, and replay protection.
- Quarantine instead of immediate permanent deletion.
- Audit records for approvals, file transfers, lock requests, and rejected commands.

## Incident response
Provide a phone-side "revoke device" action. Revocation must invalidate the device credential at the backend, close active connections, cancel queued commands, and be reflected in the agent's next connection check. Keep an offline local kill switch to disable the agent.
