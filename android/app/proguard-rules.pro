# kotlinx.serialization keeps its generated serializers through its own
# consumer rules; Retrofit and OkHttp ship theirs too.
-keepattributes Signature, InnerClasses, EnclosingMethod, *Annotation*
-keep,allowobfuscation,allowshrinking interface retrofit2.Call
-keep,allowobfuscation,allowshrinking class kotlin.coroutines.Continuation

# JNA calls Phonon's libptts_ffi.so (speech/PhononTTS.kt) by reflection.
-keep class com.sun.jna.** { *; }
-keep class * implements com.sun.jna.** { *; }
-keep class com.openlingq.app.speech.PhononTTS$* { *; }
-dontwarn java.awt.**
