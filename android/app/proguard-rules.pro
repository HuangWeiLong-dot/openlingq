# kotlinx.serialization keeps its generated serializers through its own
# consumer rules; Retrofit and OkHttp ship theirs too.
-keepattributes Signature, InnerClasses, EnclosingMethod, *Annotation*
-keep,allowobfuscation,allowshrinking interface retrofit2.Call
-keep,allowobfuscation,allowshrinking class kotlin.coroutines.Continuation
