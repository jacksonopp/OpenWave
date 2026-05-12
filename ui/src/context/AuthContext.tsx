import { createContext, useContext, useState, useEffect, useRef, type ReactNode } from 'react';
import { AdminClient } from '../api/client';

interface AuthContextValue {
  token: string;
  username: string | null;
  isLegacy: boolean;
  client: AdminClient | null;
  login: (usernameOrKey: string, password?: string) => Promise<void>;
  logout: () => Promise<void>;
  refreshToken: () => Promise<void>;
}

const AuthContext = createContext<AuthContextValue>({
  token: '', username: null, isLegacy: false, client: null,
  login: async () => {}, logout: async () => {}, refreshToken: async () => {},
});

function getInitialState(): { token: string; username: string | null; isLegacy: boolean } {
  const jwt = localStorage.getItem('jwtToken');
  if (jwt) {
    return { token: jwt, username: localStorage.getItem('jwtUsername'), isLegacy: false };
  }
  const key = localStorage.getItem('adminKey');
  if (key) {
    return { token: key, username: null, isLegacy: true };
  }
  return { token: '', username: null, isLegacy: false };
}

export function AuthProvider({ children }: { children: ReactNode }) {
  const [state, setState] = useState(getInitialState);
  const refreshTimerRef = useRef<ReturnType<typeof setTimeout> | null>(null);

  const client = state.token ? new AdminClient(state.token) : null;

  function scheduleRefresh(expiresInMs: number) {
    if (refreshTimerRef.current) clearTimeout(refreshTimerRef.current);
    const delay = Math.max(expiresInMs - 60_000, 10_000);
    refreshTimerRef.current = setTimeout(() => {
      refreshToken().catch(() => {});
    }, delay);
  }

  useEffect(() => {
    return () => {
      if (refreshTimerRef.current) clearTimeout(refreshTimerRef.current);
    };
  }, []);

  async function login(usernameOrKey: string, password?: string) {
    if (password !== undefined) {
      const r = await fetch('/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username: usernameOrKey, password }),
      });
      if (!r.ok) throw new Error(await r.text());
      const data = await r.json();
      localStorage.setItem('jwtToken', data.access_token);
      localStorage.setItem('refreshToken', data.refresh_token);
      localStorage.setItem('jwtUsername', usernameOrKey);
      setState({ token: data.access_token, username: usernameOrKey, isLegacy: false });
      if (data.expires_at) {
        const expiresInMs = new Date(data.expires_at).getTime() - Date.now();
        scheduleRefresh(expiresInMs);
      } else {
        scheduleRefresh(15 * 60 * 1000);
      }
    } else {
      const tempClient = new AdminClient(usernameOrKey);
      await tempClient.listStations();
      localStorage.setItem('adminKey', usernameOrKey);
      setState({ token: usernameOrKey, username: null, isLegacy: true });
    }
  }

  async function logout() {
    if (!state.isLegacy) {
      const rt = localStorage.getItem('refreshToken');
      if (rt) {
        fetch('/auth/logout', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ refresh_token: rt }),
        }).catch(() => {});
      }
      localStorage.removeItem('jwtToken');
      localStorage.removeItem('refreshToken');
      localStorage.removeItem('jwtUsername');
    } else {
      localStorage.removeItem('adminKey');
    }
    if (refreshTimerRef.current) clearTimeout(refreshTimerRef.current);
    setState({ token: '', username: null, isLegacy: false });
  }

  async function refreshToken() {
    const rt = localStorage.getItem('refreshToken');
    if (!rt) throw new Error('No refresh token');
    const r = await fetch('/auth/refresh', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ refresh_token: rt }),
    });
    if (!r.ok) throw new Error(await r.text());
    const data = await r.json();
    localStorage.setItem('jwtToken', data.access_token);
    if (data.refresh_token) localStorage.setItem('refreshToken', data.refresh_token);
    client?.setToken(data.access_token);
    setState(prev => ({ ...prev, token: data.access_token }));
    if (data.expires_at) {
      const expiresInMs = new Date(data.expires_at).getTime() - Date.now();
      scheduleRefresh(expiresInMs);
    } else {
      scheduleRefresh(15 * 60 * 1000);
    }
  }

  return (
    <AuthContext.Provider value={{ ...state, client, login, logout, refreshToken }}>
      {children}
    </AuthContext.Provider>
  );
}

export const useAuth = () => useContext(AuthContext);
