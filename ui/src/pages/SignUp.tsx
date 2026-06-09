import { useState } from 'react';
import { useNavigate, Link } from '@tanstack/react-router';
import styles from './SignUp.module.css';

export default function SignUp() {
  const navigate = useNavigate();

  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [inviteCode, setInviteCode] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [pending, setPending] = useState(false);
  const [success, setSuccess] = useState(false);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError('');

    if (password !== confirmPassword) {
      setError('Passwords do not match.');
      return;
    }

    setLoading(true);
    try {
      const body: Record<string, string> = { username, password };
      if (inviteCode.trim()) {
        body.invite_code = inviteCode.trim();
      }

      const res = await fetch('/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body),
      });

      if (res.status === 201) {
        setSuccess(true);
        setTimeout(() => navigate({ to: '/login' }), 1500);
        return;
      }

      if (res.status === 202) {
        setPending(true);
        return;
      }

      const data = await res.json().catch(() => ({}));
      setError(data.error ?? data.message ?? `Unexpected error (${res.status}).`);
    } catch {
      setError('Network error. Please try again.');
    } finally {
      setLoading(false);
    }
  }

  if (success) {
    return (
      <div className={styles.page}>
        <div className={styles.brand}>
          <div className={styles.brandIcon}>
            <img src="/logomark.svg" alt="OpenWaves" className={styles.brandLogo} />
          </div>
          <h1 className={styles.brandName}>OpenWaves</h1>
          <p className={styles.brandSubtitle}>Admin Panel</p>
        </div>
        <div className={styles.card}>
          <p className={styles.note}>Account created! Redirecting to login…</p>
        </div>
      </div>
    );
  }

  if (pending) {
    return (
      <div className={styles.page}>
        <div className={styles.brand}>
          <div className={styles.brandIcon}>
            <img src="/logomark.svg" alt="OpenWaves" className={styles.brandLogo} />
          </div>
          <h1 className={styles.brandName}>OpenWaves</h1>
          <p className={styles.brandSubtitle}>Admin Panel</p>
        </div>
        <div className={styles.card}>
          <div className={styles.cardHeader}>
            <h2 className={styles.cardTitle}>Pending approval</h2>
          </div>
          <p className={styles.note}>Your account is pending admin approval.</p>
          <Link to="/login" className={styles.backLink}>← Back to login</Link>
        </div>
      </div>
    );
  }

  return (
    <div className={styles.page}>
      <div className={styles.brand}>
        <div className={styles.brandIcon}>
          <img src="/logomark.svg" alt="OpenWaves" className={styles.brandLogo} />
        </div>
        <h1 className={styles.brandName}>OpenWaves</h1>
        <p className={styles.brandSubtitle}>Admin Panel</p>
      </div>

      <div className={styles.card}>
        <div className={styles.cardHeader}>
          <h2 className={styles.cardTitle}>Create Account</h2>
          <p className={styles.cardSubtitle}>Sign up for an account on this OpenWaves instance.</p>
        </div>

        <form onSubmit={handleSubmit} className={styles.form}>
          <input
            type="text"
            value={username}
            onChange={e => setUsername(e.target.value)}
            placeholder="Username"
            className={styles.input}
            autoComplete="username"
            required
          />
          <input
            type="password"
            value={password}
            onChange={e => setPassword(e.target.value)}
            placeholder="Password"
            className={styles.input}
            autoComplete="new-password"
            required
          />
          <input
            type="password"
            value={confirmPassword}
            onChange={e => setConfirmPassword(e.target.value)}
            placeholder="Confirm Password"
            className={styles.input}
            autoComplete="new-password"
            required
          />
          <input
            type="text"
            value={inviteCode}
            onChange={e => setInviteCode(e.target.value)}
            placeholder="Invite code (if required)"
            className={styles.input}
            autoComplete="off"
          />
          {error && <p className={styles.error}>{error}</p>}
          <button
            type="submit"
            disabled={loading || !username || !password || !confirmPassword}
            className={styles.button}
          >
            {loading ? 'Creating account…' : 'Create account'}
          </button>
        </form>
      </div>

      <Link to="/login" className={styles.backLink}>Already have an account? Sign in →</Link>
    </div>
  );
}
