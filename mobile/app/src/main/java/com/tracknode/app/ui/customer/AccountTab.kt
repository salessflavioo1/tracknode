package com.tracknode.app.ui.customer

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.tracknode.app.ui.ProfileViewModel
import com.tracknode.app.ui.UsersState.Companion.MIN_PASSWORD
import com.tracknode.app.ui.common.ActionRow
import com.tracknode.app.ui.common.ActionScreen
import com.tracknode.app.ui.common.AppIcons
import com.tracknode.app.ui.common.ErrorText
import com.tracknode.app.ui.common.InfoRow
import com.tracknode.app.ui.common.MainButton
import com.tracknode.app.ui.common.PasswordField
import com.tracknode.app.ui.common.PlainButton
import com.tracknode.app.ui.common.ScreenHeader
import com.tracknode.app.ui.containerViewModel
import com.tracknode.app.ui.login.PRIVACY_URL

@Composable
fun AccountScreen(email: String, onPassword: () -> Unit, onDelete: () -> Unit) {
    val vm = containerViewModel { ProfileViewModel(it) }
    val uri = LocalUriHandler.current
    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Conta", large = true)
        Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 8.dp)) {
            Text(email, Modifier.padding(bottom = 12.dp), style = MaterialTheme.typography.titleMedium)
            ActionRow(AppIcons.Key, "Trocar a senha", onClick = onPassword)
            ActionRow(AppIcons.Document, "Política de privacidade") { runCatching { uri.openUri(PRIVACY_URL) } }
            ActionRow(AppIcons.Leave, "Sair", onClick = vm::logout)
            ActionRow(AppIcons.Trash, "Excluir a conta", "Apaga o e-mail e encerra as suas posses", color = MaterialTheme.colorScheme.error, onClick = onDelete)
        }
    }
}

@Composable
fun ChangePasswordScreen(onBack: () -> Unit, onDone: () -> Unit) {
    val vm = containerViewModel { ChangePasswordViewModel(it) }
    val s by vm.state.collectAsStateWithLifecycle()
    ActionScreen("Trocar a senha", onBack, actions = {
        MainButton("Salvar senha nova", { vm.submit(onDone) }, enabled = s.canSubmit, busy = s.busy)
        PlainButton("Cancelar", onBack)
    }) {
        PasswordField(s.current, { v -> vm.edit { it.copy(current = v) } }, "Senha atual", onDone = {})
        PasswordField(s.new, { v -> vm.edit { it.copy(new = v) } }, "Senha nova", "Pelo menos $MIN_PASSWORD caracteres. Os outros aparelhos saem da conta.", onDone = { vm.submit(onDone) })
        ErrorText(s.error)
    }
}

@Composable
fun DeleteAccountScreen(onBack: () -> Unit) {
    val vm = containerViewModel { DeleteAccountViewModel(it) }
    val s by vm.state.collectAsStateWithLifecycle()
    ActionScreen("Excluir a conta", onBack, actions = {
        MainButton("Excluir para sempre", vm::submit, enabled = s.canSubmit, busy = s.busy, danger = true)
        PlainButton("Cancelar", onBack)
    }) {
        Text("O que acontece:", style = MaterialTheme.typography.titleMedium)
        Column {
            InfoRow(AppIcons.MailOff, "Seu e-mail é apagado", "Some dos backups em até 30 dias")
            if (s.items != 0) InfoRow(AppIcons.Box, itemsLeft(s.items), "Para não ${if (s.items == 1) "perdê-lo, transfira" else "perdê-los, transfira"} antes")
            InfoRow(AppIcons.History, "O histórico dos itens continua", "Ele nunca teve o seu nome")
        }
        PasswordField(s.password, vm::onPassword, "Digite a sua senha para confirmar", onDone = {})
        ErrorText(s.error)
    }
}

internal fun itemsLeft(n: Int?): String = when (n) {
    null -> "Seus itens ficam sem dono"
    1 -> "Seu item fica sem dono"
    else -> "Seus $n itens ficam sem dono"
}
