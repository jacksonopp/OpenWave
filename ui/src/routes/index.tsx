import { createFileRoute } from '@tanstack/react-router'
import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import TopBar from '../components/admin/TopBar'
import HLSPlayer from '../components/HLSPlayer'
import styles from './index.module.css'

interface Station {
  username: string
  name: string
  summary: string
  isLive: boolean
  listenerCount: number
  hlsUrl: string
}

export const Route = createFileRoute('/')({
  component: ClientPage,
})

function ClientPage() {
  const [selectedStation, setSelectedStation] = useState<Station | null>(null)
  const [mobileView, setMobileView] = useState<'list' | 'player'>('list')
  const [search, setSearch] = useState('')

  const { data: stations = [] } = useQuery<Station[]>({
    queryKey: ['public-stations'],
    queryFn: () => fetch('/stations').then(r => r.json()),
    refetchInterval: 3000,
    select: (data) => data.filter(s => s.isLive),
  })

  const filtered = stations.filter(s =>
    s.name.toLowerCase().includes(search.toLowerCase()) ||
    s.username.toLowerCase().includes(search.toLowerCase())
  )

  const domain = window.location.hostname

  const handleSelectStation = (station: Station) => {
    setSelectedStation(station)
    setMobileView('player')
  }

  return (
    <div className={styles.page}>
      <TopBar activeTab="client" />
      <div className={styles.appHeader}>
        <div className={styles.headerLeft}>
          <div className={styles.iconBox}>
            <img src="/logomark.svg" alt="OpenWaves" className={styles.headerIcon} />
          </div>
          <div className={styles.headerText}>
            <span className={styles.appName}>OpenWaves</span>
            <span className={styles.appSubtitle}>Federated Audio Broadcasting</span>
          </div>
        </div>
        <div className={styles.headerRight}>
          <input
            className={styles.searchInput}
            placeholder="Search stations..."
            value={search}
            onChange={e => setSearch(e.target.value)}
          />
        </div>
      </div>
      <div className={styles.body}>
        {/* Left panel */}
        <aside className={`${styles.leftPanel} ${mobileView === 'player' ? styles.hideMobile : ''}`}>
          <div className={styles.liveHeader}>
            <div className={styles.liveDot} />
            <span className={styles.liveLabel}>Live Now</span>
            <span className={styles.liveCount}>{filtered.length}</span>
          </div>
          <div className={styles.stationList}>
            {filtered.map(station => (
              <button
                key={station.username}
                className={`${styles.stationCard} ${selectedStation?.username === station.username ? styles.stationCardActive : ''}`}
                onClick={() => handleSelectStation(station)}
              >
                <div className={styles.cardTop}>
                  <span className={styles.stationName}>{station.name}</span>
                  <span className={styles.liveBadge}>LIVE</span>
                </div>
                <div className={styles.cardHandle}>{station.username}@{domain}</div>
                <div className={styles.cardMeta}>
                  <span className={styles.listeners}>
                    <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/><circle cx="9" cy="7" r="4"/><path d="M23 21v-2a4 4 0 0 0-3-3.87"/><path d="M16 3.13a4 4 0 0 1 0 7.75"/></svg>
                    {station.listenerCount}
                  </span>
                  <span className={styles.source}>📡 {domain}</span>
                </div>
              </button>
            ))}
            {filtered.length === 0 && (
              <div className={styles.emptyList}>No live streams</div>
            )}
          </div>
          <div className={styles.userProfile}>
            <div className={styles.avatar}>JD</div>
            <div className={styles.userInfo}>
              <span className={styles.userName}>Jackson</span>
              <span className={styles.userHandle}>jackson@social.network</span>
            </div>
            <svg className={styles.chevron} width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2"><path d="m9 18 6-6-6-6"/></svg>
          </div>
        </aside>
        {/* Right panel */}
        <main className={`${styles.rightPanel} ${mobileView === 'list' ? styles.hideMobile : ''}`}>
          {mobileView === 'player' && (
            <button className={styles.backBtn} onClick={() => setMobileView('list')}>
              ← Back to streams
            </button>
          )}
          {selectedStation ? (
            <div className={styles.playerContainer}>
              <div className={styles.playerHeader}>
                <span className={styles.playerName}>{selectedStation.name}</span>
                <span className={styles.playerHandle}>{selectedStation.username}@{domain}</span>
              </div>
              <HLSPlayer src={selectedStation.hlsUrl} />
            </div>
          ) : (
            <div className={styles.emptyState}>
              <svg width="64" height="64" viewBox="0 0 24 24" fill="none" stroke="#717182" strokeWidth="1.5">
                <path d="M2 10a10 10 0 0 1 20 0"/>
                <path d="M5 12.5a7 7 0 0 1 14 0"/>
                <path d="M8.5 15a4 4 0 0 1 7 0"/>
                <circle cx="12" cy="18" r="1" fill="#717182"/>
              </svg>
              <p className={styles.emptyText}>Select a stream to start listening</p>
            </div>
          )}
        </main>
      </div>
    </div>
  )
}
