import { useState, useEffect, useCallback } from 'react';
import { auth } from '../services/api';
import type { User } from '../types';

export function useAuth() {
  const [user, setUser] = useState<User | null>(null);
  const [loading, setLoading] = useState(true);

  const checkAuth = useCallback(async () => {
    try {
      // Check for token in URL (from OAuth callback)
      const params = new URLSearchParams(window.location.search);
      const token = params.get('token');
      if (token) {
        localStorage.setItem('token', token);
        window.history.replaceState({}, '', window.location.pathname);
      }

      if (!localStorage.getItem('token')) {
        setLoading(false);
        return;
      }

      const userData = await auth.me();
      setUser(userData);
    } catch {
      localStorage.removeItem('token');
    } finally {
      setLoading(false);
    }
  }, []);

  useEffect(() => {
    checkAuth();
  }, [checkAuth]);

  const logout = async () => {
    try {
      await auth.logout();
    } finally {
      localStorage.removeItem('token');
      setUser(null);
    }
  };

  return { user, loading, logout, checkAuth };
}
