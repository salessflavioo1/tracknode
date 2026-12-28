package com.tracknode.app.ui.nav

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Modifier
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.NavBackStackEntry
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.navigation
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import com.tracknode.app.data.session.StoredSession
import com.tracknode.app.ui.appContainer
import com.tracknode.app.ui.common.AppIcons
import com.tracknode.app.ui.customer.AccountScreen
import com.tracknode.app.ui.customer.ChangePasswordScreen
import com.tracknode.app.ui.customer.ClaimScreen
import com.tracknode.app.ui.customer.DeleteAccountScreen
import com.tracknode.app.ui.customer.InviteScreen
import com.tracknode.app.ui.customer.MyItemScreen
import com.tracknode.app.ui.customer.MyItemsScreen
import com.tracknode.app.ui.customer.NoticeScreen
import com.tracknode.app.ui.customer.ReceiveScreen
import com.tracknode.app.ui.customer.ReleaseScreen
import com.tracknode.app.ui.scan.ScanScreen
import com.tracknode.app.ui.visitor.PublicItemScreen
import kotlinx.coroutines.launch

private val CUSTOMER_TABS = listOf(
    Tab("tab_items", "items", "Meus itens", AppIcons.Box),
    Tab("tab_scan", "scan", "Escanear", AppIcons.Scan),
    Tab("tab_account", "account", "Conta", AppIcons.Person),
)

private fun NavBackStackEntry.id(): String = arguments?.getString("id").orEmpty()

/** A conta de cliente: os próprios itens, o leitor e a conta. A barra de abas aparece só nas telas principais, como no desenho. */
@Composable
internal fun CustomerShell(session: StoredSession) {
    val container = appContainer()
    val nav = rememberNavController()
    val backStack by nav.currentBackStackEntryAsState()
    val snackbar = remember { SnackbarHostState() }
    val scope = rememberCoroutineScope()
    val notify: (String) -> Unit = { text -> scope.launch { snackbar.showSnackbar(text) } }
    val pendingLink by container.pendingDeepLink.collectAsStateWithLifecycle()

    // Depois de registrar ou receber: o item abre na lista, e "voltar" leva a ela, não à tela do código já usado.
    val openMine: (String) -> Unit = { id ->
        nav.navigate("tab_items") { popUpTo("tab_items") { inclusive = true }; launchSingleTop = true }
        nav.navigate("items/item/$id")
    }
    LaunchedEffect(pendingLink) {
        pendingLink?.let { id ->
            container.pendingDeepLink.value = null
            nav.openTab("tab_scan", restore = false)
            nav.navigate("scan/item/$id")
        }
    }

    Scaffold(
        snackbarHost = { SnackbarHost(snackbar) },
        bottomBar = { if (CUSTOMER_TABS.any { it.start == backStack?.destination?.route }) TabBar(CUSTOMER_TABS, nav, backStack) { it.label.orEmpty() } },
    ) { padding ->
        val bottom = PaddingValues(bottom = padding.calculateBottomPadding())
        val idArg = listOf(navArgument("id") { type = NavType.StringType })
        NavHost(nav, startDestination = "tab_items", modifier = Modifier.padding(bottom).consumeWindowInsets(bottom)) {
            navigation(route = "tab_items", startDestination = "items") {
                composable("items") {
                    MyItemsScreen(onOpen = { nav.navigate("items/item/$it") }, onReceive = { nav.navigate("items/receive") }, onScan = { nav.openTab("tab_scan", restore = false) })
                }
                composable("items/receive") {
                    ReceiveScreen(null, onBack = { nav.popBackStack() }, onScan = { nav.openTab("tab_scan", restore = false) }, onDone = { openMine(it); notify("O item agora é seu.") })
                }
                composable("items/item/{id}", idArg) { e ->
                    val id = e.id()
                    MyItemScreen(
                        id, onBack = { nav.popBackStack() }, onTransfer = { nav.navigate("items/transfer/$id") }, onNotice = { nav.navigate("items/notice/$id") },
                        onRelease = { nav.navigate("items/release/$id") }, onHistory = { nav.navigate("items/history/$id") },
                    )
                }
                composable("items/history/{id}", idArg) { e -> PublicItemScreen(e.id(), onBack = { nav.popBackStack() }) }
                composable("items/notice/{id}", idArg) { e -> NoticeScreen(e.id(), onBack = { nav.popBackStack() }) }
                composable("items/transfer/{id}", idArg) { e -> InviteScreen(e.id(), onBack = { nav.popBackStack() }) }
                composable("items/release/{id}", idArg) { e ->
                    ReleaseScreen(e.id(), onBack = { nav.popBackStack() }, onDone = { nav.popBackStack("items", inclusive = false); notify("Item devolvido à empresa.") })
                }
            }
            navigation(route = "tab_scan", startDestination = "scan") {
                composable("scan") { ScanScreen(onOpenProduct = { nav.navigate("scan/item/$it") }, visitor = true, onInvite = { nav.navigate("scan/receive/$it") }) }
                composable("scan/item/{id}", idArg) { e ->
                    val id = e.id()
                    PublicItemScreen(id, onBack = { nav.popBackStack() }, onScanAnother = { nav.popBackStack("scan", inclusive = false) }, onClaim = { nav.navigate("scan/claim/$id") }, onOpenMine = { openMine(id) })
                }
                composable("scan/claim/{id}", idArg) { e -> ClaimScreen(e.id(), onBack = { nav.popBackStack() }, onDone = { openMine(e.id()); notify("O item agora está no seu nome.") }) }
                composable("scan/receive/{id}", idArg) { e ->
                    ReceiveScreen(e.id(), onBack = { nav.popBackStack() }, onScan = { nav.popBackStack("scan", inclusive = false) }, onDone = { openMine(it); notify("O item agora é seu.") })
                }
            }
            navigation(route = "tab_account", startDestination = "account") {
                composable("account") { AccountScreen(session.user.email, onPassword = { nav.navigate("account/password") }, onDelete = { nav.navigate("account/delete") }) }
                composable("account/password") { ChangePasswordScreen(onBack = { nav.popBackStack() }, onDone = { nav.popBackStack(); notify("Senha trocada.") }) }
                composable("account/delete") { DeleteAccountScreen(onBack = { nav.popBackStack() }) }
            }
        }
    }
}
