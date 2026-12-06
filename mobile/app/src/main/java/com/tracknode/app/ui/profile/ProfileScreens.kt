package com.tracknode.app.ui.profile

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Button
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.tracknode.app.domain.Role
import com.tracknode.app.domain.User
import com.tracknode.app.ui.ProfileViewModel
import com.tracknode.app.ui.UsersState
import com.tracknode.app.ui.UsersViewModel
import com.tracknode.app.ui.common.ScreenHeader
import com.tracknode.app.ui.containerViewModel

@Composable
fun ProfileScreen(onUsers: () -> Unit) {
    val vm = containerViewModel { ProfileViewModel(it) }
    val user by vm.user.collectAsStateWithLifecycle()
    val pending by vm.pendingEvents.collectAsStateWithLifecycle()
    var confirmLogout by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { vm.refresh() }

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Perfil")
        Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(16.dp)) {
            user?.let { u ->
                Surface(color = MaterialTheme.colorScheme.surfaceContainerHighest, shape = RoundedCornerShape(16.dp), modifier = Modifier.fillMaxWidth()) {
                    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        Text(u.email, style = MaterialTheme.typography.titleMedium)
                        Text(u.role.label, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                }
                if (u.role.canManageUsers) OutlinedButton(onClick = onUsers, modifier = Modifier.fillMaxWidth()) { Text("Usuários") }
            }
            OutlinedButton(onClick = { if (pending > 0) confirmLogout = true else vm.logout() }, modifier = Modifier.fillMaxWidth()) { Text("Sair") }
        }
    }
    if (confirmLogout) {
        AlertDialog(
            onDismissRequest = { confirmLogout = false },
            title = { Text("Sair mesmo assim?") },
            text = { Text("Há $pending ${if (pending == 1) "evento" else "eventos"} que ainda não foram enviados. Ao sair, eles serão perdidos.") },
            confirmButton = { TextButton(onClick = { confirmLogout = false; vm.logout() }) { Text("Sair e descartar") } },
            dismissButton = { TextButton(onClick = { confirmLogout = false }) { Text("Cancelar") } },
        )
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun UsersScreen(onBack: () -> Unit) {
    val vm = containerViewModel { UsersViewModel(it) }
    val s by vm.state.collectAsStateWithLifecycle()
    val selfId by vm.selfId.collectAsStateWithLifecycle()
    var passwordFor by remember { mutableStateOf<User?>(null) }
    var newPassword by remember { mutableStateOf("") }

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Usuários", onBack)
        Column(Modifier.verticalScroll(rememberScrollState()).padding(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            Text("Novo usuário", style = MaterialTheme.typography.titleMedium)
            OutlinedTextField(s.email, { v -> vm.edit { it.copy(email = v) } }, label = { Text("E-mail") }, singleLine = true, modifier = Modifier.fillMaxWidth(), keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email))
            OutlinedTextField(
                s.password, { v -> vm.edit { it.copy(password = v) } }, label = { Text("Senha (mínimo ${UsersState.MIN_PASSWORD} caracteres)") }, singleLine = true,
                visualTransformation = PasswordVisualTransformation(), keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password), modifier = Modifier.fillMaxWidth(),
            )
            RoleChips(s.role) { r -> vm.edit { it.copy(role = r) } }
            Button(onClick = vm::create, enabled = s.canCreate, modifier = Modifier.fillMaxWidth()) { Text(if (s.saving) "Salvando…" else "Cadastrar usuário") }
            s.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
            s.notice?.let { Text(it, color = MaterialTheme.colorScheme.primary) }

            Text("Usuários", style = MaterialTheme.typography.titleMedium)
            if (s.loading) Text("Carregando…")
            s.users.forEach { u ->
                val self = u.id == selfId
                Surface(color = MaterialTheme.colorScheme.surfaceContainerHighest, shape = RoundedCornerShape(16.dp), modifier = Modifier.fillMaxWidth()) {
                    Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        Text(u.email, style = MaterialTheme.typography.titleSmall)
                        Text("${u.role.label} · ${if (u.active) "Ativo" else "Inativo"}${if (self) " · você" else ""}", style = MaterialTheme.typography.bodySmall)
                        // Ninguém muda o próprio perfil nem se desativa: evitaria ficar sem administrador.
                        if (!self) RoleChips(u.role, enabled = !s.saving) { r -> vm.setRole(u, r) }
                        androidx.compose.foundation.layout.Row {
                            if (!self) TextButton(onClick = { vm.toggleActive(u) }, enabled = !s.saving) { Text(if (u.active) "Desativar" else "Reativar") }
                            TextButton(onClick = { passwordFor = u; newPassword = "" }, enabled = !s.saving) { Text("Definir nova senha") }
                        }
                    }
                }
            }
        }
    }
    passwordFor?.let { user ->
        AlertDialog(
            onDismissRequest = { passwordFor = null },
            title = { Text("Nova senha") },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(user.email, style = MaterialTheme.typography.bodySmall)
                    OutlinedTextField(
                        newPassword, { newPassword = it }, label = { Text("Senha (mínimo ${UsersState.MIN_PASSWORD} caracteres)") }, singleLine = true,
                        visualTransformation = PasswordVisualTransformation(), keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password),
                    )
                }
            },
            confirmButton = { TextButton(onClick = { vm.setPassword(user, newPassword); passwordFor = null }, enabled = newPassword.length >= UsersState.MIN_PASSWORD) { Text("Salvar") } },
            dismissButton = { TextButton(onClick = { passwordFor = null }) { Text("Cancelar") } },
        )
    }
}

@OptIn(ExperimentalMaterial3Api::class, androidx.compose.foundation.layout.ExperimentalLayoutApi::class)
@Composable
private fun RoleChips(selected: Role, enabled: Boolean = true, onSelect: (Role) -> Unit) {
    androidx.compose.foundation.layout.FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Role.entries.forEach { r -> FilterChip(selected = selected == r, onClick = { onSelect(r) }, enabled = enabled, label = { Text(r.label) }) }
    }
}
