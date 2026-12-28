package com.tracknode.app.domain

/** Aviso publicado pelo dono. Não muda o selo, que fala dos registros. */
enum class OwnerNotice(val word: String) { LOST("perdido"), STOLEN("roubado") }

/** O que todos veem sobre o dono: se existe e o que avisou, nunca quem é (decisão posse-dos-itens). */
data class Ownership(val hasOwner: Boolean, val notice: OwnerNotice?, val noticeAt: String?)

/** Item da conta de cliente que entrou. */
data class OwnedItem(
    val item: ItemCard,
    val since: String,
    val notice: OwnerNotice?,
    val noticeAt: String?,
    /** Validade do convite aberto; nulo sem convite. */
    val transferExpiresAt: String?,
)

/** O que basta para reconhecer um item: na lista, no convite e nos títulos. */
data class ItemCard(val product: Product, val companyName: String?, val photoId: String?) {
    /** "Ateliê Norte · Coleção Inverno". */
    val from: String get() = listOfNotNull(companyName, product.collection).joinToString(" · ")
}

/** O código só existe nesta resposta: o servidor guarda apenas o hash. */
data class TransferInvite(val code: String, val expiresAt: String)

/** "Jaqueta X, 7 de 50". */
fun Product.fullTitle(): String = listOfNotNull(name, numberText()).joinToString(", ")

fun OwnerNotice.title(): String = "O dono avisou que este item foi $word"

const val SECRET_CODE_LENGTH = 12

/** Só letras e números, em maiúsculas: a pessoa digita com ou sem os traços. */
fun cleanSecretCode(raw: String): String = raw.uppercase().filter { it in 'A'..'Z' || it in '0'..'9' }.take(SECRET_CODE_LENGTH)

/** "K7QM-4XRT-9BWE". */
fun groupedSecretCode(clean: String): String = clean.chunked(4).joinToString("-")

private const val INVITE_PREFIX = "tracknode:transfer:"
private val INVITE = Regex("^${INVITE_PREFIX}([0-9A-Za-z-]{12,14})$")

/** O que vai no QR do convite. Não é endereço da web: só este app o entende, e a câmera comum não abre nada. */
fun inviteQrText(code: String): String = INVITE_PREFIX + code

fun parseInvite(text: String): String? = INVITE.matchEntire(text)?.let { cleanSecretCode(it.groupValues[1]) }?.takeIf { it.length == SECRET_CODE_LENGTH }

fun inviteMessage(product: Product, code: String, until: String): String =
    "Quero passar para você: ${product.fullTitle()}.\n\nNo app TrackNode, entre na sua conta, toque em Receber e digite o código:\n$code\n\nVale até $until e funciona uma vez."
