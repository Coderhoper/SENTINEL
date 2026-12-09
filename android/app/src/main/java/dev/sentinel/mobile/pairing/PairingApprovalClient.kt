package dev.sentinel.mobile.pairing

import dev.sentinel.mobile.BuildConfig
import dev.sentinel.mobile.auth.AuthSession
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.io.IOException
import java.util.concurrent.TimeUnit

class PairingApprovalClient {
    private val http = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(15, TimeUnit.SECONDS)
        .callTimeout(20, TimeUnit.SECONDS)
        .build()

    fun approve(session: AuthSession, pairingSessionId: String, pairingCode: String): String {
        val baseUrl = BuildConfig.SENTINEL_API_URL.trimEnd('/')
        require(baseUrl.startsWith("https://") || baseUrl.startsWith("http://10.0.2.2")) {
            "Configure the Sentinel API using HTTPS (10.0.2.2 is allowed for Android emulator development)."
        }
        require(pairingSessionId.matches(Regex("^[0-9a-fA-F-]{36}$"))) { "Enter the session ID shown by the desktop agent." }
        require(pairingCode.matches(Regex("^\\d{6}$"))) { "Pairing code must contain six digits." }

        val body = JSONObject().put("pairing_code", pairingCode)
        val request = Request.Builder()
            .url("$baseUrl/v1/pairing/sessions/$pairingSessionId/approve")
            .header("Authorization", "Bearer ${session.accessToken}")
            .header("Content-Type", "application/json")
            .post(body.toString().toRequestBody("application/json; charset=utf-8".toMediaType()))
            .build()
        http.newCall(request).execute().use { response ->
            val text = response.body?.string().orEmpty()
            val result = try { JSONObject(text) } catch (_: Exception) { JSONObject() }
            if (!response.isSuccessful) {
                throw IOException(result.optString("error").ifBlank { "Pairing approval failed (HTTP ${response.code})." })
            }
            return result.optString("status").ifBlank { "approved" }
        }
    }
}
