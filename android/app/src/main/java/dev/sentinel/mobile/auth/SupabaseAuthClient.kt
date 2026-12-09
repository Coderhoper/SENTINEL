package dev.sentinel.mobile.auth

import dev.sentinel.mobile.BuildConfig
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.io.IOException
import java.util.concurrent.TimeUnit

data class AuthSession(
    val accessToken: String,
    val refreshToken: String,
    val userId: String,
    val email: String?
)

class SupabaseAuthClient(private val vault: TokenVault) {
    private val http = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(15, TimeUnit.SECONDS)
        .callTimeout(20, TimeUnit.SECONDS)
        .build()
    private val jsonType = "application/json; charset=utf-8".toMediaType()
    private val baseUrl = BuildConfig.SUPABASE_URL.trimEnd('/')
    private val publicKey = BuildConfig.SUPABASE_PUBLIC_KEY

    fun isConfigured(): Boolean = publicKey.isNotBlank()

    @Synchronized
    fun signIn(email: String, password: String): AuthSession {
        requireConfigured()
        require(email.isNotBlank() && password.isNotEmpty()) { "Enter your email and password." }
        val body = JSONObject().put("email", email.trim()).put("password", password)
        val result = request("/auth/v1/token?grant_type=password", body, null)
        return sessionFrom(result).also { vault.saveRefreshToken(it.refreshToken) }
    }

    @Synchronized
    fun restoreSession(): AuthSession? {
        requireConfigured()
        val refreshToken = vault.readRefreshToken() ?: return null
        return try {
            val body = JSONObject().put("refresh_token", refreshToken)
            val result = request("/auth/v1/token?grant_type=refresh_token", body, null)
            sessionFrom(result).also { vault.saveRefreshToken(it.refreshToken) }
        } catch (error: Exception) {
            vault.clear()
            null
        }
    }

    @Synchronized
    fun signOut(session: AuthSession?) {
        try {
            if (session != null) request("/auth/v1/logout", JSONObject(), session.accessToken)
        } finally {
            vault.clear()
        }
    }

    private fun sessionFrom(json: JSONObject): AuthSession {
        val user = json.optJSONObject("user") ?: throw IOException("Authentication response did not include a user.")
        val access = json.optString("access_token")
        val refresh = json.optString("refresh_token")
        val userId = user.optString("id")
        if (access.isBlank() || refresh.isBlank() || userId.isBlank()) {
            throw IOException("Authentication response was incomplete.")
        }
        return AuthSession(access, refresh, userId, user.optString("email").takeIf { it.isNotBlank() })
    }

    private fun request(path: String, payload: JSONObject, bearer: String?): JSONObject {
        val builder = Request.Builder()
            .url(baseUrl + path)
            .header("apikey", publicKey)
            .header("Accept", "application/json")
            .post(payload.toString().toRequestBody(jsonType))
        if (bearer != null) builder.header("Authorization", "Bearer $bearer")
        http.newCall(builder.build()).execute().use { response ->
            val text = response.body?.string().orEmpty()
            if (!response.isSuccessful) {
                val message = try {
                    JSONObject(text).optString("msg").ifBlank {
                        JSONObject(text).optString("message").ifBlank { "Authentication failed (HTTP ${response.code})." }
                    }
                } catch (_: Exception) { "Authentication failed (HTTP ${response.code})." }
                throw IOException(message)
            }
            return if (text.isBlank()) JSONObject() else JSONObject(text)
        }
    }

    private fun requireConfigured() {
        if (publicKey.isBlank()) throw IllegalStateException(
            "Supabase public key is not configured. Add sentinelSupabasePublicKey to your local Gradle properties."
        )
    }
}
