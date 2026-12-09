# Development environment

## Windows 11
Required:
- Git
- Go 1.26+
- Android Studio (current stable)
- Android SDK Platform Tools and Build Tools
- JDK 21
- Docker Desktop (for local Supabase stack, optional initially)
- Supabase CLI v3

PowerShell checks:
```powershell
git --version
go version
java -version
adb version
supabase --version
docker --version
```

## Ubuntu
Required:
- Git
- Go 1.26+
- Android Studio and Android SDK
- JDK 21
- Docker Engine + Compose
- Supabase CLI v3

Bash checks:
```bash
git --version
go version
java -version
adb version
supabase --version
docker --version
```

## Supabase CLI v3 warning
CLI v3 defaults database commands to the local stack. Hosted changes must explicitly target the remote project and are confirmation-gated. Read `supabase --help` and the relevant subcommand help before running commands. Current local stack support requires PostgreSQL 15 or newer.

## First local backend run
From `backend/`:
```bash
go run ./cmd/api
```
Then:
```bash
curl http://127.0.0.1:8080/healthz
```

Expected JSON includes `"status":"ok"`.

## Supabase project
Create a new project named `sentinel` in your Supabase organization. Do not reuse LIFEOS. Keep database password and service-role/secret keys out of source control. Apply the migration only after checking the selected project reference.
