package com.tracknode.app.data.api

import com.tracknode.app.domain.BlockchainStatus
import com.tracknode.app.domain.Attribute
import com.tracknode.app.domain.Company
import com.tracknode.app.domain.EventCheck
import com.tracknode.app.domain.ItemCard
import com.tracknode.app.domain.OwnedItem
import com.tracknode.app.domain.OwnerNotice
import com.tracknode.app.domain.Ownership
import com.tracknode.app.domain.Product
import com.tracknode.app.domain.PublicItem
import com.tracknode.app.domain.Role
import com.tracknode.app.domain.Seal
import com.tracknode.app.domain.Step
import com.tracknode.app.domain.TimelineEvent
import com.tracknode.app.domain.User
import com.tracknode.app.domain.VerificationReport

/** Perfil desconhecido vira o de menor privilégio (AUDITOR): nunca se concede escrita por engano. */
fun String.toRole(): Role = Role.entries.firstOrNull { it.name == this } ?: Role.AUDITOR

/** Selo desconhecido não pode virar "íntegro": cai em PENDING, que o app mostra como não confirmado. */
fun String.toSeal(): Seal = Seal.entries.firstOrNull { it.name == this } ?: Seal.PENDING

fun UserDto.toDomain() = User(id, email, role.toRole(), active)

fun ProductDto.toDomain() = Product(
    id, name, sku, origin, lotCode, description, currentStatus,
    collection, serialNumber, editionSize, attributes.map { Attribute(it.name, it.value) }, lastEvent?.status,
)

fun CompanyDto.toDomain() = Company(
    itemLabel.ifBlank { Company.DEFAULT.itemLabel }, itemLabelPlural?.ifBlank { null } ?: Company.DEFAULT.itemLabelPlural, steps.map { Step(it.status, it.label) },
)

fun EventDto.toDomain() = TimelineEvent(
    id, productId, status, stage, location, description, timestamp, latitude, longitude, accuracyMeters,
    clientEventId, recordedAt, transactionHash, onChainTxHash,
)

fun VerificationDto.toDomain() = VerificationReport(
    seal = seal.toSeal(),
    checkedAt = checkedAt,
    events = events.map { EventCheck(it.id, it.seal.toSeal(), it.onChainChecked) },
)

fun BlockchainStatusDto.toDomain() = BlockchainStatus(
    enabled, reachable, contractVerified, currentBlock, totalProofs, registeredProofs, pendingProofs, registrationFailures, chainId,
)

fun PublicItemDto.toDomain() = PublicItem(
    product = product.run {
        Product(id, name, sku, origin, lotCode, description, status, collection, serialNumber, editionSize, attributes.map { Attribute(it.name, it.value) })
    },
    companyName = product.companyName,
    photoId = product.photoUrl.toPhotoId(),
    report = VerificationReport(seal.toSeal(), checkedAt, events.map { EventCheck(it.id, it.seal.toSeal(), it.onChainChecked) }),
    events = events.map {
        TimelineEvent(
            it.id, product.id, it.status, it.stage, it.location, it.description, it.timestamp, it.latitude, it.longitude, accuracyMeters = null,
            clientEventId = "", recordedAt = it.timestamp, proofHash = it.proofHash, onChainTxHash = it.onChainTxHash,
        )
    },
    chainId = chainId,
    ownership = product.ownership?.let { Ownership(it.hasOwner, it.notice?.toNotice(), it.noticeAt) },
)

private fun String?.toPhotoId(): String? = this?.substringAfterLast('/')?.ifBlank { null }

private fun String.toNotice(): OwnerNotice? = OwnerNotice.entries.firstOrNull { it.name == this }

fun OwnedItemDto.toCard() = ItemCard(
    Product(productId, name, sku, null, null, null, status, collection, serialNumber, editionSize), companyName, photoUrl.toPhotoId(),
)

fun OwnedItemDto.toDomain() = OwnedItem(toCard(), since, notice?.toNotice(), noticeAt, transferExpiresAt)
