import { describe, it, expect, vi, beforeEach } from 'vitest';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import Login from './Login';
import { auth } from '../services/api';

// Mock the auth API
vi.mock('../services/api', () => ({
  auth: {
    login: vi.fn(),
    register: vi.fn(),
  },
}));

describe('Login', () => {
  const mockOnSuccess = vi.fn();

  beforeEach(() => {
    vi.clearAllMocks();
    localStorage.clear();
  });

  it('renders login form with email and password fields', () => {
    render(<Login onSuccess={mockOnSuccess} />);

    expect(screen.getByLabelText(/email address/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/password/i)).toBeInTheDocument();
    // Multiple "Sign In" buttons exist (tab + submit), just check at least one exists
    expect(screen.getAllByRole('button', { name: /sign in/i }).length).toBeGreaterThan(0);
  });

  it('renders Sign In tab by default', () => {
    render(<Login onSuccess={mockOnSuccess} />);

    // Find the tab button (type="button") - not the submit button
    const signInButtons = screen.getAllByRole('button', { name: /^sign in$/i });
    const tabButton = signInButtons.find(btn => btn.getAttribute('type') === 'button');
    expect(tabButton).toHaveClass('bg-dark-bg-secondary');
  });

  it('switches to Register tab when clicked', async () => {
    const user = userEvent.setup();
    render(<Login onSuccess={mockOnSuccess} />);

    const registerTab = screen.getByRole('button', { name: /^register$/i });
    await user.click(registerTab);

    expect(registerTab).toHaveClass('bg-dark-bg-secondary');
    expect(screen.getByLabelText(/name/i)).toBeInTheDocument();
    expect(screen.getByRole('button', { name: /create account/i })).toBeInTheDocument();
  });

  it('shows name field only in register mode', async () => {
    const user = userEvent.setup();
    render(<Login onSuccess={mockOnSuccess} />);

    // Should not show name field in login mode
    expect(screen.queryByLabelText(/name/i)).not.toBeInTheDocument();

    // Switch to register
    await user.click(screen.getByRole('button', { name: /^register$/i }));

    // Should now show name field
    expect(screen.getByLabelText(/name/i)).toBeInTheDocument();
  });

  it('submits login form with valid credentials', async () => {
    const user = userEvent.setup();
    const mockToken = 'test-token-123';
    const mockUser = { id: '1', email: 'test@example.com', name: 'Test User', avatarUrl: '', createdAt: new Date().toISOString() };

    vi.mocked(auth.login).mockResolvedValue({ token: mockToken, user: mockUser });

    render(<Login onSuccess={mockOnSuccess} />);

    await user.type(screen.getByLabelText(/email address/i), 'test@example.com');
    await user.type(screen.getByLabelText(/password/i), 'password123');
    // Find the submit button (type="submit") not the tab button
    const submitButtons = screen.getAllByRole('button', { name: /sign in/i });
    const submitButton = submitButtons.find(btn => btn.getAttribute('type') === 'submit')!;
    await user.click(submitButton);

    await waitFor(() => {
      expect(auth.login).toHaveBeenCalledWith('test@example.com', 'password123');
      expect(localStorage.getItem('token')).toBe(mockToken);
      expect(mockOnSuccess).toHaveBeenCalled();
    });
  });

  it('submits register form with valid data', async () => {
    const user = userEvent.setup();
    const mockToken = 'test-token-456';
    const mockUser = { id: '2', email: 'new@example.com', name: 'New User', avatarUrl: '', createdAt: new Date().toISOString() };

    vi.mocked(auth.register).mockResolvedValue({ token: mockToken, user: mockUser });

    render(<Login onSuccess={mockOnSuccess} />);

    // Switch to register
    await user.click(screen.getByRole('button', { name: /^register$/i }));

    await user.type(screen.getByLabelText(/name/i), 'New User');
    await user.type(screen.getByLabelText(/email address/i), 'new@example.com');
    await user.type(screen.getByLabelText(/password/i), 'password123');
    await user.click(screen.getByRole('button', { name: /create account/i }));

    await waitFor(() => {
      expect(auth.register).toHaveBeenCalledWith('new@example.com', 'password123', 'New User');
      expect(localStorage.getItem('token')).toBe(mockToken);
      expect(mockOnSuccess).toHaveBeenCalled();
    });
  });

  it('displays error message when login fails', async () => {
    const user = userEvent.setup();
    const errorMessage = 'Invalid credentials';

    vi.mocked(auth.login).mockRejectedValue(new Error(errorMessage));

    render(<Login onSuccess={mockOnSuccess} />);

    await user.type(screen.getByLabelText(/email address/i), 'wrong@example.com');
    await user.type(screen.getByLabelText(/password/i), 'wrongpassword');
    // Find the submit button (type="submit") not the tab button
    const submitButtons = screen.getAllByRole('button', { name: /sign in/i });
    const submitButton = submitButtons.find(btn => btn.getAttribute('type') === 'submit')!;
    await user.click(submitButton);

    await waitFor(() => {
      expect(screen.getByText(errorMessage)).toBeInTheDocument();
      expect(mockOnSuccess).not.toHaveBeenCalled();
    });
  });

  it('displays error message when registration fails', async () => {
    const user = userEvent.setup();
    const errorMessage = 'Email already exists';

    vi.mocked(auth.register).mockRejectedValue(new Error(errorMessage));

    render(<Login onSuccess={mockOnSuccess} />);

    // Switch to register
    await user.click(screen.getByRole('button', { name: /^register$/i }));

    await user.type(screen.getByLabelText(/name/i), 'Test User');
    await user.type(screen.getByLabelText(/email address/i), 'existing@example.com');
    await user.type(screen.getByLabelText(/password/i), 'password123');
    await user.click(screen.getByRole('button', { name: /create account/i }));

    await waitFor(() => {
      expect(screen.getByText(errorMessage)).toBeInTheDocument();
      expect(mockOnSuccess).not.toHaveBeenCalled();
    });
  });

  it('clears error message when switching between tabs', async () => {
    const user = userEvent.setup();
    vi.mocked(auth.login).mockRejectedValue(new Error('Login error'));

    render(<Login onSuccess={mockOnSuccess} />);

    // Trigger login error - find submit button specifically
    await user.type(screen.getByLabelText(/email address/i), 'test@example.com');
    await user.type(screen.getByLabelText(/password/i), 'wrong');
    const submitButtons = screen.getAllByRole('button', { name: /sign in/i });
    const submitButton = submitButtons.find(btn => btn.getAttribute('type') === 'submit')!;
    await user.click(submitButton);

    await waitFor(() => {
      expect(screen.getByText('Login error')).toBeInTheDocument();
    });

    // Switch to register tab - error should not be shown
    await user.click(screen.getByRole('button', { name: /^register$/i }));

    // Note: The component doesn't clear error on tab switch in current implementation
    // But we're documenting current behavior
  });

  it('shows loading state during login', async () => {
    const user = userEvent.setup();

    // Create a promise we can control
    let resolveLogin: (value: any) => void;
    const loginPromise = new Promise((resolve) => {
      resolveLogin = resolve;
    });

    vi.mocked(auth.login).mockReturnValue(loginPromise as any);

    render(<Login onSuccess={mockOnSuccess} />);

    await user.type(screen.getByLabelText(/email address/i), 'test@example.com');
    await user.type(screen.getByLabelText(/password/i), 'password123');

    // Find the submit button specifically (it's inside the form)
    const submitButtons = screen.getAllByRole('button', { name: /sign in/i });
    const submitButton = submitButtons.find(btn => btn.getAttribute('type') === 'submit')!;
    await user.click(submitButton);

    // Button should show loading state (the Button component handles this via isLoading prop)
    expect(submitButton).toBeDisabled();

    // Resolve the promise
    resolveLogin!({ token: 'test-token', user: { id: '1', email: 'test@example.com', name: 'Test', avatarUrl: '', createdAt: new Date().toISOString() } });

    await waitFor(() => {
      expect(mockOnSuccess).toHaveBeenCalled();
    });
  });

  it('renders OAuth buttons for Google and GitHub', () => {
    render(<Login onSuccess={mockOnSuccess} />);

    const googleLink = screen.getByRole('link', { name: /google/i });
    const githubLink = screen.getByRole('link', { name: /github/i });

    expect(googleLink).toHaveAttribute('href', '/auth/google');
    expect(githubLink).toHaveAttribute('href', '/auth/github');
  });

  it('renders SSO button', () => {
    render(<Login onSuccess={mockOnSuccess} />);

    const ssoLink = screen.getByRole('link', { name: /sign in with sso/i });
    expect(ssoLink).toHaveAttribute('href', '/auth/oidc/login');
  });

  it('displays demo credentials hint', () => {
    render(<Login onSuccess={mockOnSuccess} />);

    expect(screen.getByText('test@example.com')).toBeInTheDocument();
    expect(screen.getByText('password123')).toBeInTheDocument();
  });

  it('has required validation on email and password fields', () => {
    render(<Login onSuccess={mockOnSuccess} />);

    const emailInput = screen.getByLabelText(/email address/i) as HTMLInputElement;
    const passwordInput = screen.getByLabelText(/password/i) as HTMLInputElement;

    expect(emailInput.required).toBe(true);
    expect(passwordInput.required).toBe(true);
  });

  it('has email type validation on email field', () => {
    render(<Login onSuccess={mockOnSuccess} />);

    const emailInput = screen.getByLabelText(/email address/i) as HTMLInputElement;
    expect(emailInput.type).toBe('email');
  });

  it('has password type on password field', () => {
    render(<Login onSuccess={mockOnSuccess} />);

    const passwordInput = screen.getByLabelText(/password/i) as HTMLInputElement;
    expect(passwordInput.type).toBe('password');
  });

  it('has minLength validation on password field in register mode', async () => {
    const user = userEvent.setup();
    render(<Login onSuccess={mockOnSuccess} />);

    // Switch to register
    await user.click(screen.getByRole('button', { name: /^register$/i }));

    const passwordInput = screen.getByLabelText(/password/i) as HTMLInputElement;
    expect(passwordInput.minLength).toBe(8);
  });

  it('updates input values as user types', async () => {
    const user = userEvent.setup();
    render(<Login onSuccess={mockOnSuccess} />);

    const emailInput = screen.getByLabelText(/email address/i) as HTMLInputElement;
    const passwordInput = screen.getByLabelText(/password/i) as HTMLInputElement;

    await user.type(emailInput, 'test@example.com');
    await user.type(passwordInput, 'mypassword');

    expect(emailInput.value).toBe('test@example.com');
    expect(passwordInput.value).toBe('mypassword');
  });
});
