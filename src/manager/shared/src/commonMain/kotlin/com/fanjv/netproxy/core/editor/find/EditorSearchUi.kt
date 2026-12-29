package com.fanjv.netproxy.core.editor.find

import androidx.compose.runtime.Composable
import com.fanjv.netproxy.shared.resources.Res
import com.fanjv.netproxy.shared.resources.common_cancel
import org.jetbrains.compose.resources.stringResource
import top.yukonga.miuix.kmp.icon.MiuixIcons
import top.yukonga.miuix.kmp.icon.symbol.Up
import top.yukonga.miuix.kmp.icon.symbol.Down
import top.yukonga.miuix.kmp.symbol.toImageVector

internal fun editorSearchArrow(up: Boolean) =
    (if (up) MiuixIcons.Symbol.Up else MiuixIcons.Symbol.Down).toImageVector()

@Composable
internal fun editorCancelLabel(): String = stringResource(Res.string.common_cancel)
