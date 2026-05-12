import { useEffect } from 'react';
import { Outlet, useNavigate } from '@tanstack/react-router';
import TopBar from './TopBar';
import Sidebar from './Sidebar';
import styles from './AdminLayout.module.css';

export default function AdminLayout() {
  const navigate = useNavigate();

  useEffect(() => {
    if (!localStorage.getItem('adminKey')) {
      navigate({ to: '/login' });
    }
  }, [navigate]);

  if (!localStorage.getItem('adminKey')) {
    return null;
  }

  return (
    <div className={styles.root}>
      <TopBar />
      <div className={styles.body}>
        <Sidebar />
        <main className={styles.main}>
          <Outlet />
        </main>
      </div>
    </div>
  );
}
