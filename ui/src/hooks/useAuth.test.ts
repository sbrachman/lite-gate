import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { renderHook, waitFor, act } from '@testing-library/react';
import { useAuth } from './useAuth';
import { auth } from '../services/api';

// Mock the auth API
vi.mock('../services/api', () => ({
  auth: {
    me: vi.fn(),
    logout: vi.fn(),
  },
}));

describe('useAuth', () => {
  const mockUser = {
    id: '1',
    email: 'test@example.com',
    name: 'Test User',
    avatarUrl: '',
    createdAt: '2024-01-01',
    updatedAt: '2024-01-01',
  };

  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
    // Reset URL
    window.history.replaceState({}, '', '/');
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  it('should start with loading true and resolve to no user when no token', async () => {
    // No token in localStorage, so it should quickly resolve to loading=false, user=null
    const { result } = renderHook(() => useAuth());

    // Eventually loading becomes false
    await waitFor(() => {
      expect(result.current.loading).toBe(false);
    });
    expect(result.current.user).toBe(null);
  });

  it('should set user when token exists and auth.me succeeds', async () => {
    localStorage.setItem('token', 'valid-token');
    vi.mocked(auth.me).mockResolvedValue(mockUser);

    const { result } = renderHook(() => useAuth());

    await waitFor(() => {
      expect(result.current.loading).toBe(false);
    });

    expect(result.current.user).toEqual(mockUser);
    expect(auth.me).toHaveBeenCalled();
  });

  it('should clear token and set no user when auth.me fails', async () => {
    localStorage.setItem('token', 'invalid-token');
    vi.mocked(auth.me).mockRejectedValue(new Error('Unauthorized'));

    const { result } = renderHook(() => useAuth());

    await waitFor(() => {
      expect(result.current.loading).toBe(false);
    });

    expect(result.current.user).toBe(null);
    expect(localStorage.getItem('token')).toBe(null);
  });

  it('should set loading false without calling auth.me when no token exists', async () => {
    const { result } = renderHook(() => useAuth());

    await waitFor(() => {
      expect(result.current.loading).toBe(false);
    });

    expect(result.current.user).toBe(null);
    expect(auth.me).not.toHaveBeenCalled();
  });

  it('should extract token from URL (OAuth callback)', async () => {
    // Set token in URL
    window.history.pushState({}, '', '/?token=oauth-token');
    vi.mocked(auth.me).mockResolvedValue(mockUser);

    const { result } = renderHook(() => useAuth());

    await waitFor(() => {
      expect(result.current.loading).toBe(false);
    });

    expect(localStorage.getItem('token')).toBe('oauth-token');
    expect(result.current.user).toEqual(mockUser);
    // URL should be cleaned
    expect(window.location.search).toBe('');
  });

  it('should handle logout successfully', async () => {
    localStorage.setItem('token', 'valid-token');
    vi.mocked(auth.me).mockResolvedValue(mockUser);
    vi.mocked(auth.logout).mockResolvedValue(undefined);

    const { result } = renderHook(() => useAuth());

    await waitFor(() => {
      expect(result.current.user).toEqual(mockUser);
    });

    await act(async () => {
      await result.current.logout();
    });

    expect(result.current.user).toBe(null);
    expect(localStorage.getItem('token')).toBe(null);
    expect(auth.logout).toHaveBeenCalled();
  });

  it('should clear user even when logout API call fails', async () => {
    localStorage.setItem('token', 'valid-token');
    vi.mocked(auth.me).mockResolvedValue(mockUser);
    // Use mockImplementation to properly reject
    vi.mocked(auth.logout).mockImplementation(() => Promise.reject(new Error('Network error')));

    const { result } = renderHook(() => useAuth());

    await waitFor(() => {
      expect(result.current.user).toEqual(mockUser);
    });

    // The logout function uses try/finally, so error propagates but cleanup still happens
    await act(async () => {
      try {
        await result.current.logout();
      } catch {
        // Expected error - we're testing that cleanup still happens
      }
    });

    expect(result.current.user).toBe(null);
    expect(localStorage.getItem('token')).toBe(null);
  });

  it('should provide checkAuth function to re-check authentication', async () => {
    vi.mocked(auth.me).mockResolvedValueOnce(mockUser);

    const { result } = renderHook(() => useAuth());

    // Wait for initial check (no token, so no user)
    await waitFor(() => {
      expect(result.current.loading).toBe(false);
    });
    expect(result.current.user).toBe(null);

    // Now set token and call checkAuth
    localStorage.setItem('token', 'new-token');

    await act(async () => {
      await result.current.checkAuth();
    });

    expect(result.current.user).toEqual(mockUser);
  });
});
