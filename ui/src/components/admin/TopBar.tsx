import { Link, useRouterState, useNavigate } from '@tanstack/react-router'
import styles from './TopBar.module.css'

interface TopBarProps {
  activeTab?: 'client' | 'admin'
}

export default function TopBar({ activeTab }: TopBarProps) {
  const routerState = useRouterState()
  const navigate = useNavigate()
  const path = routerState.location.pathname
  const isClient = activeTab === 'client' || (!activeTab && path === '/')
  const isAdmin = activeTab === 'admin' || (!activeTab && path.startsWith('/admin'))

  const handleAdminClick = (e: React.MouseEvent) => {
    e.preventDefault()
    const hasAuth = localStorage.getItem('jwtToken') || localStorage.getItem('adminKey')
    if (hasAuth) {
      navigate({ to: '/admin/streams' })
    } else {
      navigate({ to: '/login' })
    }
  }

  return (
    <header className={styles.topBar}>
      <div className={styles.left}>
        <img src="/logomark.svg" alt="OpenWaves" className={styles.logoImg} />
        <span className={styles.brandName}>OpenWaves Protocol</span>
        <div className={styles.divider} />
        <nav className={styles.tabs}>
          <Link to="/" className={`${styles.tab} ${isClient ? styles.tabActive : ''}`}>
            Client
          </Link>
          <a
            href="/admin/streams"
            onClick={handleAdminClick}
            className={`${styles.tab} ${isAdmin ? styles.tabActive : ''}`}
          >
            Admin
          </a>
        </nav>
      </div>
      <div className={styles.right}>
        <span className={styles.fedText}>Federated via ActivityPub</span>
      </div>
    </header>
  )
}
