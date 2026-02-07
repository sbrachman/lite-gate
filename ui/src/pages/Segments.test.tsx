import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import { BrowserRouter } from 'react-router-dom';
import Segments from './Segments';
import { segments } from '../services/api';
import type { Segment, SegmentRule, Project } from '../types';

// Mock the API
vi.mock('../services/api', () => ({
  segments: {
    list: vi.fn(),
    create: vi.fn(),
    update: vi.fn(),
    delete: vi.fn(),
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

// Mock ConditionBuilder component
vi.mock('../components/ConditionBuilder', () => ({
  default: () => <div>ConditionBuilder Mock</div>,
}));

// Mock EvaluationModal component
vi.mock('../components/EvaluationModal', () => ({
  default: () => <div>EvaluationModal Mock</div>,
}));

describe('Segments', () => {
  const mockProject: Project = {
    id: 'project-1',
    organizationId: 'org-1',
    name: 'Test Project',
    key: 'test-project',
    createdAt: '2024-01-01',
    updatedAt: '2024-01-01',
  };

  const mockSegmentRules: SegmentRule[] = [
    {
      id: 'rule-1',
      segmentId: 'segment-1',
      condition: 'user.plan == "premium"',
      priority: 1,
    },
  ];

  const mockSegments: Segment[] = [
    {
      id: 'segment-1',
      projectId: 'project-1',
      key: 'premium-users',
      name: 'Premium Users',
      description: 'Users with premium plan',
      rules: mockSegmentRules,
      createdAt: '2024-01-01',
      updatedAt: '2024-01-01',
    },
    {
      id: 'segment-2',
      projectId: 'project-1',
      key: 'beta-testers',
      name: 'Beta Testers',
      description: 'Beta testing users',
      rules: [
        {
          id: 'rule-2',
          segmentId: 'segment-2',
          condition: 'user.beta == true',
          priority: 1,
        },
        {
          id: 'rule-3',
          segmentId: 'segment-2',
          condition: 'user.email.endsWith("@company.com")',
          priority: 2,
        },
      ],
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
      loading: true,
      projectLoading: true,
    });

    render(
      <BrowserRouter>
        <Segments />
      </BrowserRouter>
    );

    // The loading spinner is a div with animate-spin class
    expect(document.querySelector('.animate-spin')).toBeInTheDocument();
  });

  it('should render segment list with mock data', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      loading: false,
      projectLoading: false,
    });

    vi.mocked(segments.list).mockResolvedValue(mockSegments);

    render(
      <BrowserRouter>
        <Segments />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Premium Users')).toBeInTheDocument();
    });

    expect(screen.getByText('Beta Testers')).toBeInTheDocument();
    expect(screen.getByText('premium-users')).toBeInTheDocument();
    expect(screen.getByText('beta-testers')).toBeInTheDocument();
    expect(screen.getByText('Users with premium plan')).toBeInTheDocument();
    expect(screen.getByText('Beta testing users')).toBeInTheDocument();
    expect(segments.list).toHaveBeenCalledWith('project-1');
  });

  it('should show empty state when no segments', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      loading: false,
      projectLoading: false,
    });

    vi.mocked(segments.list).mockResolvedValue([]);

    render(
      <BrowserRouter>
        <Segments />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('No segments found')).toBeInTheDocument();
    });

    expect(
      screen.getByText('Create segments to target specific user groups based on their attributes.')
    ).toBeInTheDocument();
  });

  it('should show empty state when no project selected', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: null,
      loading: false,
      projectLoading: false,
    });

    render(
      <BrowserRouter>
        <Segments />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('No segments found')).toBeInTheDocument();
    });
  });

  it('should have "New Segment" button', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      loading: false,
      projectLoading: false,
    });

    vi.mocked(segments.list).mockResolvedValue(mockSegments);

    render(
      <BrowserRouter>
        <Segments />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Premium Users')).toBeInTheDocument();
    });

    const createButtons = screen.getAllByText('New Segment');
    expect(createButtons.length).toBeGreaterThan(0);
  });

  it('should display segment rule count', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      loading: false,
      projectLoading: false,
    });

    vi.mocked(segments.list).mockResolvedValue(mockSegments);

    render(
      <BrowserRouter>
        <Segments />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('1 rule')).toBeInTheDocument();
    });

    expect(screen.getByText('2 rules')).toBeInTheDocument();
  });

  it('should display segment rules conditions', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      loading: false,
      projectLoading: false,
    });

    vi.mocked(segments.list).mockResolvedValue(mockSegments);

    render(
      <BrowserRouter>
        <Segments />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('user.plan == "premium"')).toBeInTheDocument();
    });

    expect(screen.getByText('user.beta == true')).toBeInTheDocument();
    expect(screen.getByText('user.email.endsWith("@company.com")')).toBeInTheDocument();
  });

  it('should display Edit button for each segment', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      loading: false,
      projectLoading: false,
    });

    vi.mocked(segments.list).mockResolvedValue(mockSegments);

    render(
      <BrowserRouter>
        <Segments />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Premium Users')).toBeInTheDocument();
    });

    const editButtons = screen.getAllByText('Edit');
    expect(editButtons.length).toBe(2);
  });

  it('should display Test button for each segment', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      loading: false,
      projectLoading: false,
    });

    vi.mocked(segments.list).mockResolvedValue(mockSegments);

    render(
      <BrowserRouter>
        <Segments />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Premium Users')).toBeInTheDocument();
    });

    const testButtons = screen.getAllByText('Test');
    expect(testButtons.length).toBe(2);
  });

  it('should handle segments with no rules', async () => {
    const segmentWithoutRules: Segment = {
      id: 'segment-3',
      projectId: 'project-1',
      key: 'empty-segment',
      name: 'Empty Segment',
      description: 'Segment without rules',
      rules: [],
      createdAt: '2024-01-03',
      updatedAt: '2024-01-03',
    };

    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      loading: false,
      projectLoading: false,
    });

    vi.mocked(segments.list).mockResolvedValue([segmentWithoutRules]);

    render(
      <BrowserRouter>
        <Segments />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Empty Segment')).toBeInTheDocument();
    });

    expect(screen.getByText('0 rules')).toBeInTheDocument();
  });

  it('should render page title and description', async () => {
    mockUseProject.mockReturnValue({
      selectedProject: mockProject,
      loading: false,
      projectLoading: false,
    });

    vi.mocked(segments.list).mockResolvedValue(mockSegments);

    render(
      <BrowserRouter>
        <Segments />
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Segments')).toBeInTheDocument();
    });

    expect(
      screen.getByText('Define reusable user groups for detailed targeting rules.')
    ).toBeInTheDocument();
  });
});
