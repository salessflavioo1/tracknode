# TrackNode · app Android

Kotlin · Jetpack Compose (Material 3) · Room · WorkManager · CameraX + ML Kit · Android Keystore. Protótipo de referência: `docs/prototipo/tracknode-prototipo-app.html`. Contrato da API: `docs/api.md`.

## Ambiente
`mise install` (na raiz) instala Java 21 e o SDK (`mise.toml`); o Gradle vem do wrapper (`./gradlew`). Plataforma e build-tools: `platforms/android-37.2`, `build-tools/36.0.0`.

## Comandos
```
./gradlew :app:testDebugUnitTest   # testes de JVM (sem aparelho)
./gradlew :app:connectedDebugAndroidTest  # testes instrumentais (exigem emulador ou aparelho; ver abaixo)
./gradlew :app:assembleDebug       # APK de debug (aponta para http://10.0.2.2:8080/, a API do host vista do emulador)
./gradlew :app:assembleRelease     # release minificado (R8); a assinatura é configurada fora do repositório
```
A URL da API de debug vem de `gradle.properties` (`tracknode.apiBaseUrl.debug`); o domínio do App Link do QR, de `-PappLinkHost=...`. O build release não tem padrão: exige `-Ptracknode.apiBaseUrl.release=https://...` e `-PappLinkHost=...`, senão para no `preReleaseBuild`. Nada de segredo vai no repositório.

**APK de um ambiente:** `make mobile-release` (na raiz) lê `TRACKNODE_API_URL` (com `/` no fim), `TRACKNODE_QR_HOST` (só o domínio), `TRACKNODE_KEYSTORE`, `TRACKNODE_KEY_ALIAS` e `TRACKNODE_KEYSTORE_PASSWORD` do ambiente e gera `app/build/outputs/apk/release/app-release.apk` assinado. Sem `TRACKNODE_KEYSTORE`, o Gradle gera o release sem assinatura. Guarde a chave e a senha fora do repositório e com cópia: sem ela não se atualiza um app já instalado. A impressão digital para `ANDROID_CERT_SHA256` sai de `keytool -list -v -keystore <arquivo>`.

Num celular conectado por cabo, rode `adb reverse tcp:8080 tcp:8080` e instale com `./gradlew :app:installDebug -Ptracknode.apiBaseUrl.debug=http://localhost:8080/`. Use `localhost`: HTTP puro com `127.0.0.1` é bloqueado pela configuração de rede do app.

## Como funciona
- **Sem conta:** qualquer pessoa escaneia o QR (ou abre o link dele) e vê a história do item. Clientes e equipe entram por "Entrar", e a conta decide a área.
- **Cliente:** cria a conta com um código de e-mail, registra itens com o código secreto, transfere por convite, avisa perda ou roubo e devolve à empresa (decisões contas-de-cliente e posse-dos-itens).
- **Sessão:** access token curto + refresh de uso único (decisão sessao-jwt-e-refresh), guardados cifrados (AES-GCM com chave do Android Keystore). Erro de rede nunca desloga; só a recusa do refresh encerra a sessão.
- **Offline:** leituras vêm do Room. Evento criado sem rede entra na fila com o `clientEventId` gerado no aparelho e o WorkManager envia quando houver conexão; reenviar nunca duplica. Recusa do servidor (403, 422...) fica visível como "não enviado".
- **Selo:** o texto diz o resultado (Íntegro, Prova pendente, Adulterado); a cor só reforça.
- **QR:** `https://<host>/v/<uuid>` abre o produto (App Link); EAN-13 e SKU viram busca por SKU.
- **Itens numerados:** a aba e os títulos usam o nome que a empresa dá aos itens, e as etapas são as dela. Toque longo (ou o ícone de lista) seleciona vários; o leitor soma um QR de cada vez.
- **Etiqueta:** o detalhe do produto abre a tela "QR code" (todos os perfis, também sem rede se o produto já foi baixado), que gera `https://<appLinkHost>/v/<uuid>` e compartilha (a imagem com o link da página pública na legenda) ou imprime a etiqueta. O domínio é o do build: não imprima etiquetas definitivas com um APK de teste.

## Testes instrumentais
Rodam no aparelho/emulador (`connectedDebugAndroidTest`): **Room** de verdade (ordenações, `REPLACE`, marcador de linha do tempo baixada, fila), **agendamento do WorkManager** (só com rede; evento novo durante uma rodada não se perde) e **decodificação de QR/EAN** pelo MESMO leitor de produção (`newBarcodeScanner()`): um código real é gerado com zxing e lido pelo ML Kit, o que o emulador não consegue pela câmera. **Atualização do banco** da versão 1 para a 2 sem perder a fila. 21 testes.

## Validado em aparelho físico
Galaxy A56 (SM-A566E, Android 17), 2026-12-06: câmera abre e lê o QR e o código de barras (EAN-13) de uma embalagem, e o produto abre; a fila offline entrega o evento ao religar a conexão (sem duplicar, com a hora de registro do aparelho e a prova na blockchain); os testes instrumentais passam no aparelho. Para repetir o teste offline num celular conectado por cabo, remova a ponte (`adb reverse --remove tcp:8080`) para a API parecer fora do ar e recoloque (`adb reverse tcp:8080 tcp:8080`) para ela voltar; o modo avião não serve, porque o `adb reverse` continua pelo cabo.

Provas aguardando registro na blockchain: a tela consulta de novo sozinha (3, 5, 8, 13, 20 e 30 s, só enquanto está visível e há prova pendente) e o veredito de "Verificar integridade" só some quando os eventos de fato mudam. Validado com a blockchain pausada (`kill -STOP` no `anvil`) e religada (`kill -CONT`): a prova pendente virou transação em ~10 s sem tocar na tela.

A tela de detalhe do produto observa a fila do aparelho: quando um evento é entregue ou recusado, ela se atualiza sozinha, sem depender de o app pausar e retomar.

## Pendências conhecidas
- App Link com `autoVerify`: a API serve `/.well-known/assetlinks.json` (configure `ANDROID_CERT_SHA256`), mas o proxy do domínio do QR precisa encaminhar esse caminho a ela. Falta conferir num aparelho com o domínio real.

## Teste em emulador (fumaça)
Os testes de JVM não pegam o que só o Android faz. Três defeitos só apareceram rodando num aparelho, por isso este roteiro vale a cada mudança em sessão, rede ou navegação:

```
sdkmanager "emulator" "system-images/android-36/google_apis/x86_64"
avdmanager create avd -n tn36 -k "system-images;android-36;google_apis;x86_64" -d pixel_6
emulator -avd tn36 -no-window -no-audio -no-snapshot -gpu swiftshader_indirect &
adb install -r app/build/outputs/apk/debug/app-debug.apk
adb shell cmd connectivity airplane-mode enable    # testa a fila offline; "disable" e o WorkManager entrega
adb shell am start -a android.intent.action.VIEW -d "https://<host>/v/<uuid>" com.tracknode.app   # App Link
adb logcat -d -s AndroidRuntime:E                  # travamentos
```
O emulador alcança a API do host em `10.0.2.2:8080`. Roteiro mínimo: abrir um App Link sem entrar, com o app fechado e com ele aberto; entrar, abrir produto, verificar integridade, registrar evento offline, voltar a ficar online e conferir no servidor, abrir um App Link, sair.

Lições que viraram regra:
- **Keystore não aceita IV escolhido por quem chama** (`Caller-provided IV not permitted`): deixe o provedor gerar (`AesGcmBox`).
- **Ler o corpo da resposta é leitura de rede bloqueante**: `HttpExecutor` roda em `Dispatchers.IO`, senão respostas em pedaços dão `NetworkOnMainThreadException` na thread principal.
- **`PreviewView` do CameraX em modo padrão (SurfaceView) vaza por cima de telas roláveis**: use `COMPATIBLE`.
- **O release passa pelo R8, os testes não:** o ML Kit perdeu um construtor criado por reflexão e o app fechava ao abrir a aba Escanear, só no APK distribuído. A regra está em `proguard-rules.pro` e o build de release confere os construtores. Antes de distribuir um APK, instale o próprio release e abra as quatro abas.
- Não instalamos o emulador no CI: ele fica para a máquina de quem mexe nesses pontos.
- O card "Blockchain" da tela Início mostra "Tentativas com falha", não provas: cada rodada do reenvio com a rede fora conta uma.
