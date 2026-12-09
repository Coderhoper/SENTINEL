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

## Current limits

- Pairing requires the backend pairing migration and service-role configuration to be deployed.
- The phone app's pairing approval UI is not yet connected to the backend.
- The agent does not yet maintain a persistent outbound command channel or execute remote commands.
- Do not treat a successful pairing as proof that remote management is operational.
