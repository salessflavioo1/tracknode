import { useRef, useState, type ReactElement } from 'react'
import { useRemovePhoto, useSetPhoto, type Model } from '../../../entities/catalog'
import { ImageIcon } from '../../../shared/ui/icons'
import { Alert, Button, Failure } from '../../../shared/ui/panel'
import { shrink } from '../model/shrink'
import './ModelPhoto.css'

/** Foto do modelo, igual para todos os itens. Troca mesmo com o cadastro travado, porque não entra na prova. */
export function ModelPhoto({ model, writable }: Readonly<{ model: Model; writable: boolean }>): ReactElement | null {
  const input = useRef<HTMLInputElement>(null)
  const [refused, setRefused] = useState<string | null>(null)
  const [preparing, setPreparing] = useState(false)
  const save = useSetPhoto(model.id)
  const remove = useRemovePhoto(model.id)
  const busy = preparing || save.isPending || remove.isPending
  if (!writable && model.photoUrl === null) return null

  const choose = async (file: File | undefined): Promise<void> => {
    if (file === undefined) return
    save.reset()
    remove.reset()
    setPreparing(true)
    const small = await shrink(file)
    setPreparing(false)
    setRefused(small.ok ? null : small.error)
    if (small.ok) save.mutate(small.value)
  }
  const pick = (): void => input.current?.click()
  return (
    <section className="p-card p-stack" aria-labelledby="photo-title">
      <h2 className="p-h2" id="photo-title">
        Foto do modelo
      </h2>
      {model.photoUrl === null ? (
        <button type="button" className="photo-drop" onClick={pick} disabled={busy}>
          <ImageIcon size={28} />
          {busy ? 'Enviando…' : 'Escolher foto'}
        </button>
      ) : (
        <div className="photo-row">
          <img className="photo-thumb" src={model.photoUrl} alt={`Foto de ${model.name}`} />
          <div className="p-stack">
            <p className="p-note">Aparece na página do QR e no app, para todos os itens deste modelo.</p>
            {writable && (
              <div className="p-actions">
                <Button onClick={pick} disabled={busy}>
                  {preparing || save.isPending ? 'Enviando…' : 'Trocar foto'}
                </Button>
                <Button onClick={() => remove.mutate()} disabled={busy}>
                  Remover
                </Button>
              </div>
            )}
          </div>
        </div>
      )}
      {writable && (
        <>
          <p className="p-note">JPG ou PNG, até 5 MB. A foto pode mudar a qualquer momento, porque não entra na prova.</p>
          <input
            ref={input}
            type="file"
            accept="image/jpeg,image/png"
            hidden
            aria-label="Arquivo da foto"
            onChange={(e) => {
              void choose(e.target.files?.[0])
              e.target.value = '' // escolher o mesmo arquivo de novo também conta
            }}
          />
        </>
      )}
      {refused !== null && <Alert>{refused}</Alert>}
      <Failure error={save.error ?? remove.error} />
    </section>
  )
}
