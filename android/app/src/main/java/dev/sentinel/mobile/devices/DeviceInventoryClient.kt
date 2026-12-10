package dev.sentinel.mobile.devices

import dev.sentinel.mobile.BuildConfig
import dev.sentinel.mobile.auth.AuthSession
import okhttp3.OkHttpClient
import okhttp3.Request
import org.json.JSONArray
import java.io.IOException
import java.util.concurrent.TimeUnit

data class SentinelDevice(
    val id: String,
    val name: String,
    val platform: String,
    val status: String,
    val enrolledAt: String?,
    val lastSeenAt: String?,
    val online: Boolean,
    val statusObservedAt: String?
)

class DeviceInventoryClient {
    private val http = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(15, TimeUnit.SECONDS)
        .callTimeout(20, TimeUnit.SECONDS)
        .build()

    fun list(session: AuthSession): List<SentinelDevice> {
        val baseUrl = BuildConfig.SENTINEL_API_URL.trimEnd('/')
        if (baseUrl.isBlank()) throw IllegalStateException(
            "Sentinel API URL is not configured. Add sentinelApiUrl to your local Gradle properties."
        )
        val request = Request.Builder()
            .url("$baseUrl/v1/devices")
            .header("Authorization", "Bearer ${session.accessToken}")
            .header("Accept", "application/json")
            .get()
            .build()
        http.newCall(request).execute().use { response ->
            val body = response.body?.string().orEmpty()
            if (!response.isSuccessful) throw IOException("Device inventory request failed (HTTP ${response.code}).")
            val array = JSONArray(body)
            return (0 until array.length()).map { index ->
                val item = array.getJSONObject(index)
                SentinelDevice(
                    id = item.optString("id"),
                    name = item.optString("device_name"),
                    platform = item.optString("platform"),
                    status = item.optString("status"),
                    enrolledAt = item.optString("enrolled_at").takeIf { it.isNotBlank() && it != "null" },
                    lastSeenAt = item.optString("last_seen_at").takeIf { it.isNotBlank() && it != "null" },
                    online = item.optBoolean("is_online", false),
                    statusObservedAt = item.optString("status_observed_at").takeIf { it.isNotBlank() && it != "null" }
                )
            }
        }
    }
}
