package com.tracknode.app.data.repo

import android.content.Context
import com.tracknode.app.data.api.ApiResult
import com.tracknode.app.data.api.CompanyDto
import com.tracknode.app.data.api.StepDto
import com.tracknode.app.data.api.TrackNodeApi
import com.tracknode.app.data.api.toDomain
import com.tracknode.app.domain.Company
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.serialization.json.Json

/** Nomes e etapas da empresa guardados no aparelho, para o app falar a língua dela também sem rede. */
interface CompanyCache {
    fun read(): String?
    fun write(value: String?)
}

class CompanyRepository(private val api: TrackNodeApi, private val cache: CompanyCache, private val json: Json) {
    private val _company = MutableStateFlow(cache.read()?.let(::decode) ?: Company.DEFAULT)
    val company: StateFlow<Company> = _company

    // Muda ao apagar os dados: uma resposta pedida pela conta anterior não volta a gravar depois disso.
    @Volatile
    private var generation = 0

    /** Falha (sem rede, servidor antigo) mantém o que já se sabe: nome de etapa nunca impede o trabalho. */
    suspend fun refresh() {
        val asked = generation
        val fresh = (api.company() as? ApiResult.Ok)?.value ?: return
        if (asked != generation) return
        cache.write(json.encodeToString(CompanyDto(fresh.itemLabel, fresh.itemLabelPlural, fresh.steps.map { StepDto(it.status, it.label) })))
        _company.value = fresh
    }

    fun clear() {
        generation++
        cache.write(null)
        _company.value = Company.DEFAULT
    }

    private fun decode(text: String): Company? = runCatching { json.decodeFromString<CompanyDto>(text).toDomain() }.getOrNull()
}

class SharedPrefsCompanyCache(context: Context) : CompanyCache {
    private val prefs = context.getSharedPreferences("tracknode_company", Context.MODE_PRIVATE)

    override fun read(): String? = prefs.getString(KEY, null)

    override fun write(value: String?) = prefs.edit().apply { if (value == null) remove(KEY) else putString(KEY, value) }.apply()

    private companion object {
        const val KEY = "company"
    }
}
