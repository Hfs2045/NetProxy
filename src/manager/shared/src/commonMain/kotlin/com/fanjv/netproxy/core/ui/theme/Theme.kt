package com.fanjv.netproxy.core.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.remember
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import com.fanjv.netproxy.shared.resources.*
import top.yukonga.miuix.kmp.theme.ColorSchemeMode
import top.yukonga.miuix.kmp.theme.MiuixTheme
import top.yukonga.miuix.kmp.theme.TextStyles
import top.yukonga.miuix.kmp.theme.ThemeColorSpec
import top.yukonga.miuix.kmp.theme.ThemePaletteStyle
import top.yukonga.miuix.kmp.theme.darkColorScheme
import top.yukonga.miuix.kmp.theme.ThemeController as MiuixThemeController

object AppThemeDefaults {
    const val miuixMonet = true
    val keyColor = 0xFF00BCD4.toInt()
    val paletteStyle = ThemePaletteStyle.TonalSpot
    val colorSpec = ThemeColorSpec.Spec2025
}

@Composable
fun NetProxyTheme(
    miuixMonet: Boolean,
    keyColor: Int,
    paletteStyle: ThemePaletteStyle,
    colorSpec: ThemeColorSpec,
    textStyles: TextStyles = MiuixTheme.textStyles,
    content: @Composable () -> Unit,
) {
    val dark = isSystemInDarkTheme()
    val controller = if (LocalNewYear.current != null) {
        remember { newYearController() }
    } else remember(miuixMonet, keyColor, dark, paletteStyle, colorSpec) {
        MiuixThemeController(
            if (miuixMonet) ColorSchemeMode.MonetSystem else ColorSchemeMode.System,
            keyColor = if (keyColor == 0) null else Color(keyColor),
            isDark = dark,
            paletteStyle = paletteStyle,
            colorSpec = colorSpec,
        )
    }

    MiuixTheme(controller = controller, textStyles = textStyles, content = content)
}

internal val LocalNewYear = staticCompositionLocalOf<Int?> { null }

internal fun newYearController() = MiuixThemeController(
    ColorSchemeMode.Dark,
    isDark = true,
    darkColors = darkColorScheme().copy(
        primary = Color(0xFFFFD58F),
        onPrimary = Color(0xFF561916),
        primaryVariant = Color(0xFFFDB356),
        onPrimaryVariant = Color(0xFF411018),
        primaryContainer = Color(0xFF84302A),
        onPrimaryContainer = Color(0xFFFFE5B5),
        disabledPrimary = Color(0xFF85574A),
        disabledPrimaryButton = Color(0xFF613737),
        disabledOnPrimaryButton = Color(0xFFC79982),
        secondary = Color(0xFF713330),
        onSecondary = Color(0xFFFFEEE0),
        secondaryContainer = Color(0xFF5A2226),
        onSecondaryContainer = Color(0xFFFFE3CC),
        secondaryContainerVariant = Color(0xFF703332),
        onSecondaryContainerVariant = Color(0xFFECC0A6),
        background = Color(0xFF30050B),
        onBackground = Color(0xFFFFF2DB),
        onBackgroundVariant = Color(0xFFE9BCAC),
        surface = Color(0xFF2E060B),
        onSurface = Color(0xFFFFF2DC),
        surfaceContainer = Color(0xFF52161D),
        onSurfaceContainer = Color(0xFFFFF2DC),
        surfaceVariant = Color(0xFF68282B),
        onSurfaceSecondary = Color(0xFFF0BA91),
        onSurfaceVariantSummary = Color(0xFFEBB9A6),
        onSurfaceVariantActions = Color(0xFFFFD9B9),
        surfaceContainerHigh = Color(0xFF622229),
        surfaceContainerHighest = Color(0xFF703034),
        outline = Color(0xFFAC7563),
        dividerLine = Color(0x33FFD7A0),
        error = Color(0xFFFFA49D),
    ),
)

@Composable
@ReadOnlyComposable
fun isInDarkTheme(): Boolean = LocalNewYear.current != null || isSystemInDarkTheme()

/** 主题设置中可选的预设关键色。 */
internal val keyColorOptions = mapOf(
    0 to Res.string.settings_key_color_default,
    0xFFF44336.toInt() to Res.string.color_red,
    0xFFE91E63.toInt() to Res.string.color_pink,
    0xFF9C27B0.toInt() to Res.string.color_purple,
    0xFF673AB7.toInt() to Res.string.color_deep_purple,
    0xFF3F51B5.toInt() to Res.string.color_indigo,
    0xFF2196F3.toInt() to Res.string.color_blue,
    AppThemeDefaults.keyColor to Res.string.color_cyan,
    0xFF009688.toInt() to Res.string.color_teal,
    0xFF4FAF50.toInt() to Res.string.color_green,
    0xFFFFEB3B.toInt() to Res.string.color_yellow,
    0xFFFFC107.toInt() to Res.string.color_amber,
    0xFFFF9800.toInt() to Res.string.color_orange,
    0xFF795548.toInt() to Res.string.color_brown,
    0xFF607D8F.toInt() to Res.string.color_blue_grey,
    0xFFFF9CA8.toInt() to Res.string.color_sakura,
)
