-keep class kotlinx.serialization.** { *; }

# O ML Kit cria estas classes por reflexão. A regra que ele traz guarda a classe, mas o R8 atual não guarda mais o
# construtor junto: sem esta linha, o app de release fecha ao abrir a aba Escanear.
-keep class * implements com.google.firebase.components.ComponentRegistrar { void <init>(); }
