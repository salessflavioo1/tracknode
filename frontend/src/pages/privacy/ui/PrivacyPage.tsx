import type { ReactElement } from 'react'
import './PrivacyPage.css'

/** Texto provisório da fase de testes: o definitivo (LGPD) entra antes de abrir contas a clientes reais. */
export function PrivacyPage(): ReactElement {
  return (
    <article className="privacy">
      <h1>Política de privacidade</h1>
      <p className="privacy__draft">Texto provisório, usado durante os testes. A versão definitiva será publicada antes da abertura ao público.</p>
      <h2>O que guardamos</h2>
      <ul>
        <li>O seu e-mail, para você entrar e recuperar a senha.</li>
        <li>A senha, só de forma embaralhada: nem nós conseguimos lê-la.</li>
        <li>Quais itens estão no seu nome, desde quando, e os avisos de perda ou roubo que você publicar.</li>
        <li>A data em que você aceitou esta política.</li>
      </ul>
      <h2>O que outras pessoas veem</h2>
      <p>Quem lê o QR de um item vê só se ele tem dono e se há aviso de perda ou roubo. A empresa que fez o item também vê desde quando ele tem dono. O seu e-mail não aparece para ninguém.</p>
      <h2>O que vai para a blockchain</h2>
      <p>Só uma impressão digital (SHA-256) de cada etapa do item. Ela não contém o seu e-mail nem outro dado seu.</p>
      <h2>Como excluir</h2>
      <p>No app, em Conta, toque em &quot;Excluir a conta&quot;. O e-mail é apagado, os seus itens ficam sem dono e o histórico deles continua, sem nada que identifique você. Cópias de segurança são descartadas em até 30 dias.</p>
    </article>
  )
}
