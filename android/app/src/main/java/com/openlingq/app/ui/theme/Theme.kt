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

// The web's palette: shadcn "neutral" surfaces with a Tailwind sky primary, converted from oklch.
private val Sky100 = Color(0xFFE0F2FE)
private val Sky300 = Color(0xFF7DD3FC)
private val Sky400 = Color(0xFF38BDF8)
private val Sky500 = Color(0xFF0EA5E9)
private val Sky600 = Color(0xFF0284C7)
private val Sky700 = Color(0xFF0369A1)
private val Sky900 = Color(0xFF0C4A6E)
private val Sky950 = Color(0xFF082F49)

// Primary actions are sky-600 on white and sky-400 on black, like the web. Selected chips, the
// navigation indicator and other tonal fills use a pale (light) or deep (dark) sky container.
// Text buttons, outlined buttons and links stay neutral like the web's, via Components.kt.
private val Light = lightColorScheme(
    primary = Sky600,
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Sky100,
    onPrimaryContainer = Sky900,
    secondary = Color(0xFF404040),
    onSecondary = Color(0xFFFAFAFA),
    secondaryContainer = Sky100,
    onSecondaryContainer = Sky900,
    tertiary = Sky700,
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
    primary = Sky400,
    onPrimary = Sky950,
    primaryContainer = Sky900,
    onPrimaryContainer = Sky100,
    secondary = Color(0xFFD4D4D4),
    onSecondary = Color(0xFF171717),
    secondaryContainer = Sky900,
    onSecondaryContainer = Sky100,
    tertiary = Sky300,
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

/** The focus ring: the web's --ring, sky-500 on light backgrounds and sky-400 on dark ones. */
val LocalRingColor = staticCompositionLocalOf { Sky500 }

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
    val ring = when {
        dynamicColor && Build.VERSION.SDK_INT >= Build.VERSION_CODES.S -> colors.primary
        dark -> Sky400
        else -> Sky500
    }
    androidx.compose.runtime.CompositionLocalProvider(
        LocalWordColors provides if (dark) DarkWords else LightWords,
        LocalRingColor provides ring,
    ) {
        MaterialTheme(colorScheme = colors, shapes = AppShapes, content = content)
    }
}
