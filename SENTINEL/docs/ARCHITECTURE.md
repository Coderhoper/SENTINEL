# Sentinel architecture

## Trust boundaries

1. Android operator app: authenticates the human with Supabase Auth and requires Android BiometricPrompt for sensitive approvals.
2. Go cloud API: validates Supabase access tokens, checks ownership and policies, issues short-lived signed commands, and brokers agent connections.
3. Desktop agent: authenticates using a device-specific key pair and initiates outbound TLS/WebSocket connections.
4. Supabase: stores user-scoped metadata, queue state, access requests, and audit history.

## Important correction: biometric semantics

Android does not export fingerprint data. The app uses Android BiometricPrompt to unlock a Keystore-protected signing key or authorize a local approval signature. The backend verifies the resulting signed approval and binds it to one operation, one device, and a short expiry.

## Command lifecycle

`queued -> delivered -> running -> succeeded | failed`

Terminal alternatives: `rejected`, `expired`, `cancelled`.

Before execution the agent validates:
- signature against the pinned backend public key;
- target device ID;
- command ID and nonce (replay protection);
- expiry using a trustworthy clock;
- command type against a fixed allowlist;
- access approval and scope;
- protected-root token and canonical path containment.

Commands are idempotent where possible. An agent must persist recently completed command IDs to prevent replay after restart.

## Offline queue

Queue metadata in the cloud. Do not queue raw shell strings or unrestricted file paths. A queued command expires and is re-authorized before delivery. Destructive commands are never silently replayed after their approval expires.
