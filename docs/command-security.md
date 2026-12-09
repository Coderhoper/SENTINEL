# Command security protocol

Sentinel commands are typed, device-bound, short-lived Ed25519-signed envelopes. The desktop agent verifies the server signature, target device, allowlisted command type, payload JSON, and expiry before dispatch. The nonce replay guard rejects duplicate nonces within its bounded in-memory window.

The agent must never interpret a command as a shell string, PowerShell script, executable path, or arbitrary program. Each command type gets a dedicated handler with a strict payload schema. File handlers must use the safefs.Roots API; the caller supplies a relative path under an explicitly enrolled root. Symlink traversal and path escapes are rejected.

Destructive file actions move items to .sentinel-quarantine; they do not permanently delete. Permanent deletion is intentionally not implemented in this milestone.

The replay guard is process-local in this milestone. Production reconnect safety requires durable nonce/result persistence before enabling command delivery. The signing private key belongs only on the backend; the matching public key is pinned in the agent configuration. Rotate/revoke device credentials through an authenticated management flow.
