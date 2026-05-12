import { useQuery, useQueryClient, useMutation } from '@tanstack/react-query';
import { useAuth } from '../../context/AuthContext';
import styles from './RegistrationsPage.module.css';

function statusBadgeClass(status: string): string {
  if (status === 'pending') return styles.badgePending;
  if (status === 'approved') return styles.badgeApproved;
  if (status === 'rejected') return styles.badgeRejected;
  return '';
}

export default function RegistrationsPage() {
  const { client } = useAuth();
  const queryClient = useQueryClient();

  const { data: registrations = [], error } = useQuery({
    queryKey: ['registrations'],
    queryFn: () => client!.listRegistrations('all'),
    enabled: !!client,
  });

  const approveMutation = useMutation({
    mutationFn: (id: number) => client!.approveRegistration(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['registrations'] }),
  });

  const rejectMutation = useMutation({
    mutationFn: (id: number) => client!.rejectRegistration(id),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['registrations'] }),
  });

  if (!client) return null;

  return (
    <div className={styles.page}>
      <div className={styles.header}>
        <h1 className={styles.heading}>Registrations</h1>
        <p className={styles.subtitle}>Review and approve station registration requests</p>
      </div>

      {error && (
        <p className={styles.errorMsg}>{error instanceof Error ? error.message : 'Failed to load registrations.'}</p>
      )}

      <div className={styles.section}>
        <table className={styles.table}>
          <thead>
            <tr>
              <th>Username</th>
              <th>Display Name</th>
              <th>Status</th>
              <th>Created At</th>
              <th>Actions</th>
            </tr>
          </thead>
          <tbody>
            {registrations.length === 0 ? (
              <tr><td colSpan={5} className={styles.emptyRow}>No registrations found.</td></tr>
            ) : (
              registrations.map(reg => (
                <tr key={reg.id}>
                  <td>{reg.username}</td>
                  <td>{reg.display_name || '—'}</td>
                  <td>
                    <span className={`${styles.badge} ${statusBadgeClass(reg.status)}`}>
                      {reg.status}
                    </span>
                  </td>
                  <td>{new Date(reg.created_at).toLocaleString()}</td>
                  <td>
                    {reg.status === 'pending' && (
                      <div className={styles.actions}>
                        <button
                          className={styles.btnApprove}
                          disabled={approveMutation.isPending}
                          onClick={() => approveMutation.mutate(reg.id)}
                        >
                          Approve
                        </button>
                        <button
                          className={styles.btnReject}
                          disabled={rejectMutation.isPending}
                          onClick={() => rejectMutation.mutate(reg.id)}
                        >
                          Reject
                        </button>
                      </div>
                    )}
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  );
}
