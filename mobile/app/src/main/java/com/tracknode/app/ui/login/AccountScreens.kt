package com.tracknode.app.ui.login

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Checkbox
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.withLink
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.tracknode.app.BuildConfig
import com.tracknode.app.ui.UsersState.Companion.MIN_PASSWORD
import com.tracknode.app.ui.common.ActionScreen
import com.tracknode.app.ui.common.EmailCodeField
import com.tracknode.app.ui.common.ErrorText
import com.tracknode.app.ui.common.MainButton
import com.tracknode.app.ui.common.NoticeText
import com.tracknode.app.ui.common.PasswordField
import com.tracknode.app.ui.common.PlainButton
import com.tracknode.app.ui.containerViewModel
import com.tracknode.app.ui.customer.EMAIL_CODE_LENGTH
import com.tracknode.app.ui.customer.ResetPasswordViewModel
import com.tracknode.app.ui.customer.SignupViewModel

/** A política fica no site, para valer também para quem não tem o app. */
const val PRIVACY_URL = "https://${BuildConfig.QR_HOST}/privacidade"

@Composable
fun SignupScreen(onBack: () -> Unit, onHaveAccount: () -> Unit) {
    val vm = containerViewModel { SignupViewModel(it) }
    val s by vm.state.collectAsStateWithLifecycle()
    val muted = MaterialTheme.colorScheme.onSurfaceVariant
    if (s.confirming) {
        BackHandler(onBack = vm::back)
        ActionScreen("Confirmar e-mail", vm::back, actions = {
            MainButton("Confirmar", vm::confirm, enabled = s.canConfirm, busy = s.busy)
            PlainButton("Enviar outro código", vm::resend, enabled = !s.busy)
        }) {
            Text("Enviamos um código de ${EMAIL_CODE_LENGTH} números para ${s.email}.")
            EmailCodeField(s.code, EMAIL_CODE_LENGTH, vm::onCode, vm::confirm)
            Text("Vale por 15 minutos. Não chegou? Veja também a caixa de spam.", style = MaterialTheme.typography.bodyMedium, color = muted)
            NoticeText(s.notice)
            ErrorText(s.error)
        }
        return
    }
    ActionScreen("Criar conta", onBack, actions = {
        MainButton("Criar conta", vm::requestCode, enabled = s.canRequest, busy = s.busy)
        PlainButton("Já tenho conta", onHaveAccount)
    }) {
        Text("Com uma conta, você registra os itens que são seus e pode passá-los para outra pessoa.", color = muted)
        OutlinedTextField(
            s.email, { v -> vm.edit { it.copy(email = v) } }, Modifier.fillMaxWidth(), label = { Text("E-mail") }, singleLine = true,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email, imeAction = ImeAction.Next),
        )
        PasswordField(s.password, { v -> vm.edit { it.copy(password = v) } }, "Senha", "Pelo menos $MIN_PASSWORD caracteres.", onDone = vm::requestCode)
        Row(
            Modifier.fillMaxWidth().toggleable(s.accepted, role = Role.Checkbox) { v -> vm.edit { it.copy(accepted = v) } }.heightIn(min = 48.dp),
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Checkbox(s.accepted, onCheckedChange = null)
            Text(
                buildAnnotatedString {
                    append("  Li e aceito a ")
                    withLink(LinkAnnotation.Url(PRIVACY_URL, TextLinkStyles(SpanStyle(color = MaterialTheme.colorScheme.primary)))) { append("política de privacidade") }
                    append(".")
                },
                style = MaterialTheme.typography.bodyMedium,
            )
        }
        ErrorText(s.error)
    }
}

@Composable
fun ResetPasswordScreen(email: String, onBack: () -> Unit) {
    val vm = containerViewModel { ResetPasswordViewModel(it, email) }
    val s by vm.state.collectAsStateWithLifecycle()
    ActionScreen("Senha nova", onBack, actions = {
        MainButton("Salvar e entrar", vm::submit, enabled = s.canSubmit, busy = s.busy)
        PlainButton("Enviar outro código", vm::resend, enabled = !s.busy)
    }) {
        Text("Se houver uma conta com $email, o código chega em instantes.", color = MaterialTheme.colorScheme.onSurfaceVariant)
        OutlinedTextField(
            s.code, vm::onCode, Modifier.fillMaxWidth(), label = { Text("Código do e-mail") }, singleLine = true,
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.NumberPassword, imeAction = ImeAction.Next),
        )
        PasswordField(s.password, vm::onPassword, "Senha nova", "Pelo menos $MIN_PASSWORD caracteres. Os outros aparelhos saem da conta.", onDone = vm::submit)
        NoticeText(s.notice)
        ErrorText(s.error)
    }
}
