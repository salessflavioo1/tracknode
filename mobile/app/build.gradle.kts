plugins {
    alias(libs.plugins.android.application)
    alias(libs.plugins.kotlin.compose)
    alias(libs.plugins.kotlin.serialization)
    alias(libs.plugins.ksp)
}

android {
    namespace = "com.tracknode.app"
    compileSdk {
        version = release(37) { minorApiLevel = 2 }
    }

    defaultConfig {
        applicationId = "com.tracknode.app"
        minSdk = 26
        targetSdk = 36
        versionCode = 1
        versionName = "0.1.0"
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
        // Domínio dos QR codes impressos (App Link). Troque por ambiente com -PappLinkHost=...
        manifestPlaceholders["appLinkHost"] = providers.gradleProperty("appLinkHost").getOrElse("hml.tracknode.example")
    }

    buildTypes {
        debug {
            buildConfigField("String", "API_BASE_URL", "\"${providers.gradleProperty("tracknode.apiBaseUrl.debug").get()}\"")
        }
        release {
            isMinifyEnabled = true
            isShrinkResources = true
            proguardFiles(getDefaultProguardFile("proguard-android-optimize.txt"), "proguard-rules.pro")
            // Sem padrão: o valor vazio só passa da configuração; a tarefa preReleaseBuild recusa (abaixo).
            buildConfigField("String", "API_BASE_URL", "\"${providers.gradleProperty("tracknode.apiBaseUrl.release").getOrElse("")}\"")
        }
    }

    buildFeatures {
        compose = true
        buildConfig = true
    }

    compileOptions {
        sourceCompatibility = JavaVersion.VERSION_17
        targetCompatibility = JavaVersion.VERSION_17
    }

    testOptions {
        unitTests.isReturnDefaultValues = true
    }
}

ksp {
    arg("room.schemaLocation", "$projectDir/schemas")
}

// O release aponta para um ambiente real: sem URL da API e domínio do QR informados, o build para aqui.
val releaseApiUrl = providers.gradleProperty("tracknode.apiBaseUrl.release")
val releaseAppLinkHost = providers.gradleProperty("appLinkHost")
tasks.matching { it.name == "preReleaseBuild" }.configureEach {
    doFirst {
        require(releaseApiUrl.getOrElse("").startsWith("https://")) {
            "Build release exige -Ptracknode.apiBaseUrl.release=https://... (sem valor padrão)"
        }
        require(releaseAppLinkHost.getOrElse("").isNotBlank()) { "Build release exige -PappLinkHost=dominio-do-qr" }
    }
}

dependencies {
    implementation(platform(libs.androidx.compose.bom))
    implementation(libs.androidx.compose.ui)
    implementation(libs.androidx.compose.material3)
    implementation(libs.androidx.compose.material.icons.core)
    implementation(libs.androidx.compose.ui.tooling.preview)
    debugImplementation(libs.androidx.compose.ui.tooling)
    implementation(libs.androidx.activity.compose)
    implementation(libs.androidx.lifecycle.runtime.compose)
    implementation(libs.androidx.lifecycle.viewmodel.compose)
    implementation(libs.androidx.navigation.compose)

    implementation(libs.androidx.room.runtime)
    implementation(libs.androidx.room.ktx)
    ksp(libs.androidx.room.compiler)
    implementation(libs.androidx.work.runtime.ktx)
    implementation(libs.androidx.datastore.preferences)

    implementation(libs.androidx.camera.core)
    implementation(libs.androidx.camera.camera2)
    implementation(libs.androidx.camera.lifecycle)
    implementation(libs.androidx.camera.view)
    implementation(libs.mlkit.barcode.scanning)

    implementation(libs.okhttp)
    implementation(libs.kotlinx.serialization.json)
    implementation(libs.kotlinx.coroutines.android)

    testImplementation(libs.junit)
    testImplementation(libs.kotlinx.coroutines.test)
    testImplementation(libs.okhttp.mockwebserver3)

    androidTestImplementation(libs.androidx.test.runner)
    androidTestImplementation(libs.androidx.test.core.ktx)
    androidTestImplementation(libs.androidx.test.ext.junit)
    androidTestImplementation(libs.androidx.work.testing)
    androidTestImplementation(libs.zxing.core) // só gera os QR/EAN que o ML Kit vai ler no teste
    androidTestImplementation(libs.kotlinx.coroutines.android)
}
