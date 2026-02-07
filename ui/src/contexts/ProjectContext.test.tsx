import { describe, it, expect, vi, beforeEach } from 'vitest';
import { renderHook, waitFor, act } from '@testing-library/react';
import { ProjectProvider, useProject } from './ProjectContext';
import { projects as projectsApi, environments as environmentsApi } from '../services/api';

// Mock the API
vi.mock('../services/api', () => ({
  projects: {
    list: vi.fn(),
  },
  environments: {
    list: vi.fn(),
  },
}));

describe('ProjectContext', () => {
  const mockProjects = [
    {
      id: 'project-1',
      organizationId: 'org-1',
      name: 'Test Project',
      key: 'test-project',
      createdAt: '2024-01-01',
      updatedAt: '2024-01-01',
    },
    {
      id: 'project-2',
      organizationId: 'org-1',
      name: 'Demo Project',
      key: 'demo-project',
      createdAt: '2024-01-01',
      updatedAt: '2024-01-01',
    },
  ];

  const mockEnvironments = [
    {
      id: 'env-1',
      projectId: 'project-1',
      key: 'development',
      name: 'Development',
      color: '#10b981',
      sdkKey: 'sdk_dev_12345',
      clientKey: 'client_dev_12345',
      createdAt: '2024-01-01',
    },
    {
      id: 'env-2',
      projectId: 'project-1',
      key: 'production',
      name: 'Production',
      color: '#ef4444',
      sdkKey: 'sdk_prod_67890',
      clientKey: 'client_prod_67890',
      createdAt: '2024-01-01',
    },
  ];

  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
  });

  it('should provide default context values', async () => {
    vi.mocked(projectsApi.list).mockResolvedValue([]);
    vi.mocked(environmentsApi.list).mockResolvedValue([]);

    const { result } = renderHook(() => useProject(), {
      wrapper: ProjectProvider,
    });

    await waitFor(() => {
      expect(result.current.projectsLoading).toBe(false);
    });

    expect(result.current.projects).toEqual([]);
    expect(result.current.environments).toEqual([]);
    expect(result.current.selectedProject).toBe(null);
    expect(result.current.selectedEnvironment).toBe(null);
  });

  it('should load projects on mount and select first project', async () => {
    vi.mocked(projectsApi.list).mockResolvedValue(mockProjects);
    vi.mocked(environmentsApi.list).mockResolvedValue(mockEnvironments);

    const { result } = renderHook(() => useProject(), {
      wrapper: ProjectProvider,
    });

    await waitFor(() => {
      expect(result.current.projectsLoading).toBe(false);
    });

    expect(result.current.projects).toEqual(mockProjects);
    expect(result.current.selectedProject).toEqual(mockProjects[0]);
  });

  it('should load environments when project is selected', async () => {
    vi.mocked(projectsApi.list).mockResolvedValue(mockProjects);
    vi.mocked(environmentsApi.list).mockResolvedValue(mockEnvironments);

    const { result } = renderHook(() => useProject(), {
      wrapper: ProjectProvider,
    });

    // Wait for environments to be actually loaded (not just loading state to change)
    await waitFor(() => {
      expect(result.current.environments).toEqual(mockEnvironments);
    });

    expect(result.current.selectedEnvironment).toEqual(mockEnvironments[0]);
    expect(result.current.environmentsLoading).toBe(false);
  });

  it('should update context when selecting a different project', async () => {
    vi.mocked(projectsApi.list).mockResolvedValue(mockProjects);
    vi.mocked(environmentsApi.list).mockResolvedValue(mockEnvironments);

    const { result } = renderHook(() => useProject(), {
      wrapper: ProjectProvider,
    });

    await waitFor(() => {
      expect(result.current.selectedProject?.id).toBe('project-1');
    });

    act(() => {
      result.current.selectProject('project-2');
    });

    expect(result.current.selectedProject?.id).toBe('project-2');
    expect(localStorage.getItem('litegate_selected_project')).toBe('project-2');
  });

  it('should update context when selecting a different environment', async () => {
    vi.mocked(projectsApi.list).mockResolvedValue(mockProjects);
    vi.mocked(environmentsApi.list).mockResolvedValue(mockEnvironments);

    const { result } = renderHook(() => useProject(), {
      wrapper: ProjectProvider,
    });

    await waitFor(() => {
      expect(result.current.selectedEnvironment?.id).toBe('env-1');
    });

    act(() => {
      result.current.selectEnvironment('env-2');
    });

    expect(result.current.selectedEnvironment?.id).toBe('env-2');
    expect(localStorage.getItem('litegate_selected_environment')).toBe('env-2');
  });

  it('should restore selected project from localStorage', async () => {
    localStorage.setItem('litegate_selected_project', 'project-2');

    vi.mocked(projectsApi.list).mockResolvedValue(mockProjects);
    vi.mocked(environmentsApi.list).mockResolvedValue(mockEnvironments);

    const { result } = renderHook(() => useProject(), {
      wrapper: ProjectProvider,
    });

    await waitFor(() => {
      expect(result.current.projectsLoading).toBe(false);
    });

    expect(result.current.selectedProject?.id).toBe('project-2');
  });

  it('should restore selected environment from localStorage', async () => {
    localStorage.setItem('litegate_selected_project', 'project-1');
    localStorage.setItem('litegate_selected_environment', 'env-2');

    vi.mocked(projectsApi.list).mockResolvedValue(mockProjects);
    vi.mocked(environmentsApi.list).mockResolvedValue(mockEnvironments);

    const { result } = renderHook(() => useProject(), {
      wrapper: ProjectProvider,
    });

    await waitFor(() => {
      expect(result.current.environmentsLoading).toBe(false);
    });

    expect(result.current.selectedEnvironment?.id).toBe('env-2');
  });

  it('should refresh projects when refreshProjects is called', async () => {
    vi.mocked(projectsApi.list).mockResolvedValue(mockProjects);
    vi.mocked(environmentsApi.list).mockResolvedValue(mockEnvironments);

    const { result } = renderHook(() => useProject(), {
      wrapper: ProjectProvider,
    });

    await waitFor(() => {
      expect(result.current.projectsLoading).toBe(false);
    });

    const updatedProjects = [
      ...mockProjects,
      {
        id: 'project-3',
        organizationId: 'org-1',
        name: 'New Project',
        key: 'new-project',
        createdAt: '2024-01-01',
        updatedAt: '2024-01-01',
      },
    ];

    vi.mocked(projectsApi.list).mockResolvedValue(updatedProjects);

    await act(async () => {
      await result.current.refreshProjects();
    });

    expect(result.current.projects).toEqual(updatedProjects);
  });

  it('should refresh environments when refreshEnvironments is called', async () => {
    vi.mocked(projectsApi.list).mockResolvedValue(mockProjects);
    vi.mocked(environmentsApi.list).mockResolvedValue(mockEnvironments);

    const { result } = renderHook(() => useProject(), {
      wrapper: ProjectProvider,
    });

    await waitFor(() => {
      expect(result.current.environmentsLoading).toBe(false);
    });

    const updatedEnvironments = [
      ...mockEnvironments,
      {
        id: 'env-3',
        projectId: 'project-1',
        key: 'staging',
        name: 'Staging',
        color: '#f59e0b',
        sdkKey: 'sdk_staging_11111',
        clientKey: 'client_staging_11111',
        createdAt: '2024-01-01',
      },
    ];

    vi.mocked(environmentsApi.list).mockResolvedValue(updatedEnvironments);

    await act(async () => {
      await result.current.refreshEnvironments();
    });

    expect(result.current.environments).toEqual(updatedEnvironments);
  });

  it('should handle API errors gracefully', async () => {
    vi.mocked(projectsApi.list).mockRejectedValue(new Error('API Error'));
    vi.mocked(environmentsApi.list).mockResolvedValue([]);

    const consoleError = vi.spyOn(console, 'error').mockImplementation(() => {});

    const { result } = renderHook(() => useProject(), {
      wrapper: ProjectProvider,
    });

    await waitFor(() => {
      expect(result.current.projectsLoading).toBe(false);
    });

    expect(result.current.projects).toEqual([]);
    expect(consoleError).toHaveBeenCalled();

    consoleError.mockRestore();
  });
});
