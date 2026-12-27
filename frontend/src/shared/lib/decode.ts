/** Confere um valor vindo da API. `undefined` = formato inesperado (null é um valor válido). */
export type Decoder<T> = (v: unknown) => T | undefined
export type Decoded<D> = D extends Decoder<infer T> ? T : never

export const str: Decoder<string> = (v) => (typeof v === 'string' ? v : undefined)
export const num: Decoder<number> = (v) => (typeof v === 'number' && Number.isFinite(v) ? v : undefined)
export const bool: Decoder<boolean> = (v) => (typeof v === 'boolean' ? v : undefined)

export const nullable =
  <T>(d: Decoder<T>): Decoder<T | null> =>
  (v) => (v === null ? null : d(v))

export const list =
  <T>(d: Decoder<T>): Decoder<ReadonlyArray<T>> =>
  (v) => {
    if (!Array.isArray(v)) return undefined
    const out: T[] = []
    for (const x of v) {
      const item = d(x)
      if (item === undefined) return undefined
      out.push(item)
    }
    return out
  }

/** Objeto usado como tabela: `{chave: valor}`. */
export const record =
  <T>(d: Decoder<T>): Decoder<Readonly<Record<string, T>>> =>
  (v) => {
    if (typeof v !== 'object' || v === null || Array.isArray(v)) return undefined
    const out: Record<string, T> = {}
    for (const [k, x] of Object.entries(v)) {
      const item = d(x)
      if (item === undefined) return undefined
      out[k] = item
    }
    return out
  }

/** Só os campos pedidos passam; campo novo na API é ignorado. */
export const object =
  <F extends Readonly<Record<string, Decoder<unknown>>>>(fields: F): Decoder<{ readonly [K in keyof F]: Decoded<F[K]> }> =>
  (v) => {
    if (typeof v !== 'object' || v === null || Array.isArray(v)) return undefined
    const out: Record<string, unknown> = {}
    for (const [k, d] of Object.entries(fields)) {
      const x = d((v as Readonly<Record<string, unknown>>)[k])
      if (x === undefined) return undefined
      out[k] = x
    }
    return out as { readonly [K in keyof F]: Decoded<F[K]> }
  }
