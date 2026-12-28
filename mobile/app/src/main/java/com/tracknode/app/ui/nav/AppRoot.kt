package com.tracknode.app.ui.nav

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.NavigationBarItemDefaults
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.consumeWindowInsets
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.text.style.TextOverflow
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import android.net.Uri
import androidx.navigation.NavBackStackEntry
import androidx.navigation.NavDestination.Companion.hierarchy
import androidx.navigation.NavGraph.Companion.findStartDestination
import androidx.navigation.NavGraphBuilder
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.navigation
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import androidx.navigation.NavType
import kotlinx.coroutines.launch
import com.tracknode.app.data.session.StoredSession
import com.tracknode.app.domain.Role
import com.tracknode.app.ui.appContainer
import com.tracknode.app.ui.common.AppIcons
import com.tracknode.app.ui.home.HomeScreen
import com.tracknode.app.ui.login.LoginScreen
import com.tracknode.app.ui.login.ResetPasswordScreen
import com.tracknode.app.ui.login.SignupScreen
import com.tracknode.app.ui.visitor.PublicItemScreen
import com.tracknode.app.ui.visitor.WelcomeScreen
import com.tracknode.app.ui.products.NewEventScreen
import com.tracknode.app.ui.products.NewProductScreen
import com.tracknode.app.ui.products.ProductDetailScreen
import com.tracknode.app.ui.products.ProductQrScreen
import com.tracknode.app.ui.products.ProductsScreen
import com.tracknode.app.ui.profile.ProfileScreen
import com.tracknode.app.ui.profile.UsersScreen
import com.tracknode.app.ui.scan.ScanScreen

private sealed interface Gate {
    data object Loading : Gate
    data object LoggedOut : Gate
    data class LoggedIn(val session: StoredSession) : Gate
}

/** Sem sessão: consulta pública, entrar e criar conta. Com sessão: as abas da equipe ou as do cliente. A decisão vem do armazenamento, então sair ou expirar troca a tela sozinho. */
@Composable
fun AppRoot() {
    val container = appContainer()
    val gate by remember(container) {
        kotlinx.coroutines.flow.flow<Gate> {
            emit(Gate.Loading)
            container.sessionStore.session.collect { emit(if (it == null) Gate.LoggedOut else Gate.LoggedIn(it)) }
        }
    }.collectAsStateWithLifecycle(initialValue = Gate.Loading)

    when (val g = gate) {
        Gate.Loading -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) { CircularProgressIndicator() }
        Gate.LoggedOut -> VisitorShell()
        is Gate.LoggedIn -> {
            LaunchedEffect(Unit) { // o item em que tocaram "Este item é meu" antes de entrar
                container.afterLogin.value?.let { container.pendingDeepLink.value = it }
                container.afterLogin.value = null
            }
            if (g.session.user.role == Role.CUSTOMER) CustomerShell(g.session) else MainShell(g.session)
        }
    }
}

/** Quem não tem conta: escaneia e vê a história do item. */
@Composable
private fun VisitorShell() {
    val container = appContainer()
    val nav = rememberNavController()
    val pendingLink by container.pendingDeepLink.collectAsStateWithLifecycle()

    NavHost(nav, startDestination = "welcome") {
        composable("welcome") { WelcomeScreen(onScan = { nav.navigate("scan") }, onLogin = { nav.navigate("login") }, onSignup = { nav.navigate("signup") }) }
        composable("scan") { ScanScreen(onOpenProduct = { nav.navigate("item/$it") }, onBack = { nav.popBackStack() }) }
        composable("item/{id}", listOf(navArgument("id") { type = NavType.StringType })) { entry ->
            val id = entry.arguments?.getString("id").orEmpty()
            PublicItemScreen(
                id, onBack = { nav.popBackStack() }, onScanAnother = { nav.navigate("scan") { popUpTo("welcome") } },
                onClaim = { container.afterLogin.value = id; nav.navigate("login") },
            )
        }
        composable("login") {
            LoginScreen(onBack = { nav.popBackStack() }, onSignup = { nav.navigate("signup") { launchSingleTop = true } }, onForgot = { nav.navigate("reset/${Uri.encode(it)}") })
        }
        composable("signup") { SignupScreen(onBack = { nav.popBackStack() }, onHaveAccount = { nav.navigate("login") { popUpTo("signup") { inclusive = true }; launchSingleTop = true } }) }
        composable("reset/{email}", listOf(navArgument("email") { type = NavType.StringType })) { entry ->
            ResetPasswordScreen(entry.arguments?.getString("email").orEmpty(), onBack = { nav.popBackStack() })
        }
    }
    // Sessão que expirou: volta direto ao login, com o aviso.
    var expiredHandled by rememberSaveable { mutableStateOf(false) } // só uma vez: girar a tela não traz o login de volta
    LaunchedEffect(Unit) {
        if (container.sessions.expired.value && !expiredHandled) nav.navigate("login") { launchSingleTop = true }
        expiredHandled = true
    }
    LaunchedEffect(pendingLink) {
        pendingLink?.let { id ->
            container.pendingDeepLink.value = null
            nav.navigate("item/$id") { popUpTo("welcome") }
        }
    }
}

internal data class Tab(val graph: String, val start: String, val label: String?, val icon: ImageVector)

private val TABS = listOf(
    Tab("tab_home", "home", "Início", AppIcons.Home),
    Tab("tab_products", "products", null /* o nome que a empresa dá aos itens */, AppIcons.Box),
    Tab("tab_scan", "scan", "Escanear", AppIcons.Scan),
    Tab("tab_profile", "profile", "Perfil", AppIcons.Person),
)

@Composable
private fun MainShell(session: StoredSession) {
    val container = appContainer()
    val nav = rememberNavController()
    val backStack by nav.currentBackStackEntryAsState()
    val snackbar = remember { SnackbarHostState() }
    // Escopo da casca, não da tela de registro: ela fecha logo depois de avisar e levaria o aviso junto.
    val scope = rememberCoroutineScope()
    val notify: (String) -> Unit = { text -> scope.launch { snackbar.showSnackbar(text) } }
    val pendingLink by container.pendingDeepLink.collectAsStateWithLifecycle()

    val company by container.company.company.collectAsStateWithLifecycle()
    LaunchedEffect(session.user.id) {
        if (container.outboxDao.countSendable() > 0) container.outboxScheduler.retryNow() // sobrou de antes de o app fechar
        container.company.refresh()
    }

    // QR aberto por App Link: leva ao produto na aba Escanear.
    LaunchedEffect(pendingLink) {
        pendingLink?.let { id ->
            container.pendingDeepLink.value = null
            // Primeiro a raiz da aba (o leitor), depois o produto por cima: assim "voltar" e tocar na aba levam ao leitor.
            nav.openTab("tab_scan", restore = false)
            nav.navigate("scan/product/$id")
        }
    }

    Scaffold(
        snackbarHost = { SnackbarHost(snackbar) },
        bottomBar = {
            TabBar(TABS, nav, backStack) { it.label ?: company.itemLabelPlural }
        },
    ) { padding ->
        // Só a parte de baixo (barra de abas): o topo é tratado por cada tela, senão o recuo da barra de status contaria duas vezes.
        // Com o teclado aberto, o conteúdo termina acima dele (a barra de abas, já descontada, fica atrás do teclado).
        val bottom = PaddingValues(bottom = padding.calculateBottomPadding())
        NavHost(nav, startDestination = "tab_home", modifier = Modifier.padding(bottom).consumeWindowInsets(bottom).imePadding()) {
            navigation(route = "tab_home", startDestination = "home") {
                composable("home") { HomeScreen(session.user.email, session.user.role.label) }
            }
            navigation(route = "tab_products", startDestination = "products") {
                composable("products") {
                    ProductsScreen(
                        onOpen = { nav.navigate("products/product/$it") }, onNew = { nav.navigate("products/new") },
                        onRegister = { ids -> nav.navigate("products/event/${ids.joinToString(",")}") },
                    )
                }
                composable("products/new") {
                    NewProductScreen(onBack = { nav.popBackStack() }, onCreated = { id ->
                        nav.navigate("products/product/$id") { popUpTo("products") }
                    })
                }
                productFlow("products", nav, notify)
            }
            navigation(route = "tab_scan", startDestination = "scan") {
                composable("scan") { ScanScreen(onOpenProduct = { nav.navigate("scan/product/$it") }) }
                productFlow("scan", nav, notify)
            }
            navigation(route = "tab_profile", startDestination = "profile") {
                composable("profile") { ProfileScreen(onUsers = { nav.navigate("profile/users") }) }
                composable("profile/users") { UsersScreen(onBack = { nav.popBackStack() }) }
            }
        }
    }
}

@Composable
internal fun TabBar(tabs: List<Tab>, nav: NavHostController, current: NavBackStackEntry?, label: (Tab) -> String) {
    NavigationBar {
        tabs.forEach { tab ->
            val selected = current?.destination?.hierarchy?.any { it.route == tab.graph } == true
            NavigationBarItem(
                selected = selected,
                onClick = {
                    // Tocar na aba já aberta a reinicia na raiz; em outra aba, retoma a pilha em que ela estava.
                    if (selected) nav.navigate(tab.graph) {
                        popUpTo(tab.graph) { inclusive = true }
                        launchSingleTop = true
                    } else nav.openTab(tab.graph)
                },
                icon = { Icon(tab.icon, contentDescription = null) },
                label = { Text(label(tab), maxLines = 1, overflow = TextOverflow.Ellipsis) },
                colors = NavigationBarItemDefaults.colors(
                    indicatorColor = MaterialTheme.colorScheme.primaryContainer,
                    selectedIconColor = MaterialTheme.colorScheme.onPrimaryContainer,
                    selectedTextColor = MaterialTheme.colorScheme.onSurface,
                ),
            )
        }
    }
}

/** Troca de aba guardando a pilha da que fica. Sem [restore], a nova começa na raiz. */
internal fun NavHostController.openTab(graph: String, restore: Boolean = true) = navigate(graph) {
    popUpTo(this@openTab.graph.findStartDestination().id) { saveState = true }
    launchSingleTop = true
    restoreState = restore
}

/** Detalhe do produto e registro de evento, repetidos em cada aba para que cada uma tenha a própria pilha. */
private fun NavGraphBuilder.productFlow(prefix: String, nav: NavHostController, notify: (String) -> Unit) {
    val idArg = listOf(navArgument("id") { type = NavType.StringType })
    composable("$prefix/product/{id}", idArg) { entry ->
        val id = entry.arguments?.getString("id").orEmpty()
        ProductDetailScreen(id, onBack = { nav.popBackStack() }, onNewEvent = { nav.navigate("$prefix/event/$id") }, onQr = { nav.navigate("$prefix/qr/$id") })
    }
    composable("$prefix/qr/{id}", idArg) { entry ->
        ProductQrScreen(entry.arguments?.getString("id").orEmpty(), onBack = { nav.popBackStack() })
    }
    composable("$prefix/event/{id}", idArg) { entry ->
        // Um id, ou vários separados por vírgula quando a etapa vale para uma seleção.
        val ids = entry.arguments?.getString("id").orEmpty().split(",")
        NewEventScreen(ids, onBack = { nav.popBackStack() }, onDone = { queued ->
            nav.popBackStack()
            if (queued) notify(if (ids.size > 1) "Etapa guardada em ${ids.size} itens. O envio segue sozinho." else "Guardado no aparelho. Será enviado assim que possível.")
        })
    }
}
