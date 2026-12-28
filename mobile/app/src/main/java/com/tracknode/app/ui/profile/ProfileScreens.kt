package com.tracknode.app.ui.profile

import androidx.compose.foundation.layout.FlowRow
import androidx.compose.material.icons.filled.Check
import com.tracknode.app.ui.common.appChipBorder
import com.tracknode.app.ui.common.appChipColors
import com.tracknode.app.ui.common.SectionLabel
import com.tracknode.app.ui.common.StatusChip
import androidx.compose.ui.Alignment
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material.icons.Icons
import androidx.compose.material3.Icon
import androidx.compose.material3.HorizontalDivider
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.shape.CircleShape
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
        ScreenHeader("Perfil", large = true)
        Column(Modifier.padding(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            user?.let { u ->
                Row(Modifier.padding(bottom = 16.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                    Surface(color = MaterialTheme.colorScheme.primaryContainer, shape = CircleShape, modifier = Modifier.size(56.dp)) {
                        Box(contentAlignment = Alignment.Center) {
                            Text(u.email.take(1).uppercase(), style = MaterialTheme.typography.titleLarge, color = MaterialTheme.colorScheme.onPrimaryContainer)
                        }
                    }
                    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        Text(u.email, style = MaterialTheme.typography.titleMedium)
                        StatusChip(u.role.label)
                    }
                }
                if (u.role.canManageUsers) {
                    HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                    Row(Modifier.fillMaxWidth().clickable(onClick = onUsers).height(56.dp), verticalAlignment = Alignment.CenterVertically) {
                        Text("Usuários", style = MaterialTheme.typography.bodyLarge, modifier = Modifier.weight(1f))
                        Icon(Icons.AutoMirrored.Filled.KeyboardArrowRight, contentDescription = null, tint = MaterialTheme.colorScheme.onSurfaceVariant)
                    }
                    HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                }
            }
            OutlinedButton(
                onClick = { if (pending > 0) confirmLogout = true else vm.logout() },
                modifier = Modifier.fillMaxWidth().height(52.dp).padding(top = 0.dp),
            ) { Text("Sair", color = MaterialTheme.colorScheme.error) }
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

@OptIn(ExperimentalMaterial3Api::class, androidx.compose.foundation.layout.ExperimentalLayoutApi::class)
@Composable
fun UsersScreen(onBack: () -> Unit) {
    val vm = containerViewModel { UsersViewModel(it) }
    val s by vm.state.collectAsStateWithLifecycle()
    val selfId by vm.selfId.collectAsStateWithLifecycle()
    var passwordFor by remember { mutableStateOf<User?>(null) }
    var newPassword by remember { mutableStateOf("") }
    var roleFor by remember { mutableStateOf<User?>(null) }

    Column(Modifier.fillMaxSize()) {
        ScreenHeader("Usuários", onBack)
        Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 24.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            SectionLabel("Novo usuário")
            OutlinedTextField(s.email, { v -> vm.edit { it.copy(email = v) } }, label = { Text("E-mail") }, singleLine = true, modifier = Modifier.fillMaxWidth(), keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Email))
            OutlinedTextField(
                s.password, { v -> vm.edit { it.copy(password = v) } }, label = { Text("Senha (mínimo ${UsersState.MIN_PASSWORD} caracteres)") }, singleLine = true,
                visualTransformation = PasswordVisualTransformation(), keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password), modifier = Modifier.fillMaxWidth(),
            )
            RoleChips(s.role) { r -> vm.edit { it.copy(role = r) } }
            Button(onClick = vm::create, enabled = s.canCreate, modifier = Modifier.fillMaxWidth().height(52.dp)) { Text(if (s.saving) "Salvando…" else "Cadastrar usuário") }
            s.error?.let { Text(it, color = MaterialTheme.colorScheme.error) }
            s.notice?.let { Text(it, color = MaterialTheme.colorScheme.primary) }

            SectionLabel("Usuários", Modifier.padding(top = 12.dp))
            if (s.loading) Text("Carregando…")
            s.users.forEach { u ->
                val self = u.id == selfId
                HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
                Column(Modifier.fillMaxWidth().padding(vertical = 2.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                    Text(u.email, style = MaterialTheme.typography.titleMedium)
                    Text("${u.role.label} · ${if (u.active) "Ativo" else "Inativo"}${if (self) " · você" else ""}", style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.onSurfaceVariant)
                    FlowRow {
                        TextButton(onClick = { passwordFor = u; newPassword = "" }, enabled = !s.saving, contentPadding = PaddingValues(end = 16.dp)) { Text("Definir nova senha") }
                        // Ninguém muda o próprio perfil nem se desativa: evitaria ficar sem administrador.
                        if (!self) TextButton(onClick = { roleFor = u }, enabled = !s.saving, contentPadding = PaddingValues(end = 16.dp)) { Text("Alterar perfil") }
                        if (!self) TextButton(onClick = { vm.toggleActive(u) }, enabled = !s.saving, contentPadding = PaddingValues(end = 16.dp)) {
                            Text(if (u.active) "Desativar" else "Reativar", color = if (u.active) MaterialTheme.colorScheme.error else MaterialTheme.colorScheme.primary)
                        }
                    }
                }
            }
            HorizontalDivider(color = MaterialTheme.colorScheme.outlineVariant)
        }
    }
    roleFor?.let { user ->
        AlertDialog(
            onDismissRequest = { roleFor = null },
            title = { Text("Alterar perfil") },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(user.email, style = MaterialTheme.typography.bodySmall)
                    RoleChips(user.role) { r -> vm.setRole(user, r); roleFor = null }
                }
            },
            confirmButton = {},
            dismissButton = { TextButton(onClick = { roleFor = null }) { Text("Cancelar") } },
        )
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
        Role.entries.filter { it != Role.CUSTOMER }.forEach { r -> FilterChip(selected = selected == r, onClick = { onSelect(r) }, enabled = enabled, shape = RoundedCornerShape(10.dp), label = { Text(r.label) }, colors = appChipColors(), border = appChipBorder(selected == r),
            leadingIcon = if (selected == r) { { Icon(Icons.Filled.Check, contentDescription = "Selecionado") } } else null) }
    }
}
