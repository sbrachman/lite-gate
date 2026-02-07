import React from 'react';
import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import Settings from './Settings';
import { organizations, projects, environments } from '../services/api';
import { ProjectProvider } from '../contexts/ProjectContext';

// Mock the API
vi.mock('../services/api', () => ({
  organizations: {
    list: vi.fn(),
  },
  projects: {
    list: vi.fn(),
    create: vi.fn(),
  },
  environments: {
    list: vi.fn(),
    rotateKey: vi.fn(),
  },
}));

// Mock react-hot-toast
vi.mock('react-hot-toast', () => ({
  default: {
    success: vi.fn(),
    error: vi.fn(),
  },
}));

// Mock ProjectContext to avoid real API calls from ProjectProvider
vi.mock('../contexts/ProjectContext', () => ({
  useProject: () => ({
    refreshProjects: vi.fn(),
    refreshEnvironments: vi.fn(),
    selectProject: vi.fn(),
  }),
  ProjectProvider: ({ children }: { children: React.ReactNode }) => <>{children}</>,
}));

describe('Settings', () => {
  const mockOrganizations = [
    {
      id: 'org-1',
      name: 'Test Organization',
      slug: 'test-org',
      isPersonal: false,
      createdAt: '2024-01-01',
      updatedAt: '2024-01-01',
    },
  ];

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
      rawSdkKey: 'sdk_dev_12345',
      clientKey: 'client_dev_12345',
      rawClientKey: 'client_dev_12345',
      createdAt: '2024-01-01',
    },
    {
      id: 'env-2',
      projectId: 'project-1',
      key: 'production',
      name: 'Production',
      color: '#ef4444',
      sdkKey: 'sdk_prod_67890',
      rawSdkKey: 'sdk_prod_67890',
      clientKey: 'client_prod_67890',
      rawClientKey: 'client_prod_67890',
      createdAt: '2024-01-01',
    },
  ];

  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('should render settings page with loading state', () => {
    vi.mocked(organizations.list).mockImplementation(() => new Promise(() => {}));
    vi.mocked(projects.list).mockImplementation(() => new Promise(() => {}));

    render(
      <BrowserRouter>
        <ProjectProvider>
          <Settings />
        </ProjectProvider>
      </BrowserRouter>
    );

    // Check for loading spinner by class
    expect(document.querySelector('.animate-spin')).toBeInTheDocument();
  });

  it('should render settings page with organization and projects', async () => {
    vi.mocked(organizations.list).mockResolvedValue(mockOrganizations);
    vi.mocked(projects.list).mockResolvedValue(mockProjects);
    vi.mocked(environments.list).mockResolvedValue(mockEnvironments);

    render(
      <BrowserRouter>
        <ProjectProvider>
          <Settings />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Settings')).toBeInTheDocument();
    });

    expect(screen.getByText('Test Organization')).toBeInTheDocument();
    // Projects appear in list (may have duplicates for selected project)
    expect(screen.getAllByText('Test Project').length).toBeGreaterThan(0);
    expect(screen.getAllByText('Demo Project').length).toBeGreaterThan(0);
  });

  it('should display environment list with SDK keys', async () => {
    vi.mocked(organizations.list).mockResolvedValue(mockOrganizations);
    vi.mocked(projects.list).mockResolvedValue(mockProjects);
    vi.mocked(environments.list).mockResolvedValue(mockEnvironments);

    render(
      <BrowserRouter>
        <ProjectProvider>
          <Settings />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Development')).toBeInTheDocument();
    });

    expect(screen.getByText('Production')).toBeInTheDocument();
    expect(screen.getByText('sdk_dev_12345')).toBeInTheDocument();
    expect(screen.getByText('sdk_prod_67890')).toBeInTheDocument();
  });

  it('should show project settings section', async () => {
    vi.mocked(organizations.list).mockResolvedValue(mockOrganizations);
    vi.mocked(projects.list).mockResolvedValue(mockProjects);
    vi.mocked(environments.list).mockResolvedValue(mockEnvironments);

    render(
      <BrowserRouter>
        <ProjectProvider>
          <Settings />
        </ProjectProvider>
      </BrowserRouter>
    );

    // Wait for project identifier to appear - this is unique on the page
    await waitFor(() => {
      expect(screen.getByText(/Project identifier:/)).toBeInTheDocument();
    });

    // The project keys should be visible (may appear multiple times in list + detail)
    expect(screen.getAllByText('test-project').length).toBeGreaterThan(0);
  });

  it('should handle empty projects list', async () => {
    vi.mocked(organizations.list).mockResolvedValue(mockOrganizations);
    vi.mocked(projects.list).mockResolvedValue([]);
    vi.mocked(environments.list).mockResolvedValue([]);

    render(
      <BrowserRouter>
        <ProjectProvider>
          <Settings />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('No projects yet')).toBeInTheDocument();
    });
  });

  it('should render copy and rotate buttons for SDK keys', async () => {
    vi.mocked(organizations.list).mockResolvedValue(mockOrganizations);
    vi.mocked(projects.list).mockResolvedValue(mockProjects);
    vi.mocked(environments.list).mockResolvedValue(mockEnvironments);

    render(
      <BrowserRouter>
        <ProjectProvider>
          <Settings />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Development')).toBeInTheDocument();
    });

    // Check for copy and rotate buttons (they have titles)
    const copyButtons = screen.getAllByTitle('Copy SDK Key');
    const rotateButtons = screen.getAllByTitle('Rotate Key');

    expect(copyButtons.length).toBeGreaterThan(0);
    expect(rotateButtons.length).toBeGreaterThan(0);
  });
});
