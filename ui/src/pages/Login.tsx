import { useState } from 'react';
import { useNavigate } from '@tanstack/react-router';
import { useAuth } from '../context/AuthContext';
import styles from './Login.module.css';

type Tab = 'jwt' | 'legacy';

export default function Login() {
  const { login } = useAuth();
  const navigate = useNavigate();
  const [tab, setTab] = useState<Tab>('jwt');

  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');
  const [key, setKey] = useState('');
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleJwtSubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError('');
    try {
      await login(username, password);
      navigate({ to: '/admin/streams' });
    } catch {
      setError('Invalid username or password.');
    } finally {
      setLoading(false);
    }
  }

  async function handleKeySubmit(e: React.FormEvent) {
    e.preventDefault();
    setLoading(true);
    setError('');
    try {
      await login(key);
      navigate({ to: '/admin/streams' });
    } catch {
      setError('Invalid admin key or server unreachable.');
    } finally {
      setLoading(false);
    }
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
          <h2 className={styles.cardTitle}>Sign in</h2>
          <p className={styles.cardSubtitle}>Sign in to continue</p>
        </div>

        <div className={styles.tabs}>
          <button
            type="button"
            className={tab === 'jwt' ? styles.tabActive : styles.tab}
            onClick={() => { setTab('jwt'); setError(''); }}
          >
            Username / Password
          </button>
          <button
            type="button"
            className={tab === 'legacy' ? styles.tabActive : styles.tab}
            onClick={() => { setTab('legacy'); setError(''); }}
          >
            Admin Key
          </button>
        </div>

        {tab === 'jwt' ? (
          <form onSubmit={handleJwtSubmit} className={styles.form}>
            <input
              type="text"
              value={username}
              onChange={e => setUsername(e.target.value)}
              placeholder="Username"
              className={styles.input}
              autoComplete="username"
            />
            <input
              type="password"
              value={password}
              onChange={e => setPassword(e.target.value)}
              placeholder="Password"
              className={styles.input}
              autoComplete="current-password"
            />
            {error && <p className={styles.error}>{error}</p>}
            <button type="submit" disabled={loading || !username || !password} className={styles.button}>
              {loading ? 'Signing in…' : 'Sign in'}
            </button>
          </form>
        ) : (
          <form onSubmit={handleKeySubmit} className={styles.form}>
            <input
              type="password"
              value={key}
              onChange={e => setKey(e.target.value)}
              placeholder="Admin key"
              className={styles.input}
            />
            {error && <p className={styles.error}>{error}</p>}
            <button type="submit" disabled={loading || !key} className={styles.button}>
              {loading ? 'Checking…' : 'Sign in with key'}
            </button>
            <p className={styles.note}>
              Legacy admin key auth. Prefer username/password when available.
            </p>
          </form>
        )}
      </div>
      <a href="/" className={styles.backLink}>← Back to client</a>
      <a href="/signup" className={styles.backLink}>Don't have an account? Create one →</a>
    </div>
  );
}
