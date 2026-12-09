plugins {
 id("com.android.application")
 id("org.jetbrains.kotlin.android")
 id("org.jetbrains.kotlin.plugin.compose")
}
android {
 namespace = "dev.sentinel.mobile"
 compileSdk = 36
 defaultConfig { applicationId = "dev.sentinel.mobile"; minSdk = 29; targetSdk = 36; versionCode = 1; versionName = "0.1.0" }
 buildFeatures { compose = true }
 compileOptions { sourceCompatibility = JavaVersion.VERSION_17; targetCompatibility = JavaVersion.VERSION_17 }
 kotlinOptions { jvmTarget = "17" }
}
dependencies {
 val composeBom = platform("androidx.compose:compose-bom:2025.12.00")
 implementation(composeBom)
 androidTestImplementation(composeBom)
 implementation("androidx.activity:activity-compose:1.12.1")
 implementation("androidx.compose.ui:ui")
 implementation("androidx.compose.ui:ui-tooling-preview")
 implementation("androidx.compose.material3:material3")
 implementation("androidx.lifecycle:lifecycle-runtime-ktx:2.9.4")
 implementation("androidx.biometric:biometric:1.1.0")
    implementation("androidx.fragment:fragment-ktx:1.8.9")
 debugImplementation("androidx.compose.ui:ui-tooling")
}
