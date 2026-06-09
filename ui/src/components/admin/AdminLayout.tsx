import { useEffect, useState } from 'react';
import { Outlet, useNavigate } from '@tanstack/react-router';
import TopBar from './TopBar';
import Sidebar from './Sidebar';
import styles from './AdminLayout.module.css';
import { useAuth } from '../../context/AuthContext';

export default function AdminLayout() {
  const navigate = useNavigate();
  const { token, isLegacy } = useAuth();
  const [bannerDismissed, setBannerDismissed] = useState(false);

  useEffect(() => {
    if (!token) {
      navigate({ to: '/login' });
    }
  }, [token, navigate]);

  if (!token) {
    return null;
  }

  return (
    <div className={styles.root}>
      <TopBar />
      {isLegacy && !bannerDismissed && (
        <div className={styles.deprecationBanner} role="alert">
          <span>
            ⚠ You are authenticated with a legacy admin key. This method is deprecated — please
            create a superadmin account and use password-based login.
          </span>
          <button
            className={styles.dismissButton}
            onClick={() => setBannerDismissed(true)}
            aria-label="Dismiss warning"
          >
            ✕
          </button>
        </div>
      )}
      <div className={styles.body}>
        <Sidebar />
        <main className={styles.main}>
          <Outlet />
        </main>
      </div>
    </div>
  );
}
