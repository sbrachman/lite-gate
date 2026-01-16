import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { auth, projects, flags, webhooks, scheduledChanges } from './api';

// Mock fetch
const mockFetch = vi.fn();
vi.stubGlobal('fetch', mockFetch);

describe('API Service', () => {
  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
  });

  afterEach(() => {
    vi.restoreAllMocks();
  });

  describe('request function behavior', () => {
    it('should include authorization header when token exists', async () => {
      localStorage.setItem('token', 'test-token');
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ id: '1', email: 'test@example.com' }),
      });

      await auth.me();

      expect(mockFetch).toHaveBeenCalledWith('/auth/me', {
        headers: {
          'Content-Type': 'application/json',
          Authorization: 'Bearer test-token',
        },
      });
    });

    it('should not include authorization header when no token', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ id: '1', email: 'test@example.com' }),
      });

      await auth.me();

      expect(mockFetch).toHaveBeenCalledWith('/auth/me', {
        headers: {
          'Content-Type': 'application/json',
        },
      });
    });

    it('should throw error on non-ok response', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: false,
        json: () => Promise.resolve({ error: 'Unauthorized' }),
      });

      await expect(auth.me()).rejects.toThrow('Unauthorized');
    });

    it('should handle 204 no content response', async () => {
      localStorage.setItem('token', 'test-token');
      mockFetch.mockResolvedValueOnce({
        ok: true,
        status: 204,
      });

      const result = await auth.logout();
      expect(result).toBeUndefined();
    });
  });

  describe('auth', () => {
    it('should call login endpoint with credentials', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () =>
          Promise.resolve({
            token: 'new-token',
            user: { id: '1', email: 'test@example.com' },
          }),
      });

      const result = await auth.login('test@example.com', 'password123');

      expect(mockFetch).toHaveBeenCalledWith('/auth/login', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email: 'test@example.com', password: 'password123' }),
      });
      expect(result.token).toBe('new-token');
    });

    it('should call register endpoint', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () =>
          Promise.resolve({
            token: 'new-token',
            user: { id: '1', email: 'test@example.com', name: 'Test User' },
          }),
      });

      const result = await auth.register('test@example.com', 'password123', 'Test User');

      expect(mockFetch).toHaveBeenCalledWith('/auth/register', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          email: 'test@example.com',
          password: 'password123',
          name: 'Test User',
        }),
      });
      expect(result.user.name).toBe('Test User');
    });
  });

  describe('projects', () => {
    beforeEach(() => {
      localStorage.setItem('token', 'test-token');
    });

    it('should list projects', async () => {
      const mockProjects = [
        { id: '1', name: 'Project 1', key: 'proj-1' },
        { id: '2', name: 'Project 2', key: 'proj-2' },
      ];
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve(mockProjects),
      });

      const result = await projects.list();

      expect(mockFetch).toHaveBeenCalledWith('/api/v1/projects', expect.any(Object));
      expect(result).toEqual(mockProjects);
    });

    it('should create project', async () => {
      const newProject = { name: 'New Project', key: 'new-proj', organizationId: 'org-1' };
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ id: '3', ...newProject }),
      });

      const result = await projects.create(newProject);

      expect(mockFetch).toHaveBeenCalledWith('/api/v1/projects', {
        method: 'POST',
        headers: expect.any(Object),
        body: JSON.stringify(newProject),
      });
      expect(result.id).toBe('3');
    });

    it('should delete project', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: true,
        status: 204,
      });

      await projects.delete('proj-1');

      expect(mockFetch).toHaveBeenCalledWith('/api/v1/projects/proj-1', {
        method: 'DELETE',
        headers: expect.any(Object),
      });
    });
  });

  describe('flags', () => {
    beforeEach(() => {
      localStorage.setItem('token', 'test-token');
    });

    it('should list flags for project', async () => {
      const mockFlags = [{ id: '1', name: 'Flag 1', key: 'flag-1' }];
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve(mockFlags),
      });

      const result = await flags.list('proj-1');

      expect(mockFetch).toHaveBeenCalledWith(
        '/api/v1/projects/proj-1/flags',
        expect.any(Object)
      );
      expect(result).toEqual(mockFlags);
    });

    it('should toggle flag', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ enabled: true }),
      });

      const result = await flags.toggle('flag-1', 'env-1', true);

      expect(mockFetch).toHaveBeenCalledWith('/api/v1/flags/flag-1/toggle/env-1', {
        method: 'POST',
        headers: expect.any(Object),
        body: JSON.stringify({ enabled: true }),
      });
      expect(result.enabled).toBe(true);
    });

    it('should get flag with environment', async () => {
      const mockFlagWithEnv = {
        id: '1',
        name: 'Test Flag',
        enabled: true,
        rolloutPercentage: 50,
        rules: [],
      };
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve(mockFlagWithEnv),
      });

      const result = await flags.getWithEnv('flag-1', 'env-1');

      expect(mockFetch).toHaveBeenCalledWith(
        '/api/v1/flags/flag-1/environments/env-1',
        expect.any(Object)
      );
      expect(result.rolloutPercentage).toBe(50);
    });
  });

  describe('webhooks', () => {
    beforeEach(() => {
      localStorage.setItem('token', 'test-token');
    });

    it('should list webhooks for project', async () => {
      const mockWebhooks = [
        { id: '1', name: 'Webhook 1', url: 'https://example.com/hook', enabled: true },
      ];
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve(mockWebhooks),
      });

      const result = await webhooks.list('proj-1');

      expect(mockFetch).toHaveBeenCalledWith(
        '/api/v1/projects/proj-1/webhooks',
        expect.any(Object)
      );
      expect(result).toEqual(mockWebhooks);
    });

    it('should create webhook', async () => {
      const newWebhook = {
        name: 'New Hook',
        url: 'https://example.com/hook',
        events: ['flag.created' as const, 'flag.toggled' as const],
      };
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ id: '1', ...newWebhook, enabled: true }),
      });

      const result = await webhooks.create('proj-1', newWebhook);

      expect(mockFetch).toHaveBeenCalledWith('/api/v1/projects/proj-1/webhooks', {
        method: 'POST',
        headers: expect.any(Object),
        body: JSON.stringify(newWebhook),
      });
      expect(result.id).toBe('1');
    });

    it('should update webhook', async () => {
      const updateData = { enabled: false };
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ id: '1', name: 'Hook', enabled: false }),
      });

      const result = await webhooks.update('hook-1', updateData);

      expect(mockFetch).toHaveBeenCalledWith('/api/v1/webhooks/hook-1', {
        method: 'PUT',
        headers: expect.any(Object),
        body: JSON.stringify(updateData),
      });
      expect(result.enabled).toBe(false);
    });

    it('should list deliveries with optional limit', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve([]),
      });

      await webhooks.listDeliveries('hook-1', 10);

      expect(mockFetch).toHaveBeenCalledWith(
        '/api/v1/webhooks/hook-1/deliveries?limit=10',
        expect.any(Object)
      );
    });
  });

  describe('scheduledChanges', () => {
    beforeEach(() => {
      localStorage.setItem('token', 'test-token');
    });

    it('should list scheduled changes', async () => {
      const mockSchedules = [
        { id: '1', changeType: 'enable', scheduledAt: '2025-01-20T10:00:00Z' },
      ];
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve(mockSchedules),
      });

      const result = await scheduledChanges.list('flag-1');

      expect(mockFetch).toHaveBeenCalledWith(
        '/api/v1/flags/flag-1/schedule',
        expect.any(Object)
      );
      expect(result).toEqual(mockSchedules);
    });

    it('should create scheduled change', async () => {
      const newSchedule = {
        environmentId: 'env-1',
        changeType: 'enable' as const,
        scheduledAt: '2025-01-20T10:00:00Z',
      };
      mockFetch.mockResolvedValueOnce({
        ok: true,
        json: () => Promise.resolve({ id: '1', ...newSchedule, status: 'pending' }),
      });

      const result = await scheduledChanges.create('flag-1', newSchedule);

      expect(mockFetch).toHaveBeenCalledWith('/api/v1/flags/flag-1/schedule', {
        method: 'POST',
        headers: expect.any(Object),
        body: JSON.stringify(newSchedule),
      });
      expect(result.status).toBe('pending');
    });

    it('should cancel scheduled change', async () => {
      mockFetch.mockResolvedValueOnce({
        ok: true,
        status: 204,
      });

      await scheduledChanges.cancel('flag-1', 'schedule-1');

      expect(mockFetch).toHaveBeenCalledWith('/api/v1/flags/flag-1/schedule/schedule-1', {
        method: 'DELETE',
        headers: expect.any(Object),
      });
    });
  });
});
