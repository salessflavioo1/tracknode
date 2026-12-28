package com.tracknode.app.ui.login

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusDirection
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.tracknode.app.ui.LoginViewModel
import com.tracknode.app.ui.common.ActionScreen
import com.tracknode.app.ui.common.ErrorText
import com.tracknode.app.ui.common.MainButton
import com.tracknode.app.ui.common.PasswordField
import com.tracknode.app.ui.common.PlainButton
import com.tracknode.app.ui.containerViewModel

@Composable
fun LoginScreen(onBack: () -> Unit, onSignup: () -> Unit, onForgot: (email: String) -> Unit) {
    val vm = containerViewModel { LoginViewModel(it) }
    val state by vm.state.collectAsStateWithLifecycle()
    val expired by vm.sessionExpired.collectAsStateWithLifecycle()
    val focus = LocalFocusManager.current

    ActionScreen("Entrar", onBack, actions = {
        MainButton("Entrar", vm::submit, enabled = state.canSubmit, busy = state.loading)
        PlainButton("Criar conta", onSignup)
    }) {
        if (expired) Text("Sessão expirada. Entre de novo.", color = MaterialTheme.colorScheme.tertiary)
        Text("Uma entrada só, para clientes e para a equipe das empresas.", color = MaterialTheme.colorScheme.onSurfaceVariant)
        OutlinedTextField(
            value = state.email, onValueChange = vm::onEmail, label = { Text("E-mail") }, singleLine = true, modifier = Modifier.fillMaxWidth(),
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email, imeAction = ImeAction.Next),
            keyboardActions = KeyboardActions(onNext = { focus.moveFocus(FocusDirection.Down) }),
        )
        PasswordField(state.password, vm::onPassword, "Senha", onDone = vm::submit)
        TextButton(onClick = { vm.forgotPassword(onForgot) }, enabled = !state.loading, contentPadding = PaddingValues(0.dp)) { Text("Esqueci a senha") }
        ErrorText(state.error)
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
