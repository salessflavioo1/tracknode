import { useEffect, useState, type ReactElement, type ReactNode } from 'react'
import { createPortal } from 'react-dom'
import './print.css'

type Job = Readonly<{ n: number; content: ReactNode }>

/**
 * Imprime `content` sozinho na página, pela janela de impressão do navegador (que também salva em PDF).
 * O conteúdo fica montado e invisível depois: alguns navegadores avisam que terminaram antes de ler a página.
 */
export function usePrint(): Readonly<{ print: (content: ReactNode) => void; area: ReactElement | null }> {
  const [job, setJob] = useState<Job | null>(null)
  const n = job?.n ?? 0
  useEffect(() => {
    if (n === 0) return
    let cancelled = false
    void document.fonts.ready.then(() => {
      if (!cancelled) window.print()
    })
    return () => {
      cancelled = true
    }
  }, [n])
  return {
    print: (content) => setJob((j) => ({ n: (j?.n ?? 0) + 1, content })),
    area: job === null ? null : (createPortal(<div className="print-area">{job.content}</div>, document.body) as ReactElement),
  }
}
