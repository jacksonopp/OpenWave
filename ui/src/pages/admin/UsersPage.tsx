import { useState } from 'react';
import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { useAuth } from '../../context/AuthContext';
import type { UserRecord, InviteRecord } from '../../api/client';
import styles from './UsersPage.module.css';

type StatusFilter = 'all' | 'pending' | 'active' | 'suspended';

function statusBadgeClass(status: string): string {
  if (status === 'pending') return styles.badgePending;
  if (status === 'active') return styles.badgeActive;
  if (status === 'suspended') return styles.badgeSuspended;
  return '';
}

function UsersTab() {
  const { client } = useAuth();
  const queryClient = useQueryClient();
  const [filter, setFilter] = useState<StatusFilter>('all');
  const [roleMsg, setRoleMsg] = useState<Record<number, { type: 'success' | 'error'; text: string }>>({});

  const { data: users = [], error } = useQuery({
    queryKey: ['users', filter],
    queryFn: () => client!.listUsers(filter === 'all' ? undefined : filter),
    enabled: !!client,
  });

  const updateMutation = useMutation({
    mutationFn: ({ id, body }: { id: number; body: { role?: string; status?: string } }) =>
      client!.updateUser(id, body),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['users'] }),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: number) => client!.deleteUser(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['users'] }),
  });

  function handleRoleChange(user: UserRecord, role: string) {
    updateMutation.mutate(
      { id: user.id, body: { role } },
      {
        onSuccess: () =>
          setRoleMsg((m) => ({ ...m, [user.id]: { type: 'success', text: 'Saved' } })),
        onError: (e) =>
          setRoleMsg((m) => ({
            ...m,
            [user.id]: { type: 'error', text: e instanceof Error ? e.message : 'Failed' },
          })),
      }
    );
    setTimeout(() => setRoleMsg((m) => { const n = { ...m }; delete n[user.id]; return n; }), 2000);
  }

  function handleDelete(user: UserRecord) {
    if (!confirm(`Delete user "${user.username}"? This cannot be undone.`)) return;
    deleteMutation.mutate(user.id);
  }

  const FILTERS: StatusFilter[] = ['all', 'pending', 'active', 'suspended'];

  return (
    <>
      <div className={styles.filterBar}>
        {FILTERS.map((f) => (
          <button
            key={f}
            className={`${styles.filterBtn}${filter === f ? ` ${styles.active}` : ''}`}
            onClick={() => setFilter(f)}
          >
            {f.charAt(0).toUpperCase() + f.slice(1)}
          </button>
        ))}
      </div>

      {error && (
        <p className={styles.errorMsg}>
          {error instanceof Error ? error.message : 'Failed to load users.'}
        </p>
      )}

      <div className={styles.section}>
        <table className={styles.table}>
          <thead>
            <tr>
              <th>Username</th>
              <th>Role</th>
              <th>Status</th>
              <th>Created</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {users.length === 0 ? (
              <tr>
                <td colSpan={5} className={styles.emptyRow}>No users found.</td>
              </tr>
            ) : (
              users.map((user) => (
                <tr key={user.id}>
                  <td>{user.username}</td>
                  <td>
                    <div style={{ display: 'flex', alignItems: 'center', gap: 6 }}>
                      <select
                        className={styles.roleSelect}
                        value={user.role}
                        onChange={(e) => handleRoleChange(user, e.target.value)}
                        disabled={updateMutation.isPending}
                      >
                        <option value="user">user</option>
                        <option value="station_owner">station_owner</option>
                        <option value="admin">admin</option>
                        <option value="superadmin">superadmin</option>
                      </select>
                      {roleMsg[user.id] && (
                        <span
                          className={
                            roleMsg[user.id].type === 'success' ? styles.success : styles.error
                          }
                          style={{ padding: 0 }}
                        >
                          {roleMsg[user.id].text}
                        </span>
                      )}
                    </div>
                  </td>
                  <td>
                    <span className={`${styles.badge} ${statusBadgeClass(user.status)}`}>
                      {user.status}
                    </span>
                  </td>
                  <td>{new Date(user.created_at).toLocaleDateString()}</td>
                  <td>
                    <div className={styles.actions}>
                      {user.status === 'pending' && (
                        <button
                          className={styles.actionBtn}
                          disabled={updateMutation.isPending}
                          onClick={() => updateMutation.mutate({ id: user.id, body: { status: 'active' } })}
                        >
                          Approve
                        </button>
                      )}
                      {user.status === 'active' && (
                        <button
                          className={styles.actionBtn}
                          disabled={updateMutation.isPending}
                          onClick={() => updateMutation.mutate({ id: user.id, body: { status: 'suspended' } })}
                        >
                          Suspend
                        </button>
                      )}
                      {user.status === 'suspended' && (
                        <button
                          className={styles.actionBtn}
                          disabled={updateMutation.isPending}
                          onClick={() => updateMutation.mutate({ id: user.id, body: { status: 'active' } })}
                        >
                          Activate
                        </button>
                      )}
                      <button
                        className={styles.dangerBtn}
                        disabled={deleteMutation.isPending}
                        onClick={() => handleDelete(user)}
                      >
                        Delete
                      </button>
                    </div>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </>
  );
}

function InviteKeysTab() {
  const { client } = useAuth();
  const queryClient = useQueryClient();
  const [role, setRole] = useState('user');
  const [maxUses, setMaxUses] = useState(0);
  const [expiresInDays, setExpiresInDays] = useState(0);
  const [createError, setCreateError] = useState('');
  const [copied, setCopied] = useState<string | null>(null);

  const { data: invites = [], error } = useQuery({
    queryKey: ['invites'],
    queryFn: () => client!.listInvites(),
    enabled: !!client,
  });

  const revokeMutation = useMutation({
    mutationFn: (code: string) => client!.revokeInvite(code),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['invites'] }),
  });

  const createMutation = useMutation({
    mutationFn: () =>
      client!.createInvite({
        role,
        max_uses: maxUses,
        expires_in_days: expiresInDays > 0 ? expiresInDays : undefined,
      }),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['invites'] });
      setCreateError('');
    },
    onError: (e) => setCreateError(e instanceof Error ? e.message : 'Failed to create invite'),
  });

  function handleCopy(code: string) {
    navigator.clipboard.writeText(code).then(() => {
      setCopied(code);
      setTimeout(() => setCopied(null), 1500);
    });
  }

  function formatExpiry(invite: InviteRecord): string {
    if (!invite.expires_at) return '—';
    return new Date(invite.expires_at).toLocaleDateString();
  }

  return (
    <>
      {error && (
        <p className={styles.errorMsg}>
          {error instanceof Error ? error.message : 'Failed to load invites.'}
        </p>
      )}

      <div className={styles.section}>
        <table className={styles.table}>
          <thead>
            <tr>
              <th>Code</th>
              <th>Role</th>
              <th>Uses</th>
              <th>Max Uses</th>
              <th>Expires</th>
              <th>Revoked</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {invites.length === 0 ? (
              <tr>
                <td colSpan={7} className={styles.emptyRow}>No invite keys found.</td>
              </tr>
            ) : (
              invites.map((invite) => (
                <tr key={invite.id}>
                  <td>
                    <div className={styles.codeCell}>
                      <span className={styles.code}>{invite.code}</span>
                      <button
                        className={styles.copyBtn}
                        onClick={() => handleCopy(invite.code)}
                        title="Copy code"
                      >
                        {copied === invite.code ? '✓' : 'Copy'}
                      </button>
                    </div>
                  </td>
                  <td>{invite.role}</td>
                  <td>{invite.uses}</td>
                  <td>{invite.max_uses === 0 ? '∞' : invite.max_uses}</td>
                  <td>{formatExpiry(invite)}</td>
                  <td>{invite.revoked ? 'Yes' : 'No'}</td>
                  <td>
                    {!invite.revoked && (
                      <button
                        className={styles.dangerBtn}
                        disabled={revokeMutation.isPending}
                        onClick={() => revokeMutation.mutate(invite.code)}
                      >
                        Revoke
                      </button>
                    )}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>

        <div className={styles.createForm}>
          <div className={styles.formGroup}>
            <label className={styles.formLabel}>Role</label>
            <select
              className={styles.formSelect}
              value={role}
              onChange={(e) => setRole(e.target.value)}
            >
              <option value="user">user</option>
              <option value="station_owner">station_owner</option>
              <option value="admin">admin</option>
              <option value="superadmin">superadmin</option>
            </select>
          </div>
          <div className={styles.formGroup}>
            <label className={styles.formLabel}>Max Uses (0 = ∞)</label>
            <input
              className={styles.formInput}
              type="number"
              min={0}
              value={maxUses}
              onChange={(e) => setMaxUses(Number(e.target.value))}
            />
          </div>
          <div className={styles.formGroup}>
            <label className={styles.formLabel}>Expires in Days (0 = never)</label>
            <input
              className={styles.formInput}
              type="number"
              min={0}
              value={expiresInDays}
              onChange={(e) => setExpiresInDays(Number(e.target.value))}
            />
          </div>
          <button
            className={styles.createBtn}
            disabled={createMutation.isPending}
            onClick={() => createMutation.mutate()}
          >
            {createMutation.isPending ? 'Creating…' : 'Create Invite'}
          </button>
          {createError && <span className={styles.error}>{createError}</span>}
          {createMutation.isSuccess && <span className={styles.success}>Created!</span>}
        </div>
      </div>
    </>
  );
}

type Tab = 'users' | 'invites';

export default function UsersPage() {
  const { client } = useAuth();
  const [tab, setTab] = useState<Tab>('users');

  if (!client) return null;

  return (
    <div className={styles.page}>
      <div className={styles.header}>
        <h1 className={styles.heading}>Users</h1>
        <p className={styles.subtitle}>Manage user accounts and invite keys</p>
      </div>

      <div className={styles.tabs}>
        <button
          className={`${styles.tab}${tab === 'users' ? ` ${styles.active}` : ''}`}
          onClick={() => setTab('users')}
        >
          Users
        </button>
        <button
          className={`${styles.tab}${tab === 'invites' ? ` ${styles.active}` : ''}`}
          onClick={() => setTab('invites')}
        >
          Invite Keys
        </button>
      </div>

      {tab === 'users' ? <UsersTab /> : <InviteKeysTab />}
    </div>
  );
}
