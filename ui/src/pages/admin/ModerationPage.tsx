import { useState } from 'react';
import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { useAuth } from '../../context/AuthContext';
import styles from './ModerationPage.module.css';

export default function ModerationPage() {
  const { client } = useAuth();
  const queryClient = useQueryClient();
  const [selectedStation, setSelectedStation] = useState('');
  const [newBlock, setNewBlock] = useState('');
  const [blockError, setBlockError] = useState('');

  const { data: stations = [] } = useQuery({
    queryKey: ['stations'],
    queryFn: () => client!.listStations(),
    enabled: !!client,
  });

  const station = selectedStation || stations[0]?.username || '';

  const { data: blocked = [], error: blockedError } = useQuery({
    queryKey: ['blocked', station],
    queryFn: () => client!.listBlocked(station),
    enabled: !!client && !!station,
  });

  const addBlockMutation = useMutation({
    mutationFn: (url: string) => client!.addBlock(station, url),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['blocked', station] });
      setNewBlock('');
      setBlockError('');
    },
    onError: (e) => setBlockError(e instanceof Error ? e.message : 'Failed to add block'),
  });

  const removeBlockMutation = useMutation({
    mutationFn: (url: string) => client!.removeBlock(station, url),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['blocked', station] }),
  });

  if (!client) return null;

  return (
    <div className={styles.page}>
      <div className={styles.header}>
        <h1 className={styles.heading}>Moderation</h1>
        <p className={styles.subtitle}>Manage blocked actors per station</p>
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
        <div className={styles.section}>
          <h2 className={styles.sectionTitle}>Block List</h2>
          {blockedError && (
            <p className={styles.errorMsg}>{blockedError instanceof Error ? blockedError.message : 'Failed to load.'}</p>
          )}
          <table className={styles.table}>
            <thead>
              <tr>
                <th>Actor URL</th>
                <th style={{ width: 80 }}></th>
              </tr>
            </thead>
            <tbody>
              {blocked.length === 0 ? (
                <tr><td colSpan={2} className={styles.emptyRow}>No blocked actors.</td></tr>
              ) : (
                blocked.map(url => (
                  <tr key={url}>
                    <td>{url}</td>
                    <td>
                      <button
                        className={styles.btnRemove}
                        onClick={() => removeBlockMutation.mutate(url)}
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
              value={newBlock}
              onChange={e => setNewBlock(e.target.value)}
              placeholder="https://example.social/users/actor"
            />
            <button
              className={styles.btnAdd}
              disabled={!newBlock || addBlockMutation.isPending}
              onClick={() => addBlockMutation.mutate(newBlock)}
            >
              Block
            </button>
          </div>
          {blockError && <p className={styles.errorMsg}>{blockError}</p>}
        </div>
      )}
    </div>
  );
}
