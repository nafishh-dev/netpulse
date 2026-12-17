import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react';
import { api } from '../lib/api.js';

const AuthContext = createContext(null);

export function AuthProvider({ children }) {
  const [user, setUser] = useState(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    let active = true;
    const token = sessionStorage.getItem('netpulse_token');

    if (!token) {
      setLoading(false);
      return () => {
        active = false;
      };
    }

    api('/auth/me')
      .then((currentUser) => {
        if (active) setUser(currentUser);
      })
      .catch(() => {
        if (active) setUser(null);
      })
      .finally(() => {
        if (active) setLoading(false);
      });

    return () => {
      active = false;
    };
  }, []);

  const login = useCallback(async (email, password) => {
    const result = await api('/auth/login', {
      auth: false,
      method: 'POST',
      body: JSON.stringify({ email, password }),
    });
    if (!result?.token || !result?.user) {
      throw new Error('The login response did not contain a valid session.');
    }
    sessionStorage.setItem('netpulse_token', result.token);
    setUser(result.user);
    return result.user;
  }, []);

  const register = useCallback(async (name, email, password) => {
    return api('/auth/register', {
      auth: false,
      method: 'POST',
      body: JSON.stringify({ name, email, password }),
    });
  }, []);

  const logout = useCallback(() => {
    sessionStorage.removeItem('netpulse_token');
    setUser(null);
    window.location.hash = '#/login';
  }, []);

  const value = useMemo(
    () => ({ user, loading, login, register, logout }),
    [user, loading, login, register, logout],
  );

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>;
}

export function useAuth() {
  const context = useContext(AuthContext);
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider.');
  }
  return context;
}
