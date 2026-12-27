import qrcode from 'qrcode-generator'

export const PER_SHEET = 10

export type Label = Readonly<{
  id: string
  sku: string
  name: string
  serial: number | null
  edition: number | null
  /** Linhas pequenas da etiqueta: agrupador e o que distingue o item. */
  details: ReadonlyArray<string>
}>

export function inSheets<T>(xs: ReadonlyArray<T>, size = PER_SHEET): ReadonlyArray<ReadonlyArray<T>> {
  return Array.from({ length: Math.ceil(xs.length / size) }, (_, i) => xs.slice(i * size, (i + 1) * size))
}

/** QR como um único caminho SVG de `size` módulos. Correção M: aguenta uma etiqueta um pouco gasta. */
export function qrPath(text: string): Readonly<{ size: number; path: string }> {
  const qr = qrcode(0, 'M')
  qr.addData(text)
  qr.make()
  const size = qr.getModuleCount()
  let path = ''
  for (let y = 0; y < size; y++) for (let x = 0; x < size; x++) if (qr.isDark(y, x)) path += `M${x} ${y}h1v1h-1z`
  return { size, path }
}

/** "Jaqueta X, 41 a 50": o que está na folha. */
export function sheetTitle(labels: ReadonlyArray<Label>): string {
  const first = labels[0], last = labels.at(-1)
  if (first === undefined || last === undefined) return ''
  if (first.serial === null || last.serial === null) return first.name
  return first.serial === last.serial ? `${first.name}, ${first.serial}` : `${first.name}, ${first.serial} a ${last.serial}`
}
