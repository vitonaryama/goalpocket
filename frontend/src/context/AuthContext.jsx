import { createContext, useContext, useEffect, useState, useCallback } from 'react';
import { authApi } from '../api';
import { clearStoredToken, getStoredToken, setStoredToken } from '../api/client';
import { useToast } from './ToastContext';

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const toast = useToast();
  const [user, setUser] = useState(null);
  const [token, setToken] = useState(() => getStoredToken());
  const [loading, setLoading] = useState(Boolean(getStoredToken()));

  const logout = useCallback(async () => {
    try {
      if (getStoredToken()) {
        await authApi.logout();
      }
    } catch {
      // Logout sisi klien tetap berjalan meskipun request gagal
    } finally {
      clearStoredToken();
      setToken(null);
      setUser(null);
    }
  }, []);

  const refreshUser = useCallback(async () => {
    const res = await authApi.me();
    setUser(res.data?.data || null);
    return res.data?.data;
  }, []);

  useEffect(() => {
    if (!token) {
      setLoading(false);
      return;
    }

    authApi
      .me()
      .then((res) => setUser(res.data?.data || null))
      .catch(() => {
        clearStoredToken();
        setToken(null);
        setUser(null);
      })
      .finally(() => setLoading(false));
  }, [token]);

  useEffect(() => {
    const handler = () => {
      clearStoredToken();
      setToken(null);
      setUser(null);
      toast.error('Sesi kamu telah berakhir. Silakan login kembali.');
    };
    window.addEventListener('gp:unauthorized', handler);
    return () => window.removeEventListener('gp:unauthorized', handler);
  }, [toast]);

  const login = async (email, password) => {
    const res = await authApi.login({ email, password });
    const data = res.data?.data;
    setStoredToken(data.token);
    setToken(data.token);
    setUser(data.user);
    return data.user;
  };

  const register = async (name, email, password, password_confirmation) => {
    const res = await authApi.register({
      name,
      email,
      password,
      password_confirmation,
    });
    const data = res.data?.data;
    setStoredToken(data.token);
    setToken(data.token);
    setUser(data.user);
    return data.user;
  };

  return (
    <AuthContext.Provider
      value={{
        user,
        token,
        loading,
        isAuthenticated: Boolean(token && user),
        login,
        register,
        logout,
        refreshUser,
        setUser,
      }}
    >
      {children}
    </AuthContext.Provider>
  );
}

export function useAuth() {
  const ctx = useContext(AuthContext);
  if (!ctx) throw new Error('useAuth harus digunakan di dalam AuthProvider');
  return ctx;
}
