package dev.sentinel.mobile.pairing

import android.util.Base64
import dev.sentinel.mobile.BuildConfig
import dev.sentinel.mobile.auth.AuthSession
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import org.json.JSONObject
import java.io.IOException
import java.util.concurrent.TimeUnit

data class PhoneApprovalChallenge(val id:String,val value:String)

class PairingApprovalClient {
    private val http = OkHttpClient.Builder()
        .connectTimeout(10, TimeUnit.SECONDS)
        .readTimeout(15, TimeUnit.SECONDS)
        .callTimeout(20, TimeUnit.SECONDS)
        .build()

    fun registerPhoneKey(session:AuthSession,publicKey:String) {
        post("/v1/phone-keys/register",session,JSONObject().put("public_key",publicKey))
    }

    fun createChallenge(session:AuthSession,sessionId:String,pairingCode:String):PhoneApprovalChallenge {
        require(sessionId.matches(Regex("^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$"))) { "Enter the session ID shown by the desktop agent." }
        require(pairingCode.matches(Regex("^\\d{6}$"))) { "Pairing code must contain six digits." }
        val result=post("/v1/pairing/sessions/$sessionId/challenge",session,JSONObject().put("pairing_code",pairingCode))
        val id=result.optString("id")
        val value=result.optString("challenge")
        if(id.isBlank()||value.isBlank()) throw IOException("Server returned an invalid approval challenge.")
        return PhoneApprovalChallenge(id,value)
    }

    fun approve(session:AuthSession,sessionId:String,pairingCode:String,challenge:PhoneApprovalChallenge,signature:ByteArray):String {
        val body=JSONObject()
            .put("pairing_code",pairingCode)
            .put("challenge_id",challenge.id)
            .put("challenge",challenge.value)
            .put("signature",Base64.encodeToString(signature,Base64.NO_WRAP))
        return post("/v1/pairing/sessions/$sessionId/approve",session,body).optString("status")
    }

    private fun post(path:String,session:AuthSession,body:JSONObject):JSONObject {
        val baseUrl=BuildConfig.SENTINEL_API_URL.trimEnd('/')
        require(baseUrl.startsWith("https://") || baseUrl.startsWith("http://10.0.2.2")) {
            "Configure the Sentinel API using HTTPS (10.0.2.2 is allowed for Android emulator development)."
        }
        val request=Request.Builder().url("$baseUrl$path")
            .header("Authorization","Bearer ${session.accessToken}")
            .header("Content-Type","application/json")
            .post(body.toString().toRequestBody("application/json; charset=utf-8".toMediaType())).build()
        http.newCall(request).execute().use { response ->
            val text=response.body?.string().orEmpty()
            val result=try{JSONObject(text)}catch(_:Exception){JSONObject()}
            if(!response.isSuccessful) throw IOException(result.optString("error").ifBlank{"Sentinel request failed (HTTP ${response.code})."})
            return result
        }
    }
}
