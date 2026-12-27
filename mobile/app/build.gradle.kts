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
        versionCode = 3
        versionName = "0.1.2"
        testInstrumentationRunner = "androidx.test.runner.AndroidJUnitRunner"
        // Domínio dos QR codes impressos (App Link). Troque por ambiente com -PappLinkHost=...
        val qrHost = providers.gradleProperty("appLinkHost").getOrElse("hml.tracknode.example")
        manifestPlaceholders["appLinkHost"] = qrHost
        buildConfigField("String", "QR_HOST", "\"$qrHost\"") // o mesmo domínio vai nos QR codes gerados pelo app
    }

    // Assinatura do release: chave e senhas ficam fora do repositório, só no ambiente. Sem elas, o APK sai sem assinatura.
    val releaseKeystore = providers.environmentVariable("TRACKNODE_KEYSTORE").orNull
    if (!releaseKeystore.isNullOrBlank()) {
        signingConfigs.create("release") {
            storeFile = file(releaseKeystore)
            storePassword = providers.environmentVariable("TRACKNODE_KEYSTORE_PASSWORD").get()
            keyAlias = providers.environmentVariable("TRACKNODE_KEY_ALIAS").get()
            keyPassword = storePassword
        }
    }

    buildTypes {
        debug {
            buildConfigField("String", "API_BASE_URL", "\"${providers.gradleProperty("tracknode.apiBaseUrl.debug").get()}\"")
        }
        release {
            signingConfig = signingConfigs.findByName("release")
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

// Os testes rodam no debug, sem R8, e não veem o que ele remove. Aqui o release falha se o ML Kit perder um construtor
// que só é chamado por reflexão (o app fecharia ao abrir a aba Escanear; ver proguard-rules.pro).
tasks.matching { it.name == "minifyReleaseWithR8" }.configureEach {
    val seeds = layout.buildDirectory.file("outputs/mapping/release/seeds.txt")
    doLast {
        val kept = seeds.get().asFile.readLines()
        val registrars = kept.filter { it.startsWith("com.google.mlkit.") && it.endsWith("Registrar") }
        val broken = registrars.filter { name -> "$name: ${name.substringAfterLast('.')}()" !in kept }
        check(registrars.isNotEmpty() && broken.isEmpty()) { "O R8 removeu o construtor de classes do ML Kit: $broken" }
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
    implementation(libs.zxing.core) // gera o QR da etiqueta (a leitura é do ML Kit)
    implementation(libs.androidx.print)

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
    androidTestImplementation(libs.kotlinx.coroutines.android)
}
