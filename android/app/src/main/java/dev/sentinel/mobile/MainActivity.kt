package dev.sentinel.mobile

import android.os.Bundle
import androidx.activity.compose.setContent
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Card
import androidx.compose.material3.CardDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.painterResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.fragment.app.FragmentActivity
import androidx.lifecycle.lifecycleScope
import dev.sentinel.mobile.auth.AuthSession
import dev.sentinel.mobile.auth.SupabaseAuthClient
import dev.sentinel.mobile.auth.TokenVault
import dev.sentinel.mobile.devices.DeviceInventoryClient
import dev.sentinel.mobile.devices.SentinelDevice
import dev.sentinel.mobile.pairing.PairingApprovalClient
import dev.sentinel.mobile.security.BiometricKeyManager
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

private val SentinelNavy = Color(0xFF08111D)
private val SentinelPanel = Color(0xE6172638)
private val SentinelPanelRaised = Color(0xF0213247)
private val SentinelGold = Color(0xFFE0BC70)
private val SentinelIvory = Color(0xFFF4F1E9)
private val SentinelMuted = Color(0xFFB0BDCC)
private val SentinelLine = Color(0x33E0BC70)

private enum class SentinelTab(val label: String, val symbol: String) {
    DASHBOARD("Home", "⌂"),
    DEVICES("Devices", "▣"),
    PHONE("Phone", "▤"),
    ACTIVITY("Activity", "◷"),
    SETTINGS("Settings", "⚙")
}

class MainActivity : FragmentActivity() {
    private lateinit var auth: SupabaseAuthClient
    private lateinit var biometric: BiometricKeyManager
    private val pairing = PairingApprovalClient()
    private val inventory = DeviceInventoryClient()
    private var devices by mutableStateOf<List<SentinelDevice>>(emptyList())

    private var session by mutableStateOf<AuthSession?>(null)
    private var busy by mutableStateOf(false)
    private var status by mutableStateOf("Checking secure session…")
    private var email by mutableStateOf("")
    private var password by mutableStateOf("")
    private var sessionId by mutableStateOf("")
    private var pairingCode by mutableStateOf("")
    private var selectedTab by mutableStateOf(SentinelTab.DASHBOARD)

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        auth = SupabaseAuthClient(TokenVault(this))
        biometric = BiometricKeyManager(this)

        setContent {
            MaterialTheme(
                colorScheme = darkColorScheme(
                    primary = SentinelGold,
                    onPrimary = SentinelNavy,
                    secondary = SentinelMuted,
                    background = SentinelNavy,
                    surface = SentinelPanel,
                    onSurface = SentinelIvory,
                    onBackground = SentinelIvory
                )
            ) {
                Surface(Modifier.fillMaxSize(), color = SentinelNavy) {
                    Box(Modifier.fillMaxSize()) {
                        Image(
                            painter = painterResource(R.drawable.sentinel_background),
                            contentDescription = null,
                            modifier = Modifier.fillMaxSize(),
                            contentScale = ContentScale.Crop
                        )
                        Box(
                            Modifier.fillMaxSize().background(
                                Brush.verticalGradient(
                                    listOf(Color(0xD908111D), Color(0xF208111D), Color(0xFF08111D))
                                )
                            )
                        )
                        if (session == null) {
                            SignInScreen(
                                status = status,
                                busy = busy,
                                email = email,
                                onEmailChange = { email = it },
                                password = password,
                                onPasswordChange = { password = it },
                                enabled = !busy && email.isNotBlank() && password.isNotEmpty(),
                                onSignIn = { signIn() }
                            )
                        } else {
                            AuthenticatedShell(
                                accountLabel = session?.email ?: session?.userId.orEmpty(),
                                selectedTab = selectedTab,
                                onTabSelected = { selectedTab = it },
                                status = status,
                                busy = busy,
                                onSignOut = { signOut() },
                                sessionId = sessionId,
                                onSessionIdChange = { sessionId = it.trim() },
                                pairingCode = pairingCode,
                                onPairingCodeChange = { pairingCode = it.filter(Char::isDigit).take(6) },
                                onApprovePairing = { approvePairing() },
                                pairingEnabled = !busy && sessionId.isNotBlank() && pairingCode.length == 6,
                                devices = devices,
                                onRefreshDevices = { refreshDevices() }
                            )
                        }
                    }
                }
            }
        }

        if (auth.isConfigured()) {
            lifecycleScope.launch {
                busy = true
                val restored = withContext(Dispatchers.IO) { auth.restoreSession() }
                session = restored
                if (restored != null) { try { devices = withContext(Dispatchers.IO) { inventory.list(restored) } } catch (error: Exception) { status = error.message ?: "Could not load devices." } }
                status = if (restored == null) "Sign in to access your security console." else "Secure session restored."
                busy = false
            }
        } else {
            status = "Configuration required: add sentinelSupabasePublicKey to local Gradle properties."
        }
    }

    private fun signIn() {
        if (!auth.isConfigured()) {
            status = "Supabase public key is not configured in local Gradle properties."
            return
        }
        lifecycleScope.launch {
            busy = true
            status = "Authenticating account…"
            try {
                val result = withContext(Dispatchers.IO) { auth.signIn(email, password) }
                session = result
                devices = withContext(Dispatchers.IO) { inventory.list(result) }
                password = ""
                selectedTab = SentinelTab.DASHBOARD
                status = "Authenticated. Your security console is ready."
            } catch (error: Exception) {
                status = error.message ?: "Sign-in failed."
                session = null
            } finally {
                busy = false
            }
        }
    }

    private fun refreshDevices() { val active = session ?: return; lifecycleScope.launch { busy = true; try { devices = withContext(Dispatchers.IO) { inventory.list(active) }; status = "Device inventory updated." } catch (error: Exception) { status = error.message ?: "Could not refresh devices." } finally { busy = false } } }

    private fun approvePairing() {
        val activeSession = session ?: return
        status = "Checking strong biometric availability…"
        val availability = biometric.availability()
        if (availability != androidx.biometric.BiometricManager.BIOMETRIC_SUCCESS) {
            status = "Strong biometrics unavailable (Android status: $availability). Check fingerprint enrollment and device security settings."
            return
        }
        busy = true
        status = "Waiting for biometric confirmation…"
        val challenge = "sentinel-pairing-approval-v1:$sessionId:$pairingCode".toByteArray(Charsets.UTF_8)
        biometric.approve(this, challenge) { result ->
            result.onFailure { error ->
                busy = false
                status = error.message ?: "Biometric approval cancelled."
            }
            result.onSuccess {
                lifecycleScope.launch {
                    status = "Biometric check passed. Sending approval…"
                    try {
                        val outcome = withContext(Dispatchers.IO) {
                            pairing.approve(activeSession, sessionId, pairingCode)
                        }
                        status = if (outcome == "approved") {
                            "Pairing approved. The desktop agent can complete enrollment."
                        } else {
                            "Pairing response: $outcome"
                        }
                        if (outcome == "approved") {
                            sessionId = ""
                            pairingCode = ""
                            selectedTab = SentinelTab.DEVICES
                            refreshDevices()
                        }
                    } catch (error: Exception) {
                        status = error.message ?: "Pairing approval failed."
                    } finally {
                        busy = false
                    }
                }
            }
        }
    }

    private fun signOut() {
        val activeSession = session
        lifecycleScope.launch {
            busy = true
            status = "Signing out…"
            try {
                withContext(Dispatchers.IO) { auth.signOut(activeSession) }
                session = null
                devices = emptyList()
                selectedTab = SentinelTab.DASHBOARD
                status = "Signed out."
            } finally {
                busy = false
            }
        }
    }
}

@Composable
private fun SignInScreen(
    status: String,
    busy: Boolean,
    email: String,
    onEmailChange: (String) -> Unit,
    password: String,
    onPasswordChange: (String) -> Unit,
    enabled: Boolean,
    onSignIn: () -> Unit
) {
    Column(
        Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(horizontal = 22.dp, vertical = 34.dp),
        verticalArrangement = Arrangement.Center
    ) {
        BrandMark()
        Spacer(Modifier.height(34.dp))
        Card(
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(24.dp),
            colors = CardDefaults.cardColors(containerColor = SentinelPanel)
        ) {
            Column(Modifier.padding(22.dp), verticalArrangement = Arrangement.spacedBy(15.dp)) {
                Eyebrow("IDENTITY VERIFICATION")
                Text("Your devices.\nUnder your protection.", color = SentinelIvory, fontSize = 29.sp, lineHeight = 35.sp, fontWeight = FontWeight.SemiBold)
                Text("Sign in to open your personal security command centre.", color = SentinelMuted)
                OutlinedTextField(email, onEmailChange, label = { Text("Email address") }, modifier = Modifier.fillMaxWidth(), singleLine = true)
                OutlinedTextField(password, onPasswordChange, label = { Text("Password") }, modifier = Modifier.fillMaxWidth(), singleLine = true)
                GoldButton("Sign in securely", enabled, onSignIn)
            }
        }
        Spacer(Modifier.height(16.dp))
        StatusStrip(status, busy)
        Spacer(Modifier.height(18.dp))
        Text("BIOMETRIC-FIRST APPROVALS  •  ENCRYPTED DEVICE IDENTITY", color = SentinelMuted, fontSize = 9.sp, letterSpacing = 1.1.sp)
    }
}

@Composable
private fun AuthenticatedShell(
    accountLabel: String,
    selectedTab: SentinelTab,
    onTabSelected: (SentinelTab) -> Unit,
    status: String,
    busy: Boolean,
    onSignOut: () -> Unit,
    sessionId: String,
    onSessionIdChange: (String) -> Unit,
    pairingCode: String,
    onPairingCodeChange: (String) -> Unit,
    onApprovePairing: () -> Unit,
    pairingEnabled: Boolean,
    devices: List<SentinelDevice>,
    onRefreshDevices: () -> Unit
) {
    Column(Modifier.fillMaxSize()) {
        Column(
            Modifier.weight(1f).verticalScroll(rememberScrollState()).padding(horizontal = 18.dp, vertical = 22.dp),
            verticalArrangement = Arrangement.spacedBy(17.dp)
        ) {
            CompactHeader(accountLabel)
            StatusStrip(status, busy)
            when (selectedTab) {
                SentinelTab.DASHBOARD -> DashboardScreen(devices = devices, onOpenDevices = { onTabSelected(SentinelTab.DEVICES) }, onOpenPhone = { onTabSelected(SentinelTab.PHONE) }, onOpenActivity = { onTabSelected(SentinelTab.ACTIVITY) })
                SentinelTab.DEVICES -> DevicesScreen(devices, onRefreshDevices, sessionId, onSessionIdChange, pairingCode, onPairingCodeChange, pairingEnabled, onApprovePairing)
                SentinelTab.PHONE -> PhoneSecurityScreen()
                SentinelTab.ACTIVITY -> ActivityScreen()
                SentinelTab.SETTINGS -> SettingsScreen(accountLabel, onSignOut, !busy)
            }
        }
        BottomNavigation(selectedTab, onTabSelected)
    }
}

@Composable
private fun BrandMark() {
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Image(painterResource(R.drawable.sentinel_icon), contentDescription = "Sentinel emblem", modifier = Modifier.size(54.dp).clip(RoundedCornerShape(15.dp)), contentScale = ContentScale.Crop)
        Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
            Text("S E N T I N E L", color = SentinelGold, fontSize = 14.sp, fontWeight = FontWeight.Bold, letterSpacing = 2.5.sp)
            Text("PERSONAL SECURITY PLATFORM", color = SentinelMuted, fontSize = 9.sp, letterSpacing = 1.2.sp)
        }
    }
}

@Composable
private fun CompactHeader(accountLabel: String) {
    Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        BrandMark()
        Spacer(Modifier.weight(1f))
        Box(Modifier.size(38.dp).clip(CircleShape).background(SentinelPanelRaised), contentAlignment = Alignment.Center) {
            Text(accountLabel.take(1).uppercase(), color = SentinelGold, fontWeight = FontWeight.Bold)
        }
    }
}

@Composable
private fun DashboardScreen(devices: List<SentinelDevice>, onOpenDevices: () -> Unit, onOpenPhone: () -> Unit, onOpenActivity: () -> Unit) {
    Column(verticalArrangement = Arrangement.spacedBy(15.dp)) {
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Eyebrow("COMMAND CENTRE  /  OVERVIEW")
            Text("Security at a glance.", color = SentinelIvory, fontSize = 27.sp, fontWeight = FontWeight.SemiBold)
            Text("One console for your connected digital life.", color = SentinelMuted, style = MaterialTheme.typography.bodyMedium)
        }
        Box(Modifier.fillMaxWidth().height(190.dp).clip(RoundedCornerShape(22.dp))) {
            Image(painterResource(R.drawable.sentinel_dashboard), contentDescription = null, modifier = Modifier.fillMaxSize(), contentScale = ContentScale.Crop)
            Box(Modifier.fillMaxSize().background(Brush.horizontalGradient(listOf(Color(0xE908111D), Color(0x5508111D), Color(0x9908111D)))))
            Column(Modifier.align(Alignment.CenterStart).padding(20.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                Eyebrow("SENTINEL NETWORK")
                Text("Your security.\nOne command centre.", color = Color.White, fontSize = 23.sp, lineHeight = 27.sp, fontWeight = FontWeight.Bold)
                Text("Manage devices and approve trusted actions.", color = Color.White.copy(alpha = 0.82f), fontSize = 12.sp)
            }
        }
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            MetricCard("ENROLLED DEVICES", devices.size.toString(), "From your account", Modifier.weight(1f))
            MetricCard("ONLINE DEVICES", devices.count { it.online }.toString(), "Latest reported status", Modifier.weight(1f))
        }
        SectionTitle("YOUR SECURITY WORKSPACES", "Choose a device or security area")
        FeatureCard("My devices", "Windows • Ubuntu • Android", "Connect and manage your enrolled endpoints.", "01", onOpenDevices)
        FeatureCard("Phone security", "Android protection workspace", "Review the phone's security posture and supported controls.", "02", onOpenPhone)
        FeatureCard("Security activity", "Audit and event history", "Review events once device reporting is connected.", "03", onOpenActivity)
        InfoCard("LIVE CONNECTION NOT YET CONFIGURED", "This dashboard is the control surface. Device counts, alerts, location and remote actions will appear only after the relevant agents and APIs are connected.")
    }
}

@Composable
private fun DevicesScreen(
    devices: List<SentinelDevice>,
    onRefreshDevices: () -> Unit,
    sessionId: String,
    onSessionIdChange: (String) -> Unit,
    pairingCode: String,
    onPairingCodeChange: (String) -> Unit,
    pairingEnabled: Boolean,
    onApprovePairing: () -> Unit
) {
    Column(verticalArrangement = Arrangement.spacedBy(15.dp)) {
        Eyebrow("DEVICE MANAGEMENT")
        Text("Your devices", color = SentinelIvory, fontSize = 28.sp, fontWeight = FontWeight.SemiBold)
        Text("Enroll each device you own. Each endpoint has its own identity and permissions.", color = SentinelMuted)
        GoldButton("Refresh device inventory", true, onRefreshDevices)
        if (devices.isEmpty()) InfoCard("NO ENROLLED COMPUTERS", "No desktop devices are enrolled on this account yet. Pair a Windows or Ubuntu agent to see it here.")
        devices.forEach { device -> DeviceCard(device.name, device.platform.uppercase(), device.status.uppercase(), if (device.online) "Online • reported status" else "Offline or awaiting heartbeat", device.online) }
        Card(Modifier.fillMaxWidth(), shape = RoundedCornerShape(20.dp), colors = CardDefaults.cardColors(containerColor = SentinelPanel)) {
            Column(Modifier.padding(18.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Eyebrow("SECURE ENROLLMENT")
                Text("Approve a new computer", color = SentinelIvory, fontSize = 20.sp, fontWeight = FontWeight.SemiBold)
                Text("Start pairing on your Windows or Ubuntu agent. Enter the session ID and six-digit code shown there. Only approve a session you initiated.", color = SentinelMuted, style = MaterialTheme.typography.bodySmall)
                OutlinedTextField(sessionId, onSessionIdChange, label = { Text("Pairing session ID") }, modifier = Modifier.fillMaxWidth(), singleLine = true)
                OutlinedTextField(pairingCode, onPairingCodeChange, label = { Text("Six-digit pairing code") }, modifier = Modifier.fillMaxWidth(), singleLine = true)
                GoldButton("Verify identity & approve", pairingEnabled, onApprovePairing)
            }
        }
    }
}

@Composable
private fun PhoneSecurityScreen() {
    Column(verticalArrangement = Arrangement.spacedBy(15.dp)) {
        Eyebrow("ANDROID ENDPOINT")
        Text("Phone security", color = SentinelIvory, fontSize = 28.sp, fontWeight = FontWeight.SemiBold)
        Box(Modifier.fillMaxWidth().height(174.dp).clip(RoundedCornerShape(22.dp))) {
            Image(painterResource(R.drawable.sentinel_biometric), null, Modifier.fillMaxSize(), contentScale = ContentScale.Crop)
            Box(Modifier.fillMaxSize().background(Brush.verticalGradient(listOf(Color(0x2208111D), Color(0xE608111D)))))
            Column(Modifier.align(Alignment.BottomStart).padding(18.dp)) {
                Eyebrow("IDENTITY PROTECTION")
                Text("Biometric approval", color = Color.White, fontSize = 22.sp, fontWeight = FontWeight.Bold)
                Text("Android handles biometric matching securely.", color = Color.White.copy(alpha = 0.85f), fontSize = 12.sp)
            }
        }
        InfoCard("AVAILABLE IN THIS BUILD", "Android biometric authentication is used when approving a computer pairing request. Sentinel does not access fingerprint templates.")
        InfoCard("PLANNED PHONE CONTROLS", "Permission posture, app launch shortcuts, device status and security events will be added through supported Android APIs and explicit user permissions.")
        InfoCard("ANDROID PLATFORM LIMIT", "Android apps cannot silently inspect or take unrestricted control of other apps. Some protections require user-granted permissions or system-level capabilities.")
    }
}

@Composable
private fun ActivityScreen() {
    Column(verticalArrangement = Arrangement.spacedBy(15.dp)) {
        Eyebrow("AUDIT TRAIL")
        Text("Security activity", color = SentinelIvory, fontSize = 28.sp, fontWeight = FontWeight.SemiBold)
        InfoCard("NO DEVICE EVENTS YET", "The activity timeline will populate when enrolled desktop agents and phone security reporting begin sending authenticated events.")
        FeatureCard("Pairing approvals", "Trusted-device enrollment", "Pairing decisions will be recorded here.", "01", {})
        FeatureCard("Device status", "Heartbeat and health", "Last-seen and connectivity events will appear here.", "02", {})
        FeatureCard("Protected files", "Quarantine and access events", "File actions will be recorded after the desktop agent is connected.", "03", {})
    }
}

@Composable
private fun SettingsScreen(accountLabel: String, onSignOut: () -> Unit, enabled: Boolean) {
    Column(verticalArrangement = Arrangement.spacedBy(15.dp)) {
        Eyebrow("PREFERENCES & TRUST")
        Text("Settings", color = SentinelIvory, fontSize = 28.sp, fontWeight = FontWeight.SemiBold)
        InfoCard("SIGNED-IN ACCOUNT", accountLabel)
        InfoCard("TRUST MODEL", "Device identities are enrolled individually. Sensitive actions are intended to require explicit authorization and auditable approval.")
        InfoCard("PRIVACY", "Location reporting, protected folders and device access must be explicitly configured. No covert monitoring is supported.")
        Button(onClick = onSignOut, enabled = enabled, modifier = Modifier.fillMaxWidth().height(52.dp), colors = ButtonDefaults.buttonColors(containerColor = SentinelPanelRaised, contentColor = SentinelIvory), shape = RoundedCornerShape(12.dp)) {
            Text("Sign out")
        }
    }
}

@Composable
private fun BottomNavigation(selected: SentinelTab, onSelected: (SentinelTab) -> Unit) {
    Row(
        Modifier.fillMaxWidth().background(Color(0xF20A1421)).padding(horizontal = 5.dp, vertical = 8.dp),
        horizontalArrangement = Arrangement.SpaceEvenly,
        verticalAlignment = Alignment.CenterVertically
    ) {
        SentinelTab.values().forEach { tab ->
            val active = selected == tab
            Column(
                Modifier.weight(1f).clip(RoundedCornerShape(12.dp)).clickable { onSelected(tab) }.padding(vertical = 7.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(3.dp)
            ) {
                Text(tab.symbol, color = if (active) SentinelGold else SentinelMuted, fontSize = 19.sp)
                Text(tab.label, color = if (active) SentinelGold else SentinelMuted, fontSize = 9.sp, fontWeight = if (active) FontWeight.Bold else FontWeight.Normal)
            }
        }
    }
}

@Composable
private fun StatusStrip(status: String, busy: Boolean) {
    Card(Modifier.fillMaxWidth(), shape = RoundedCornerShape(15.dp), colors = CardDefaults.cardColors(containerColor = SentinelPanelRaised)) {
        Row(Modifier.padding(horizontal = 14.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            if (busy) CircularProgressIndicator(Modifier.size(17.dp), color = SentinelGold, strokeWidth = 2.dp)
            else Box(Modifier.size(8.dp).clip(CircleShape).background(SentinelGold))
            Column(verticalArrangement = Arrangement.spacedBy(2.dp)) {
                Text(if (busy) "PROCESSING" else "SYSTEM MESSAGE", color = SentinelGold, fontSize = 9.sp, fontWeight = FontWeight.Bold, letterSpacing = 1.3.sp)
                Text(status, color = SentinelIvory, style = MaterialTheme.typography.bodySmall)
            }
        }
    }
}

@Composable
private fun MetricCard(title: String, value: String, note: String, modifier: Modifier = Modifier) {
    Card(modifier, shape = RoundedCornerShape(17.dp), colors = CardDefaults.cardColors(containerColor = SentinelPanel)) {
        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(5.dp)) {
            Text(title, color = SentinelMuted, fontSize = 9.sp, fontWeight = FontWeight.Bold, letterSpacing = 0.8.sp)
            Text(value, color = SentinelGold, fontSize = 27.sp, fontWeight = FontWeight.SemiBold)
            Text(note, color = SentinelMuted, fontSize = 10.sp)
        }
    }
}

@Composable
private fun FeatureCard(title: String, subtitle: String, description: String, number: String, onClick: () -> Unit) {
    Card(Modifier.fillMaxWidth().clickable { onClick() }, shape = RoundedCornerShape(17.dp), colors = CardDefaults.cardColors(containerColor = SentinelPanel)) {
        Row(Modifier.padding(16.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(13.dp)) {
            Box(Modifier.size(39.dp).clip(RoundedCornerShape(12.dp)).background(SentinelPanelRaised), contentAlignment = Alignment.Center) {
                Text(number, color = SentinelGold, fontSize = 12.sp, fontWeight = FontWeight.Bold)
            }
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
                Text(title, color = SentinelIvory, fontWeight = FontWeight.SemiBold, fontSize = 16.sp)
                Text(subtitle, color = SentinelGold, fontSize = 10.sp, letterSpacing = 0.4.sp)
                Text(description, color = SentinelMuted, style = MaterialTheme.typography.bodySmall)
            }
            Text("›", color = SentinelGold, fontSize = 26.sp)
        }
    }
}

@Composable
private fun DeviceCard(name: String, description: String, state: String, detail: String, isLocal: Boolean) {
    Card(Modifier.fillMaxWidth(), shape = RoundedCornerShape(17.dp), colors = CardDefaults.cardColors(containerColor = SentinelPanel)) {
        Row(Modifier.padding(16.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(13.dp)) {
            Box(Modifier.size(43.dp).clip(RoundedCornerShape(13.dp)).background(SentinelPanelRaised), contentAlignment = Alignment.Center) {
                Text(if (isLocal) "▤" else "▣", color = SentinelGold, fontSize = 21.sp)
            }
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
                Text(name, color = SentinelIvory, fontWeight = FontWeight.SemiBold)
                Text(description, color = SentinelMuted, fontSize = 11.sp)
                Text(detail, color = SentinelMuted, fontSize = 10.sp)
            }
            Column(horizontalAlignment = Alignment.End, verticalArrangement = Arrangement.spacedBy(5.dp)) {
                Box(Modifier.clip(RoundedCornerShape(50)).background(if (isLocal) Color(0x333FAF83) else Color(0x33E0BC70)).padding(horizontal = 8.dp, vertical = 5.dp)) {
                    Text(state, color = if (isLocal) Color(0xFF8DDBB5) else SentinelGold, fontSize = 8.sp, fontWeight = FontWeight.Bold)
                }
            }
        }
    }
}

@Composable
private fun InfoCard(title: String, description: String) {
    Card(Modifier.fillMaxWidth(), shape = RoundedCornerShape(17.dp), colors = CardDefaults.cardColors(containerColor = SentinelPanel)) {
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(7.dp)) {
            Eyebrow(title)
            Text(description, color = SentinelMuted, style = MaterialTheme.typography.bodySmall, lineHeight = 18.sp)
        }
    }
}

@Composable
private fun SectionTitle(title: String, subtitle: String) {
    Column(verticalArrangement = Arrangement.spacedBy(3.dp)) {
        Text(title, color = SentinelGold, fontSize = 10.sp, fontWeight = FontWeight.Bold, letterSpacing = 1.3.sp)
        Text(subtitle, color = SentinelMuted, fontSize = 11.sp)
    }
}

@Composable
private fun Eyebrow(text: String) {
    Text(text, color = SentinelGold, fontSize = 9.sp, fontWeight = FontWeight.Bold, letterSpacing = 1.4.sp)
}

@Composable
private fun GoldButton(text: String, enabled: Boolean, onClick: () -> Unit) {
    Button(
        onClick = onClick,
        enabled = enabled,
        modifier = Modifier.fillMaxWidth().height(52.dp),
        shape = RoundedCornerShape(12.dp),
        colors = ButtonDefaults.buttonColors(
            containerColor = SentinelGold,
            contentColor = SentinelNavy,
            disabledContainerColor = SentinelGold.copy(alpha = 0.35f),
            disabledContentColor = SentinelNavy.copy(alpha = 0.6f)
        )
    ) { Text(text, fontWeight = FontWeight.Bold) }
}
