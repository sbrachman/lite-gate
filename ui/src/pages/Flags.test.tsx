import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import Flags from './Flags';
import { flags } from '../services/api';
import type { Flag, Project, Environment } from '../types';

// Mock the API
vi.mock('../services/api', () => ({
  flags: {
    list: vi.fn(),
    create: vi.fn(),
  },
}));

// Mock the ProjectContext
const mockUseProject = vi.fn();
vi.mock('../contexts/ProjectContext', () => ({
  useProject: () => mockUseProject(),
}));

// Mock react-hot-toast
vi.mock('react-hot-toast', () => ({
  default: {
    success: vi.fn(),
    error: vi.fn(),
  },
}));

describe('Flags', () => {
  const mockProject: Project = {
    id: 'project-1',
    organizationId: 'org-1',
    name: 'Test Project',
    key: 'test-project',
    createdAt: '2024-01-01',
    updatedAt: '2024-01-01',
  };

  const mockEnvironment: Environment = {
    id: 'env-1',
    projectId: 'project-1',
    key: 'development',
    name: 'Development',
    color: '#3b82f6',
    sdkKey: 'sdk-key-123',
    clientKey: 'client-key-123',
    createdAt: '2024-01-01',
  };

  const mockFlags: Flag[] = [
    {
      id: 'flag-1',
      projectId: 'project-1',
      key: 'new-feature',
      name: 'New Feature',
      description: 'A new feature flag',
      type: 'boolean',
      defaultValue: false,
      createdAt: '2024-01-01',
      updatedAt: '2024-01-01',
    },
    {
      id: 'flag-2',
      projectId: 'project-1',
      key: 'beta-testing',
      name: 'Beta Testing',
      description: 'Beta testing feature',
      type: 'string',
      defaultValue: 'off',
      createdAt: '2024-01-02',
      updatedAt: '2024-01-02',
    },
  ];

  beforeEach(() => {
    vi.clearAllMocks();
  });

  it('should show loading state initially', () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      environments: [mockEnvironment],
      selectedEnvironment: mockEnvironment,
      loading: true,
      projectLoading: true,
      environmentsLoading: false,
      selectEnvironment: vi.fn(),
    });

    render(
      <BrowserRouter>
        <Flags />
      </BrowserRouter>
    );

    // The loading spinner is a div with animate-spin class
    expect(document.querySelector('.animate-spin')).toBeInTheDocument();
  });

  it('should render flag list with mock data', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      environments: [mockEnvironment],
      selectedEnvironment: mockEnvironment,
      loading: false,
      projectLoading: false,
      environmentsLoading: false,
      selectEnvironment: vi.fn(),
    });

    vi.mocked(flags.list).mockResolvedValue(mockFlags);

    render(
      <BrowserRouter>
        <Flags />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('New Feature')).toBeInTheDocument();
    });

    expect(screen.getByText('Beta Testing')).toBeInTheDocument();
    expect(screen.getByText('new-feature')).toBeInTheDocument();
    expect(screen.getByText('beta-testing')).toBeInTheDocument();
    expect(screen.getByText('A new feature flag')).toBeInTheDocument();
    expect(flags.list).toHaveBeenCalledWith('project-1', false);
  });

  it('should show empty state when no flags', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      environments: [mockEnvironment],
      selectedEnvironment: mockEnvironment,
      loading: false,
      projectLoading: false,
      environmentsLoading: false,
      selectEnvironment: vi.fn(),
    });

    vi.mocked(flags.list).mockResolvedValue([]);

    render(
      <BrowserRouter>
        <Flags />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('No flags found')).toBeInTheDocument();
    });

    expect(screen.getByText('Get started by creating a new feature flag.')).toBeInTheDocument();
  });

  it('should show empty state when no project selected', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: null,
      environments: [],
      selectedEnvironment: null,
      loading: false,
      projectLoading: false,
      environmentsLoading: false,
      selectEnvironment: vi.fn(),
    });

    render(
      <BrowserRouter>
        <Flags />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('No flags found')).toBeInTheDocument();
    });
  });

  it('should have "New Flag" button', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      environments: [mockEnvironment],
      selectedEnvironment: mockEnvironment,
      loading: false,
      projectLoading: false,
      environmentsLoading: false,
      selectEnvironment: vi.fn(),
    });

    vi.mocked(flags.list).mockResolvedValue(mockFlags);

    render(
      <BrowserRouter>
        <Flags />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('New Feature')).toBeInTheDocument();
    });

    const createButtons = screen.getAllByText('New Flag');
    expect(createButtons.length).toBeGreaterThan(0);
  });

  it('should render search input', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      environments: [mockEnvironment],
      selectedEnvironment: mockEnvironment,
      loading: false,
      projectLoading: false,
      environmentsLoading: false,
      selectEnvironment: vi.fn(),
    });

    vi.mocked(flags.list).mockResolvedValue(mockFlags);

    render(
      <BrowserRouter>
        <Flags />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByPlaceholderText('Search flags...')).toBeInTheDocument();
    });
  });

  it('should render environment selector when environments exist', async () => {
    const mockEnv2: Environment = {
      id: 'env-2',
      projectId: 'project-1',
      key: 'production',
      name: 'Production',
      color: '#ef4444',
      sdkKey: 'sdk-key-456',
      clientKey: 'client-key-456',
      createdAt: '2024-01-01',
    };

    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      environments: [mockEnvironment, mockEnv2],
      selectedEnvironment: mockEnvironment,
      loading: false,
      projectLoading: false,
      environmentsLoading: false,
      selectEnvironment: vi.fn(),
    });

    vi.mocked(flags.list).mockResolvedValue(mockFlags);

    render(
      <BrowserRouter>
        <Flags />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Development')).toBeInTheDocument();
    });

    expect(screen.getByText('Production')).toBeInTheDocument();
  });

  it('should display flag types correctly', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      environments: [mockEnvironment],
      selectedEnvironment: mockEnvironment,
      loading: false,
      projectLoading: false,
      environmentsLoading: false,
      selectEnvironment: vi.fn(),
    });

    vi.mocked(flags.list).mockResolvedValue(mockFlags);

    render(
      <BrowserRouter>
        <Flags />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('boolean')).toBeInTheDocument();
    });

    expect(screen.getByText('string')).toBeInTheDocument();
  });

  it('should display deleted flags when showDeleted is enabled', async () => {
    const deletedFlag: Flag = {
      id: 'flag-3',
      projectId: 'project-1',
      key: 'deleted-feature',
      name: 'Deleted Feature',
      description: 'A deleted flag',
      type: 'boolean',
      defaultValue: false,
      createdAt: '2024-01-03',
      updatedAt: '2024-01-03',
      deletedAt: '2024-01-04',
    };

    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      environments: [mockEnvironment],
      selectedEnvironment: mockEnvironment,
      loading: false,
      projectLoading: false,
      environmentsLoading: false,
      selectEnvironment: vi.fn(),
    });

    vi.mocked(flags.list).mockResolvedValue([deletedFlag]);

    render(
      <BrowserRouter>
        <Flags />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Deleted Feature')).toBeInTheDocument();
    });

    expect(screen.getByText('Deleted')).toBeInTheDocument();
  });
});
