package com.tracknode.app.ui.login

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import com.tracknode.app.ui.common.BrandWordmark
import com.tracknode.app.ui.common.ScreenHeader
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.TextButton
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusDirection
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.tracknode.app.ui.LoginViewModel
import com.tracknode.app.ui.containerViewModel

@Composable
fun LoginScreen(onBack: () -> Unit) {
    val vm = containerViewModel { LoginViewModel(it) }
    val state by vm.state.collectAsStateWithLifecycle()
    val expired by vm.sessionExpired.collectAsStateWithLifecycle()
    val focus = LocalFocusManager.current

    Column(Modifier.fillMaxSize().imePadding()) {
        ScreenHeader("Entrar como equipe", onBack)
        Column(
            // imePadding antes da rolagem: com a tela de borda a borda, o Android não a encolhe e o teclado cobria a senha.
            Modifier.weight(1f).fillMaxWidth().verticalScroll(rememberScrollState()).padding(24.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp, androidx.compose.ui.Alignment.CenterVertically),
        ) {
            BrandWordmark(large = true)
            Text("Rastreabilidade com prova de integridade", color = MaterialTheme.colorScheme.onSurfaceVariant)
            if (expired) Text("Sessão expirada. Entre de novo.", color = MaterialTheme.colorScheme.tertiary)
            OutlinedTextField(
                value = state.email, onValueChange = vm::onEmail, label = { Text("E-mail") }, singleLine = true, modifier = Modifier.fillMaxWidth(),
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email, imeAction = ImeAction.Next),
                keyboardActions = KeyboardActions(onNext = { focus.moveFocus(FocusDirection.Down) }),
            )
            OutlinedTextField(
                value = state.password, onValueChange = vm::onPassword, label = { Text("Senha") }, singleLine = true, modifier = Modifier.fillMaxWidth(),
                visualTransformation = PasswordVisualTransformation(),
                keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
                keyboardActions = KeyboardActions(onDone = { vm.submit() }),
            )
            state.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
            Button(onClick = vm::submit, enabled = state.canSubmit, modifier = Modifier.fillMaxWidth()) {
                if (state.loading) CircularProgressIndicator(Modifier.size(20.dp), strokeWidth = 2.dp) else Text("Entrar")
            }
        }
    }
    state.othersQueued?.let { n ->
        AlertDialog(
            onDismissRequest = vm::keepOthersQueue,
            title = { Text("Apagar eventos não enviados?") },
            text = {
                Text(
                    "Este aparelho tem $n ${if (n == 1) "evento" else "eventos"} de outra conta que ainda não " +
                        "${if (n == 1) "foi enviado" else "foram enviados"}. Se você entrar, ${if (n == 1) "ele será apagado" else "eles serão apagados"}. " +
                        "Para não ${if (n == 1) "perdê-lo" else "perdê-los"}, entre antes com a conta que ${if (n == 1) "o registrou" else "os registrou"}.",
                )
            },
            confirmButton = {
                TextButton(onClick = vm::confirmDiscardOthersQueue) { Text("Apagar e entrar", color = MaterialTheme.colorScheme.error) }
            },
            dismissButton = { TextButton(onClick = vm::keepOthersQueue) { Text("Cancelar") } },
        )
    }
}
