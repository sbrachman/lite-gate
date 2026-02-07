import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { BrowserRouter } from 'react-router-dom';
import FlagDetail from './FlagDetail';
import { flags, rules, auditLogs, scheduledChanges, segments } from '../services/api';
import { ProjectProvider } from '../contexts/ProjectContext';
import type { FlagWithEnv } from '../types';

// Mock react-router-dom useParams
vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom');
  return {
    ...actual,
    useParams: () => ({ id: 'flag-1' }),
  };
});

// Mock the API
vi.mock('../services/api', () => ({
  flags: {
    getWithEnv: vi.fn(),
    toggle: vi.fn(),
    update: vi.fn(),
    delete: vi.fn(),
  },
  rules: {
    delete: vi.fn(),
    create: vi.fn(),
    validate: vi.fn(),
  },
  auditLogs: {
    listByFlag: vi.fn(),
  },
  scheduledChanges: {
    list: vi.fn(),
    cancel: vi.fn(),
  },
  segments: {
    list: vi.fn(),
  },
}));

// Mock react-hot-toast
vi.mock('react-hot-toast', () => ({
  default: {
    success: vi.fn(),
    error: vi.fn(),
  },
}));

// Mock ProjectContext
vi.mock('../contexts/ProjectContext', () => ({
  useProject: () => ({
    environments: [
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
    ],
    selectedEnvironment: {
      id: 'env-1',
      projectId: 'project-1',
      key: 'development',
      name: 'Development',
      color: '#10b981',
      sdkKey: 'sdk_dev_12345',
      clientKey: 'client_dev_12345',
      createdAt: '2024-01-01',
    },
    selectEnvironment: vi.fn(),
    loading: false,
  }),
  ProjectProvider: ({ children }: { children: React.ReactNode }) => <>{children}</>,
}));

describe('FlagDetail', () => {
  const mockFlag: FlagWithEnv = {
    id: 'flag-1',
    projectId: 'project-1',
    key: 'test-flag',
    name: 'Test Flag',
    description: 'A test flag',
    type: 'boolean',
    defaultValue: false,
    enabled: true,
    rolloutPercentage: 100,
    rules: [
      {
        id: 'rule-1',
        flagId: 'flag-1',
        environmentId: 'env-1',
        priority: 1,
        name: 'Premium Users',
        condition: 'user.tier == "premium"',
        serveValue: true,
        createdAt: '2024-01-01',
      },
      {
        id: 'rule-2',
        flagId: 'flag-1',
        environmentId: 'env-1',
        priority: 2,
        name: 'Beta Users',
        condition: 'user.beta == true',
        serveValue: true,
        createdAt: '2024-01-01',
      },
    ],
    createdAt: '2024-01-01',
    updatedAt: '2024-01-01',
  };

  beforeEach(() => {
    vi.clearAllMocks();
    vi.mocked(flags.getWithEnv).mockResolvedValue(mockFlag);
    vi.mocked(auditLogs.listByFlag).mockResolvedValue([]);
    vi.mocked(scheduledChanges.list).mockResolvedValue([]);
    vi.mocked(segments.list).mockResolvedValue([]);
  });

  it('should render flag detail page with flag data', async () => {
    render(
      <BrowserRouter>
        <ProjectProvider>
          <FlagDetail />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Test Flag')).toBeInTheDocument();
    });

    expect(screen.getByText('test-flag')).toBeInTheDocument();
    expect(screen.getByText('A test flag')).toBeInTheDocument();
  });

  it('should display toggle button', async () => {
    render(
      <BrowserRouter>
        <ProjectProvider>
          <FlagDetail />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Test Flag')).toBeInTheDocument();
    });

    const statusSection = screen.getByText('Status').closest('div');
    expect(statusSection).toBeInTheDocument();
  });

  it('should toggle flag when toggle button is clicked', async () => {
    const user = userEvent.setup();
    vi.mocked(flags.toggle).mockResolvedValue({ enabled: false });

    render(
      <BrowserRouter>
        <ProjectProvider>
          <FlagDetail />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Test Flag')).toBeInTheDocument();
    });

    // Find the toggle switch (it's a button with role="switch")
    const toggleSwitch = screen.getByRole('switch');
    await user.click(toggleSwitch);

    await waitFor(() => {
      expect(flags.toggle).toHaveBeenCalledWith('flag-1', 'env-1', false);
    });
  });

  it('should display variations/rules', async () => {
    render(
      <BrowserRouter>
        <ProjectProvider>
          <FlagDetail />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Test Flag')).toBeInTheDocument();
    });

    expect(screen.getByText('Premium Users')).toBeInTheDocument();
    expect(screen.getByText('Beta Users')).toBeInTheDocument();
    expect(screen.getByText('user.tier == "premium"')).toBeInTheDocument();
    expect(screen.getByText('user.beta == true')).toBeInTheDocument();
  });

  it('should handle rule deletion with optimistic update', async () => {
    const user = userEvent.setup();
    vi.mocked(rules.delete).mockResolvedValue(undefined);

    render(
      <BrowserRouter>
        <ProjectProvider>
          <FlagDetail />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Premium Users')).toBeInTheDocument();
    });

    // Find the delete button for the first rule
    const rulesSection = screen.getAllByText(/Premium Users/)[0].closest('div');
    const deleteButtons = within(rulesSection!).getAllByRole('button');
    const deleteButton = deleteButtons.find(btn => btn.querySelector('svg'));

    if (deleteButton) {
      await user.click(deleteButton);

      await waitFor(() => {
        expect(rules.delete).toHaveBeenCalledWith('rule-1');
      });
    }
  });

  it('should rollback rule deletion on error', async () => {
    const user = userEvent.setup();
    vi.mocked(rules.delete).mockRejectedValue(new Error('Delete failed'));

    render(
      <BrowserRouter>
        <ProjectProvider>
          <FlagDetail />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Premium Users')).toBeInTheDocument();
    });

    const initialRuleCount = screen.getAllByText(/Rule \d+/).length;

    // Find the delete button for the first rule
    const rulesSection = screen.getAllByText(/Premium Users/)[0].closest('div');
    const deleteButtons = within(rulesSection!).getAllByRole('button');
    const deleteButton = deleteButtons.find(btn => btn.querySelector('svg'));

    if (deleteButton) {
      await user.click(deleteButton);

      await waitFor(() => {
        expect(rules.delete).toHaveBeenCalledWith('rule-1');
      });

      // Wait a bit for the rollback to happen
      await waitFor(() => {
        const currentRuleCount = screen.getAllByText(/Rule \d+/).length;
        expect(currentRuleCount).toBe(initialRuleCount);
      });

      // Rule should still be visible after rollback
      expect(screen.getByText('Premium Users')).toBeInTheDocument();
    }
  });

  it('should display loading state', () => {
    vi.mocked(flags.getWithEnv).mockImplementation(() => new Promise(() => {}));

    render(
      <BrowserRouter>
        <ProjectProvider>
          <FlagDetail />
        </ProjectProvider>
      </BrowserRouter>
    );

    // Check for loading spinner
    expect(screen.getByRole('status', { hidden: true })).toBeInTheDocument();
  });

  it('should display error state when flag not found', async () => {
    vi.mocked(flags.getWithEnv).mockRejectedValue(new Error('Flag not found'));

    render(
      <BrowserRouter>
        <ProjectProvider>
          <FlagDetail />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText(/Flag not found/)).toBeInTheDocument();
    });

    expect(screen.getByText('Back to flags')).toBeInTheDocument();
  });

  it('should show environment tabs', async () => {
    render(
      <BrowserRouter>
        <ProjectProvider>
          <FlagDetail />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Test Flag')).toBeInTheDocument();
    });

    expect(screen.getByText('Development')).toBeInTheDocument();
    expect(screen.getByText('Production')).toBeInTheDocument();
  });

  it('should display "Add Rule" button', async () => {
    render(
      <BrowserRouter>
        <ProjectProvider>
          <FlagDetail />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('Test Flag')).toBeInTheDocument();
    });

    expect(screen.getByText('Add Rule')).toBeInTheDocument();
  });

  it('should display empty state when no rules exist', async () => {
    const flagWithoutRules: FlagWithEnv = {
      ...mockFlag,
      rules: [],
    };

    vi.mocked(flags.getWithEnv).mockResolvedValue(flagWithoutRules);

    render(
      <BrowserRouter>
        <ProjectProvider>
          <FlagDetail />
        </ProjectProvider>
      </BrowserRouter>
    );

    await waitFor(() => {
      expect(screen.getByText('No targeting rules configured')).toBeInTheDocument();
    });

    expect(screen.getByText(/All users will receive the/)).toBeInTheDocument();
  });
});
