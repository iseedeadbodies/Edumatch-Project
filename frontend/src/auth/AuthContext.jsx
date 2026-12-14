import { createContext, useCallback, useContext, useEffect, useState } from 'react';
import api from '../api/axios';

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [token, setToken] = useState(() => localStorage.getItem('token'));
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(Boolean(token));
  const [serverOutdated, setServerOutdated] = useState(false);

  // Проверяем, что на сервере новая версия API: старая отвечает 404 на /skills.
  useEffect(() => {
    const base = import.meta.env.VITE_API_URL || '/api/v1';
    fetch(`${base}/skills`).then((r) => setServerOutdated(r.status === 404)).catch(() => {});
  }, []);

  const refreshUser = useCallback(async () => {
    if (!localStorage.getItem('token')) return;
    try {
      const res = await api.get('/users/me');
      setUser(res.data);
    } catch {
      setUser(null);
    }
  }, []);

  useEffect(() => {
    if (!token) return undefined;
    let cancelled = false;
    api.get('/users/me')
      .then((res) => {
        if (cancelled) return;
        if (!res.data?.role) { // токен от старой версии сайта
          localStorage.removeItem('token');
          setToken(null);
          setUser(null);
          return;
        }
        setUser(res.data);
      })
      .catch(() => {
        if (cancelled) return;
        localStorage.removeItem('token');
        setToken(null);
        setUser(null);
      })
      .finally(() => { if (!cancelled) setLoading(false); });
    return () => { cancelled = true; };
  }, [token]);

  const login = (data) => {
    localStorage.setItem('token', data.token);
    setUser(data.user);
    setToken(data.token);
  };

  const logout = () => {
    localStorage.removeItem('token');
    setToken(null);
    setUser(null);
  };

  return (
    <AuthContext.Provider value={{ token, user, loading, login, logout, refreshUser, serverOutdated }}>
      {children}
    </AuthContext.Provider>
  );
}

// eslint-disable-next-line react-refresh/only-export-components
export const useAuth = () => useContext(AuthContext);
