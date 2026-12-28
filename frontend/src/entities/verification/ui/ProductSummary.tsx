import { useState, type ReactElement } from 'react'
import { labelOf, PRODUCT_STATUS_LABEL } from '../model/labels'
import type { ProductInfo, Seal } from '../model/types'
import './ProductSummary.css'

type Props = Readonly<{ product: ProductInfo }>

/** Foto do modelo, com o aviso de que é ilustrativa: ela não entra na prova. Some se não carregar. */
export function ProductPhoto({ product }: Props): ReactElement | null {
  const [failed, setFailed] = useState<string | null>(null)
  if (product.photoUrl === null || failed === product.photoUrl) return null
  return (
    <>
      <img className="product__photo" src={product.photoUrl} alt={`Foto do modelo ${product.name}`} onError={() => setFailed(product.photoUrl)} />
      <p className="product__caption">Foto ilustrativa do modelo.</p>
    </>
  )
}

/** Quem fez, qual é o número e o nome. */
export function ProductTitle({ product }: Props): ReactElement {
  const from = [product.companyName, product.collection].filter((x) => x !== null).join(' · ')
  return (
    <section className="product" aria-labelledby="product-name">
      <p className="product__from">{from === '' ? 'Produto verificado' : from}</p>
      {product.serialNumber !== null && (
        <p className="product__number">
          {product.serialNumber}
          {product.editionSize !== null && <small> de {product.editionSize}</small>}
        </p>
      )}
      <h1 className="product__name" id="product-name">{product.name}</h1>
    </section>
  )
}

export function ProductFacts({ product, seal }: Props & Readonly<{ seal: Seal }>): ReactElement {
  const { ownership } = product
  return (
    <section className="facts" aria-label="Dados do produto">
      <dl className="product__facts">
        <div><dt>Código</dt><dd className="mono">{product.sku}</dd></div>
        {product.attributes.map((a) => (
          <div key={a.name}><dt>{a.name}</dt><dd>{a.value}</dd></div>
        ))}
        {product.lotCode !== null && <div><dt>Lote</dt><dd className="mono">{product.lotCode}</dd></div>}
        {product.origin !== null && <div><dt>Origem</dt><dd>{product.origin}</dd></div>}
        <div><dt>Situação</dt><dd>{labelOf(PRODUCT_STATUS_LABEL, product.status)}</dd></div>
        {ownership !== null && <div><dt>Posse</dt><dd>{ownership.hasOwner ? 'Tem dono' : 'Sem dono registrado'}</dd></div>}
      </dl>
      {ownership?.hasOwner === true && ownership.notice === null && (
        <p className="product__description">Está comprando este item? Peça ao dono para transferi-lo pelo app. Sem a transferência, ele continua no nome de outra pessoa.</p>
      )}
      {ownership !== null && ownership.notice !== null && seal === 'INTACT' && (
        <p className="product__description">O selo fala dos registros do item, que continuam sem alteração.</p>
      )}
      {product.description !== null && <p className="product__description">{product.description}</p>}
    </section>
  )
}
