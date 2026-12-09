# Initial API contract (planned)

All endpoints require TLS. Authenticated operator endpoints require a valid Supabase access token. Agent endpoints require device-key authentication and signed request timestamps/nonces.

- `GET /v1/devices` — list the operator's registered devices.
- `POST /v1/pairing-sessions` — create a short-lived pairing challenge.
- `POST /v1/pairing-sessions/{id}/complete` — complete pairing with proof of possession of the device private key.
- `GET /v1/devices/{id}/status` — latest status.
- `POST /v1/devices/{id}/commands` — request an allowlisted operation.
- `POST /v1/access-requests/{id}/decision` — submit a phone-signed approval or rejection.
- `GET /v1/devices/{id}/files` — list entries within an enrolled protected-root token.
- `POST /v1/file-transfers` — create a scoped transfer.
- `POST /v1/devices/{id}/revoke` — revoke device identity and cancel queued commands.

The backend must derive `user_id` from the verified identity, never trust a client-supplied owner ID.
