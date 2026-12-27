import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { useEffect, useState, type ReactElement } from 'react'
import { useCompany, type Company } from '../../entities/company'
import { canWrite, restoreSession, useSession, type User } from '../../entities/session'
import { CompaniesPage, SettingsPage, TeamPage } from '../../pages/panel-admin'
import { CollectionPage, CollectionsPage, EditModelPage, GeneratePage, ModelPage, NewModelPage } from '../../pages/panel-catalog'
import { ItemPage, ItemsPage } from '../../pages/panel-items'
import { LoginPage } from '../../pages/panel-login'
import { errorText, isPassing } from '../../shared/api/panel'
import { usePathname } from '../../shared/lib/router'
import { Alert, Button, Head, LinkTo, Loaded } from '../../shared/ui/panel'
import { PanelShell, type NavLink } from '../../widgets/panel-shell'
import { parsePanelRoute, type PanelRoute } from './routes'

// Um cache por conta: quem entra depois nunca vê o que a anterior carregou.
const newClient = (): QueryClient => new QueryClient({ defaultOptions: { queries: { retry: (n, e) => n < 1 && isPassing(e), retryDelay: 800 } } })

export default function PanelApp(): ReactElement | null {
  const session = useSession()
  useEffect(() => {
    document.title = 'Painel · TrackNode'
    void restoreSession()
  }, [])

  switch (session.status) {
    case 'checking':
      return null
    case 'offline':
      return (
        <main className="p-page p-stack">
          <Alert>{errorText(session.error)}</Alert>
          <div>
            <Button onClick={() => void restoreSession()}>Tentar de novo</Button>
          </div>
        </main>
      )
    case 'signed_out':
      return <LoginPage expired={session.expired} />
    case 'signed_in':
      return <SignedIn key={session.user.id} user={session.user} />
  }
}

function SignedIn({ user }: Readonly<{ user: User }>): ReactElement {
  const [client] = useState(newClient)
  return <QueryClientProvider client={client}>{user.role === 'PLATFORM' ? <Platform user={user} /> : <Team user={user} />}</QueryClientProvider>
}

function Platform({ user }: Readonly<{ user: User }>): ReactElement {
  const route = parsePanelRoute(usePathname(), user.role)
  return (
    <PanelShell user={user} owner="Plataforma" links={[{ to: '/painel', label: 'Empresas', current: route.kind === 'companies' }]}>
      {route.kind === 'companies' ? <CompaniesPage /> : <Unknown />}
    </PanelShell>
  )
}

function linksFor(user: User, company: Company | undefined, route: PanelRoute): ReadonlyArray<NavLink> {
  const inItems = route.kind === 'items' || route.kind === 'item'
  const admin: ReadonlyArray<NavLink> = [
    { to: '/painel/equipe', label: 'Equipe', current: route.kind === 'team' },
    { to: '/painel/ajustes', label: 'Ajustes', current: route.kind === 'settings' },
  ]
  return [
    { to: '/painel', label: company?.collectionLabelPlural ?? '…', current: !inItems && !['team', 'settings', 'unknown'].includes(route.kind) },
    { to: '/painel/itens', label: company?.itemLabelPlural ?? '…', current: inItems },
    ...(user.role === 'ADMIN' ? admin : []),
  ]
}

function Team({ user }: Readonly<{ user: User }>): ReactElement {
  const pathname = usePathname()
  const route = parsePanelRoute(pathname, user.role)
  const company = useCompany()
  return (
    <PanelShell user={user} owner={company.data?.name ?? ''} links={linksFor(user, company.data, route)}>
      <Loaded query={company}>{(c) => <Screen key={pathname} route={route} company={c} user={user} />}</Loaded>
    </PanelShell>
  )
}

function Screen({ route, company, user }: Readonly<{ route: PanelRoute; company: Company; user: User }>): ReactElement {
  const writable = canWrite(user.role)
  switch (route.kind) {
    case 'collections':
      return <CollectionsPage company={company} writable={writable} />
    case 'collection':
      return <CollectionPage id={route.id} company={company} writable={writable} />
    case 'new-model':
      return <NewModelPage collectionId={route.id} />
    case 'edit-model':
      return <EditModelPage id={route.id} />
    case 'model':
      return <ModelPage id={route.id} company={company} writable={writable} />
    case 'generate':
      return <GeneratePage id={route.id} />
    case 'items':
      return <ItemsPage company={company} writable={writable} />
    case 'item':
      return <ItemPage id={route.id} company={company} writable={writable} />
    case 'team':
      return <TeamPage me={user.id} />
    case 'settings':
      return <SettingsPage company={company} />
    case 'companies':
    case 'unknown':
      return <Unknown />
  }
}

const Unknown = (): ReactElement => (
  <>
    <Head title="Página não encontrada" />
    <LinkTo to="/painel" className="p-btn">
      Ir para o início
    </LinkTo>
  </>
)
