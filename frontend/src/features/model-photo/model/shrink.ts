import { err, ok, type Result } from '../../../shared/lib/result'

export const MAX_FILE = 5 * 1024 * 1024
const MAX_SENT = 1024 * 1024 // teto do servidor
const MAX_SIDE = 1600

/** Motivo para recusar o arquivo antes de abri-lo, ou null. */
export function rejection(file: Readonly<{ type: string; size: number }>): string | null {
  if (file.type !== 'image/jpeg' && file.type !== 'image/png') return 'Escolha uma foto em JPG ou PNG.'
  return file.size > MAX_FILE ? 'A foto passa de 5 MB. Escolha uma menor.' : null
}

/** Cabe em MAX_SIDE sem deformar; imagem pequena não cresce. */
export function fit(width: number, height: number): Readonly<{ width: number; height: number }> {
  const scale = Math.min(1, MAX_SIDE / Math.max(width, height))
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) }
}

/** Reduz no navegador: a foto do celular tem vários MB, e o servidor aceita 1. */
export async function shrink(file: File): Promise<Result<Blob, string>> {
  const refused = rejection(file)
  if (refused !== null) return err(refused)
  let bitmap: ImageBitmap
  try {
    bitmap = await createImageBitmap(file)
  } catch {
    return err('Não foi possível abrir esta foto. Tente outra.')
  }
  const canvas = Object.assign(document.createElement('canvas'), fit(bitmap.width, bitmap.height))
  const ctx = canvas.getContext('2d')
  if (ctx === null) return err('Este navegador não conseguiu preparar a foto.')
  ctx.fillStyle = '#fff' // JPEG não tem transparência
  ctx.fillRect(0, 0, canvas.width, canvas.height)
  ctx.drawImage(bitmap, 0, 0, canvas.width, canvas.height)
  bitmap.close()
  for (const quality of [0.85, 0.7, 0.5]) {
    const blob = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/jpeg', quality))
    if (blob !== null && blob.size <= MAX_SENT) return ok(blob)
  }
  return err('A foto continua grande demais depois de reduzida. Escolha outra.')
}
