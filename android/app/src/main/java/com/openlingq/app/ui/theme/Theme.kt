package com.openlingq.app.ui.theme

import android.os.Build
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Shapes
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.dynamicDarkColorScheme
import androidx.compose.material3.dynamicLightColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp

// The web's neutral palette (shadcn "neutral"), converted from oklch.
private val Light = lightColorScheme(
    primary = Color(0xFF171717),
    onPrimary = Color(0xFFFAFAFA),
    primaryContainer = Color(0xFFF5F5F5),
    onPrimaryContainer = Color(0xFF171717),
    secondary = Color(0xFF404040),
    onSecondary = Color(0xFFFAFAFA),
    secondaryContainer = Color(0xFFF0F0F0),
    onSecondaryContainer = Color(0xFF171717),
    tertiary = Color(0xFFB45309),
    background = Color(0xFFFFFFFF),
    onBackground = Color(0xFF0A0A0A),
    surface = Color(0xFFFFFFFF),
    onSurface = Color(0xFF0A0A0A),
    surfaceVariant = Color(0xFFF5F5F5),
    onSurfaceVariant = Color(0xFF737373),
    surfaceContainerLowest = Color(0xFFFFFFFF),
    surfaceContainerLow = Color(0xFFFAFAFA),
    surfaceContainer = Color(0xFFF5F5F5),
    surfaceContainerHigh = Color(0xFFF0F0F0),
    surfaceContainerHighest = Color(0xFFE5E5E5),
    outline = Color(0xFFD4D4D4),
    outlineVariant = Color(0xFFE5E5E5),
    error = Color(0xFFE7000B),
    onError = Color(0xFFFFFFFF),
)

private val Dark = darkColorScheme(
    primary = Color(0xFFE5E5E5),
    onPrimary = Color(0xFF171717),
    primaryContainer = Color(0xFF262626),
    onPrimaryContainer = Color(0xFFFAFAFA),
    secondary = Color(0xFFD4D4D4),
    onSecondary = Color(0xFF171717),
    secondaryContainer = Color(0xFF262626),
    onSecondaryContainer = Color(0xFFFAFAFA),
    tertiary = Color(0xFFFCD34D),
    background = Color(0xFF0A0A0A),
    onBackground = Color(0xFFFAFAFA),
    surface = Color(0xFF0A0A0A),
    onSurface = Color(0xFFFAFAFA),
    surfaceVariant = Color(0xFF262626),
    onSurfaceVariant = Color(0xFFA3A3A3),
    surfaceContainerLowest = Color(0xFF0A0A0A),
    surfaceContainerLow = Color(0xFF121212),
    surfaceContainer = Color(0xFF171717),
    surfaceContainerHigh = Color(0xFF1F1F1F),
    surfaceContainerHighest = Color(0xFF262626),
    outline = Color(0xFF404040),
    outlineVariant = Color(0xFF262626),
    error = Color(0xFFFF6467),
    onError = Color(0xFF171717),
)

/** The reader's word colours, matching the web's Tailwind classes. */
@Immutable
data class WordColors(
    val new: Color,
    val learning: Color,
    val phraseLearning: Color,
    val phraseKnown: Color,
    val activeSentence: Color,
)

private val LightWords = WordColors(
    new = Color(0xFF0EA5E9).copy(alpha = 0.20f),
    learning = Color(0xFFFBBF24).copy(alpha = 0.35f),
    phraseLearning = Color(0xFFF59E0B).copy(alpha = 0.70f),
    phraseKnown = Color(0xFF10B981).copy(alpha = 0.50f),
    activeSentence = Color(0xFF171717).copy(alpha = 0.06f),
)

private val DarkWords = WordColors(
    new = Color(0xFF38BDF8).copy(alpha = 0.20f),
    learning = Color(0xFFFCD34D).copy(alpha = 0.25f),
    phraseLearning = Color(0xFFF59E0B).copy(alpha = 0.70f),
    phraseKnown = Color(0xFF10B981).copy(alpha = 0.50f),
    activeSentence = Color(0xFFE5E5E5).copy(alpha = 0.08f),
)

val LocalWordColors = staticCompositionLocalOf { LightWords }

private val AppShapes = Shapes(
    extraSmall = RoundedCornerShape(6.dp),
    small = RoundedCornerShape(8.dp),
    medium = RoundedCornerShape(12.dp),
    large = RoundedCornerShape(16.dp),
    extraLarge = RoundedCornerShape(24.dp),
)

@Composable
fun OpenLingQTheme(
    dark: Boolean = isSystemInDarkTheme(),
    dynamicColor: Boolean = false,
    content: @Composable () -> Unit,
) {
    val colors = when {
        dynamicColor && Build.VERSION.SDK_INT >= Build.VERSION_CODES.S -> {
            val context = LocalContext.current
            if (dark) dynamicDarkColorScheme(context) else dynamicLightColorScheme(context)
        }
        dark -> Dark
        else -> Light
    }
    androidx.compose.runtime.CompositionLocalProvider(LocalWordColors provides if (dark) DarkWords else LightWords) {
        MaterialTheme(colorScheme = colors, shapes = AppShapes, content = content)
    }
}
