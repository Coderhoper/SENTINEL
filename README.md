# Sentinel

Personal device-security and remote-management system for Windows, Ubuntu, and Android.

## Current milestone: foundation

This repository now includes Go API authentication and pairing foundations, a Windows/Ubuntu agent pairing client, and an Android sign-in/biometric pairing-approval flow. It does **not** yet implement a persistent command channel, remote file access, device locking, location reporting, or command execution.

## Architecture

- `backend/`: Go API and command broker. The backend is the only component allowed to use server-side Supabase credentials.
- `desktop-agent/`: Go agent for Windows and Ubuntu. The agent initiates outbound TLS connections and exposes no inbound management port.
- `android/`: Native Android application (Kotlin + Jetpack Compose) with Supabase sign-in, encrypted refresh-token storage, and biometric-gated pairing approval.
- `supabase/migrations/`: version-controlled PostgreSQL schema and RLS policies.
- `docs/`: architecture, threat model, protocol, and setup notes.

## Security invariants

1. Never commit `.env`, service-role keys, database passwords, device private keys, signing keys, or refresh tokens.
2. Android authenticates the human operator; Android Keystore-backed keys identify the enrolled phone.
3. Each desktop agent has a unique key pair. Only the public key is registered in the backend.
4. The agent makes outbound connections only. Do not expose SMB, SSH, RDP, or a filesystem port to the public internet for Sentinel.
5. The agent accepts a small allowlist of typed commands, never arbitrary shell commands.
6. Queued commands have an expiry, unique ID, nonce, target device, operation scope, and server signature. Revalidate all fields on receipt and reject expired, replayed, revoked, or incorrectly signed commands.
7. File operations are restricted to explicitly enrolled protected roots. Canonicalize paths and reject traversal, symlink escapes, and paths outside those roots.
8. Destructive operations are quarantined first. Permanent deletion is a separate, explicitly confirmed operation.
9. Every sensitive operation produces an audit event.
10. The backend service key is server-only. Do not put it in Android, the desktop agent, or a public repository.

## Current implementation status

- Go API: Supabase access-token verification, authenticated routes, pairing endpoints, and typed signed-command creation foundation.
- Desktop agent: OS credential-store identity and first-time pairing client; no persistent command channel yet.
- Android: Supabase email/password sign-in, encrypted refresh-token persistence, and local biometric-gated pairing approval.
- Supabase: foundation migration was applied to the project. The device-pairing migration still requires a final security review and deployment.

The Android biometric prompt gates the approval request locally. The backend currently verifies the authenticated Supabase session and one-time pairing code; it does not yet independently verify a phone-key signature. Do not treat this as device-attested approval.

Before enabling live pairing, review and apply the pairing migration, deploy the Go API with its server-only service-role key, and configure the Android public key/API URL in local Gradle properties. Do not connect the agent to a real filesystem until the command authorization protocol and persistent transport are implemented and tested.

## Local paths

Suggested Windows workspace: `C:\Users\<your-user>\Projects\SENTINEL`

Suggested Ubuntu workspace: `~/Projects/SENTINEL`

## Repository status

This starter archive is not yet a GitHub repository. Create a **new private repository named `SENTINEL`** under your GitHub account, then push this directory. Do not place it inside or merge it with LIFEOS.
