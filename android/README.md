# Sentinel Android app

Native Kotlin + Jetpack Compose application. Package: `dev.sentinel.mobile`. Minimum Android version: API 29.

## Build

Open this `android` directory in Android Studio using JDK 21. The project uses Android Gradle Plugin 8.13.2 and Kotlin 2.2.21. Let Android Studio install Android SDK platform 36 and build tools 36.0.0. CI uses Gradle 8.13.

## Local configuration

Create or edit `%USERPROFILE%\\.gradle\\gradle.properties` on Windows (or `~/.gradle/gradle.properties` on Ubuntu):

```properties
sentinelSupabasePublicKey=YOUR_SUPABASE_PUBLISHABLE_OR_ANON_KEY
sentinelApiUrl=https://YOUR_DEPLOYED_SENTINEL_API
```

The Supabase URL is the Sentinel project URL and is already set in the app. The publishable/legacy anon key is a client key, not the service-role key. Never put the service-role key in Android or desktop builds. The API URL must be HTTPS outside Android emulator development (`http://10.0.2.2:PORT`).

If either setting is missing, the APK still builds, but authentication or pairing approval will report that configuration is missing. Do not commit local Gradle properties.

## Authentication and session storage

- Email/password sign-in uses the Supabase Auth HTTP API with the public client key.
- The app stores only the refresh token, encrypted with AES-256-GCM using a non-exportable Android Keystore key.
- Access tokens remain in process memory; the app refreshes the session when it starts.
- Sign out calls the Supabase logout endpoint and clears the encrypted refresh token.
- Passwords are never persisted.

## Biometric-gated pairing approval

1. Run the desktop agent with `--pair` against the deployed Sentinel API.
2. The desktop terminal displays a pairing session UUID and a six-digit one-time code.
3. Sign in to the Sentinel Android app.
4. Enter both values and approve only if you initiated the pairing.
5. Strong biometric authentication is required before the app sends the authenticated approval request to the Go API.

The biometric prompt uses a non-exportable Android Keystore signing key. Fingerprint/face templates are never accessed. In this milestone, the signature is used locally to gate the approval request; the backend authorizes the request using the authenticated Supabase session and one-time pairing code. The backend does not yet independently verify a phone-key signature. This is a known security boundary, not device-attested approval.

## Current limits

- The backend API must be deployed and configured with its server-side Supabase service-role key before pairing works.
- The pairing migration must be reviewed and applied to the live Supabase project.
- The Android app currently handles sign-in and first-time pairing approval only.
- No live device list, command channel, location reporting, file access, or remote execution is implemented.


Build validation: the Android debug APK is assembled by the repository's `Android checks` GitHub Actions workflow on pull requests.
