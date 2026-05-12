import { useState } from 'react';
import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { useAuth } from '../../context/AuthContext';
import styles from './FederationPage.module.css';

type Tab = 'followers' | 'allowlist';

export default function FederationPage() {
  const { client } = useAuth();
  const queryClient = useQueryClient();
  const [selectedStation, setSelectedStation] = useState('');
  const [activeTab, setActiveTab] = useState<Tab>('followers');
  const [newAllow, setNewAllow] = useState('');
  const [allowError, setAllowError] = useState('');

  const { data: stations = [] } = useQuery({
    queryKey: ['stations'],
    queryFn: () => client!.listStations(),
    enabled: !!client,
  });

  const station = selectedStation || stations[0]?.username || '';

  const { data: followers = [], error: followersError } = useQuery({
    queryKey: ['followers', station],
    queryFn: () => client!.listFollowers(station),
    enabled: !!client && !!station && activeTab === 'followers',
  });

  const { data: allowlist = [], error: allowlistError } = useQuery({
    queryKey: ['allowlist', station],
    queryFn: () => client!.listAllowlist(station),
    enabled: !!client && !!station && activeTab === 'allowlist',
  });

  const addAllowMutation = useMutation({
    mutationFn: (url: string) => client!.addAllowlist(station, url),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['allowlist', station] });
      setNewAllow('');
      setAllowError('');
    },
    onError: (e) => setAllowError(e instanceof Error ? e.message : 'Failed to add'),
  });

  const removeAllowMutation = useMutation({
    mutationFn: (url: string) => client!.removeAllowlist(station, url),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['allowlist', station] }),
  });

  if (!client) return null;

  return (
    <div className={styles.page}>
      <div className={styles.header}>
        <h1 className={styles.heading}>Federation</h1>
        <p className={styles.subtitle}>Manage ActivityPub connections</p>
      </div>

      <div className={styles.controls}>
        <span className={styles.label}>Station:</span>
        <select
          className={styles.select}
          value={station}
          onChange={e => setSelectedStation(e.target.value)}
        >
          {stations.map(s => (
            <option key={s.username} value={s.username}>{s.username}</option>
          ))}
        </select>
      </div>

      {station && (
        <>
          <div className={styles.tabs}>
            <button
              type="button"
              className={activeTab === 'followers' ? styles.tabActive : styles.tab}
              onClick={() => setActiveTab('followers')}
            >
              Followers
            </button>
            <button
              type="button"
              className={activeTab === 'allowlist' ? styles.tabActive : styles.tab}
              onClick={() => setActiveTab('allowlist')}
            >
              Allowlist
            </button>
          </div>

          {activeTab === 'followers' && (
            <div className={styles.section}>
              <h2 className={styles.sectionTitle}>Followers</h2>
              {followersError && (
                <p className={styles.errorMsg}>{followersError instanceof Error ? followersError.message : 'Failed to load.'}</p>
              )}
              <table className={styles.table}>
                <thead>
                  <tr>
                    <th>Actor URL</th>
                    <th>Inbox URL</th>
                  </tr>
                </thead>
                <tbody>
                  {followers.length === 0 ? (
                    <tr><td colSpan={2} className={styles.emptyRow}>No followers yet.</td></tr>
                  ) : (
                    followers.map(f => (
                      <tr key={f.actor_url}>
                        <td>{f.actor_url}</td>
                        <td>{f.inbox_url}</td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
            </div>
          )}

          {activeTab === 'allowlist' && (
            <div className={styles.section}>
              <h2 className={styles.sectionTitle}>Allowlist</h2>
              {allowlistError && (
                <p className={styles.errorMsg}>{allowlistError instanceof Error ? allowlistError.message : 'Failed to load.'}</p>
              )}
              <table className={styles.table}>
                <thead>
                  <tr>
                    <th>Actor URL</th>
                    <th style={{ width: 80 }}></th>
                  </tr>
                </thead>
                <tbody>
                  {allowlist.length === 0 ? (
                    <tr><td colSpan={2} className={styles.emptyRow}>Allowlist is empty.</td></tr>
                  ) : (
                    allowlist.map(url => (
                      <tr key={url}>
                        <td>{url}</td>
                        <td>
                          <button
                            className={styles.btnRemove}
                            onClick={() => removeAllowMutation.mutate(url)}
                          >
                            Remove
                          </button>
                        </td>
                      </tr>
                    ))
                  )}
                </tbody>
              </table>
              <div className={styles.addRow}>
                <input
                  className={styles.inputField}
                  type="url"
                  value={newAllow}
                  onChange={e => setNewAllow(e.target.value)}
                  placeholder="https://example.social/users/actor"
                />
                <button
                  className={styles.btnAdd}
                  disabled={!newAllow || addAllowMutation.isPending}
                  onClick={() => addAllowMutation.mutate(newAllow)}
                >
                  Add
                </button>
              </div>
              {allowError && <p className={styles.errorMsg}>{allowError}</p>}
            </div>
          )}
        </>
      )}
    </div>
  );
}
