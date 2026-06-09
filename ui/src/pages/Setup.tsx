import { useState, useEffect } from 'react';
import { useNavigate, Link } from '@tanstack/react-router';
import styles from './Setup.module.css';

export default function Setup() {
  const navigate = useNavigate();

  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [confirmPassword, setConfirmPassword] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);
  const [alreadyDone, setAlreadyDone] = useState(false);

  useEffect(() => {
    fetch('/setup/status')
      .then(res => res.json())
      .then(data => {
        if (data.needs_setup === false) {
          navigate({ to: '/login' });
        }
      })
      .catch(() => {});
  }, [navigate]);

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault();
    setError('');

    if (password !== confirmPassword) {
      setError('Passwords do not match.');
      return;
    }

    setLoading(true);
    try {
      const res = await fetch('/setup/complete', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username, password }),
      });

      if (res.status === 201) {
        navigate({ to: '/login' });
        return;
      }

      if (res.status === 410) {
        setAlreadyDone(true);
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

  if (alreadyDone) {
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
            <h2 className={styles.cardTitle}>Setup complete</h2>
          </div>
          <p className={styles.note}>
            Setup is already complete. Please log in.
          </p>
          <Link to="/login" className={styles.button} style={{ textAlign: 'center', textDecoration: 'none', display: 'block' }}>
            Go to login
          </Link>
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
          <h2 className={styles.cardTitle}>Welcome to OpenWaves</h2>
          <p className={styles.cardSubtitle}>Set up your first admin account to get started.</p>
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
          {error && <p className={styles.error}>{error}</p>}
          <button
            type="submit"
            disabled={loading || !username || !password || !confirmPassword}
            className={styles.button}
          >
            {loading ? 'Setting up…' : 'Create admin account'}
          </button>
        </form>
      </div>
    </div>
  );
}
