package com.tracknode.app.ui.common

import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.OffsetMapping
import androidx.compose.ui.text.input.TransformedText
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.tracknode.app.domain.groupedSecretCode

/** Os seis números do e-mail, um por quadro. É um campo só: colar e o teclado numérico funcionam. */
@Composable
fun EmailCodeField(value: String, length: Int, onChange: (String) -> Unit, onDone: () -> Unit) {
    val scheme = MaterialTheme.colorScheme
    BasicTextField(
        value, onChange, Modifier.fillMaxWidth().semantics { contentDescription = "Código do e-mail" }, singleLine = true,
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.NumberPassword, imeAction = ImeAction.Done), keyboardActions = KeyboardActions(onDone = { onDone() }),
        decorationBox = { _ ->
            Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                repeat(length) { i ->
                    val filled = i < value.length
                    Box(
                        Modifier.weight(1f).height(60.dp).border(if (filled || i == value.length) 2.dp else 1.dp, if (filled || i == value.length) scheme.primary else scheme.outline, RoundedCornerShape(8.dp)),
                        contentAlignment = Alignment.Center,
                    ) { Text(value.getOrNull(i)?.toString().orEmpty(), fontSize = 24.sp) }
                }
            }
        },
    )
}

/** Código secreto ou de convite. Os traços aparecem sozinhos: [value] tem só letras e números. */
@Composable
fun SecretCodeField(value: String, label: String, onChange: (String) -> Unit, onDone: () -> Unit) {
    OutlinedTextField(
        value, onChange, Modifier.fillMaxWidth(), label = { Text(label) }, singleLine = true, visualTransformation = Grouped,
        textStyle = MaterialTheme.typography.headlineSmall.copy(fontFamily = FontFamily.Monospace, textAlign = TextAlign.Center),
        keyboardOptions = KeyboardOptions(KeyboardCapitalization.Characters, autoCorrectEnabled = false, keyboardType = KeyboardType.Ascii, imeAction = ImeAction.Done),
        keyboardActions = KeyboardActions(onDone = { onDone() }),
    )
}

private object Grouped : VisualTransformation {
    override fun filter(text: AnnotatedString): TransformedText {
        val out = groupedSecretCode(text.text)
        return TransformedText(AnnotatedString(out), object : OffsetMapping {
            // Um traço a cada 4 caracteres: o cursor pula por cima dele.
            override fun originalToTransformed(offset: Int): Int = (offset + (offset - 1).coerceAtLeast(0) / 4).coerceAtMost(out.length)
            override fun transformedToOriginal(offset: Int): Int = (offset - offset / 5).coerceIn(0, text.length)
        })
    }
}
