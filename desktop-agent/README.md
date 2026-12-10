# Sentinel desktop agent

## First-time pairing

Build the agent from this directory:

```powershell
go build -o sentinel-agent.exe ./cmd/agent
```

On Ubuntu:

```bash
go build -o sentinel-agent ./cmd/agent
```

Start enrollment (use the deployed HTTPS API URL):

```powershell
.\sentinel-agent.exe --pair --api-url https://YOUR-SENTINEL-API
```

The agent creates an Ed25519 device identity and stores its private key in the operating system credential store through `go-keyring` (Windows Credential Manager/DPAPI-backed storage; Linux Secret Service). The private key is never written to the project config or printed. The agent displays a pairing session UUID and a short-lived six-digit pairing code; enter both in the authenticated Sentinel phone app and approve only if you initiated the pairing. The agent polls the one-time claim endpoint and stores the resulting device ID in the OS credential store.

On Ubuntu, a Secret Service provider (for example GNOME Keyring) must be running and unlocked. If the OS credential store is unavailable, pairing stops rather than falling back to plaintext key storage.

## Run the paired agent

After pairing has completed and the device ID is stored, start heartbeat reporting:

```powershell
.\\sentinel-agent.exe --run --api-url https://YOUR-SENTINEL-API
```

The Ubuntu command is `./sentinel-agent --run --api-url https://YOUR-SENTINEL-API`. The agent sends an Ed25519-signed heartbeat immediately and every 30 seconds. The API verifies the signature against the enrolled public key; timestamps are freshness-checked and each request carries a unique nonce to prevent replay. Heartbeat reporting requires the backend heartbeat migration to be applied and the server configured with its Supabase service key.

## Current limits

- Pairing requires the backend pairing migration and service-role configuration to be deployed.
- The phone app's pairing approval UI is not yet connected to the backend.
- Heartbeat reporting is implemented, but no persistent outbound command channel or remote command execution exists.
- Do not treat a successful pairing as proof that remote management is operational.
