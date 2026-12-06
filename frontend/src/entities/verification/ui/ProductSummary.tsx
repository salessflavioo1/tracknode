import type { ReactElement } from 'react'
import { labelOf, PRODUCT_STATUS_LABEL } from '../model/labels'
import type { ProductInfo } from '../model/types'
import './ProductSummary.css'

export function ProductSummary({ product }: Readonly<{ product: ProductInfo }>): ReactElement {
  return (
    <section className="product" aria-labelledby="product-name">
      <p className="product__eyebrow">Produto verificado</p>
      <h1 className="product__name" id="product-name">{product.name}</h1>
      <dl className="product__facts">
        <div><dt>SKU</dt><dd className="mono">{product.sku}</dd></div>
        {product.lotCode !== null && <div><dt>Lote</dt><dd className="mono">{product.lotCode}</dd></div>}
        {product.origin !== null && <div><dt>Origem</dt><dd>{product.origin}</dd></div>}
        <div><dt>Situação</dt><dd>{labelOf(PRODUCT_STATUS_LABEL, product.status)}</dd></div>
      </dl>
      {product.description !== null && <p className="product__description">{product.description}</p>}
    </section>
  )
}
