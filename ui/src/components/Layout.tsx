import { Fragment, useState, useEffect } from 'react';
import { Link, useLocation } from 'react-router-dom';
import { Dialog, Transition } from '@headlessui/react';
import {
  Bars3Icon,
  XMarkIcon,
  FlagIcon,
  UsersIcon,
  Cog6ToothIcon,
  HomeIcon,
  BellAlertIcon,
  BeakerIcon,
  ChartBarIcon,
  MagnifyingGlassIcon,
  ChevronRightIcon,
} from '@heroicons/react/24/outline';
import GlobalSearch from './GlobalSearch';
import NavRail from './NavRail';
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';
import type { User } from '../types';
import { useProject } from '../contexts/ProjectContext';

function cn(...inputs: ClassValue[]) {
  return twMerge(clsx(inputs));
}

const navigation = [
  { name: 'Dashboard', href: '/', icon: HomeIcon },
  { name: 'Insights', href: '/insights', icon: ChartBarIcon },
  { name: 'Flags', href: '/flags', icon: FlagIcon },
  { name: 'Segments', href: '/segments', icon: UsersIcon },
  { name: 'Playground', href: '/playground', icon: BeakerIcon },
  { name: 'Webhooks', href: '/webhooks', icon: BellAlertIcon },
  { name: 'Settings', href: '/settings', icon: Cog6ToothIcon },
];

interface LayoutProps {
  user: User;
  onLogout: () => void;
  children: React.ReactNode;
}

export default function Layout({ user, onLogout, children }: LayoutProps) {
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false);
  const [showSearch, setShowSearch] = useState(false);
  const location = useLocation();
  const {
    projects,
    environments,
    selectedProject,
    selectedEnvironment,
    selectProject,
    selectEnvironment,
    loading,
  } = useProject();

  // Global keyboard shortcuts
  useEffect(() => {
    const handleKeyDown = (e: KeyboardEvent) => {
      // Cmd/Ctrl + K for search
      if ((e.metaKey || e.ctrlKey) && e.key === 'k') {
        e.preventDefault();
        setShowSearch(true);
      }
    };
    window.addEventListener('keydown', handleKeyDown);
    return () => window.removeEventListener('keydown', handleKeyDown);
  }, []);

  // Get current page name for breadcrumb
  const getCurrentPageName = () => {
    const path = location.pathname;
    if (path === '/') return 'Dashboard';
    const navItem = navigation.find(item =>
      item.href !== '/' && path.startsWith(item.href)
    );
    return navItem?.name || 'Page';
  };

  return (
    <div className="min-h-screen bg-dark-bg-primary">
      {/* Mobile Menu */}
      <Transition.Root show={mobileMenuOpen} as={Fragment}>
        <Dialog as="div" className="relative z-50 lg:hidden" onClose={setMobileMenuOpen}>
          <Transition.Child
            as={Fragment}
            enter="transition-opacity ease-linear duration-300"
            enterFrom="opacity-0"
            enterTo="opacity-100"
            leave="transition-opacity ease-linear duration-300"
            leaveFrom="opacity-100"
            leaveTo="opacity-0"
          >
            <div className="fixed inset-0 bg-black/80" />
          </Transition.Child>

          <div className="fixed inset-0 flex">
            <Transition.Child
              as={Fragment}
              enter="transition ease-in-out duration-300 transform"
              enterFrom="-translate-x-full"
              enterTo="translate-x-0"
              leave="transition ease-in-out duration-300 transform"
              leaveFrom="translate-x-0"
              leaveTo="-translate-x-full"
            >
              <Dialog.Panel className="relative mr-16 flex w-full max-w-xs flex-1">
                <Transition.Child
                  as={Fragment}
                  enter="ease-in-out duration-300"
                  enterFrom="opacity-0"
                  enterTo="opacity-100"
                  leave="ease-in-out duration-300"
                  leaveFrom="opacity-100"
                  leaveTo="opacity-0"
                >
                  <div className="absolute left-full top-0 flex w-16 justify-center pt-5">
                    <button
                      type="button"
                      className="-m-2.5 p-2.5"
                      onClick={() => setMobileMenuOpen(false)}
                    >
                      <span className="sr-only">Close sidebar</span>
                      <XMarkIcon className="h-6 w-6 text-white" aria-hidden="true" />
                    </button>
                  </div>
                </Transition.Child>

                {/* Mobile Sidebar Content */}
                <div className="flex grow flex-col gap-y-5 overflow-y-auto bg-dark-bg-secondary px-6 pb-4">
                  <div className="flex h-16 shrink-0 items-center">
                    <div className="flex items-center gap-2">
                      <div className="h-8 w-8 rounded-md bg-accent-blue flex items-center justify-center">
                        <span className="text-white font-bold text-sm font-mono">LG</span>
                      </div>
                      <span className="text-lg font-semibold text-dark-text-primary">LiteGate</span>
                    </div>
                  </div>

                  <nav className="flex flex-1 flex-col">
                    <ul className="flex flex-1 flex-col gap-y-7">
                      <li>
                        <ul className="-mx-2 space-y-1">
                          {navigation.map((item) => {
                            const isActive = location.pathname === item.href ||
                              (item.href !== '/' && location.pathname.startsWith(item.href));
                            return (
                              <li key={item.name}>
                                <Link
                                  to={item.href}
                                  onClick={() => setMobileMenuOpen(false)}
                                  className={cn(
                                    'group flex gap-x-3 rounded-md p-2 text-sm font-medium leading-6',
                                    isActive
                                      ? 'bg-dark-bg-tertiary text-dark-text-primary'
                                      : 'text-dark-text-secondary hover:text-dark-text-primary hover:bg-dark-bg-tertiary'
                                  )}
                                >
                                  <item.icon className="h-5 w-5 shrink-0" aria-hidden="true" />
                                  {item.name}
                                </Link>
                              </li>
                            );
                          })}
                        </ul>
                      </li>

                      <li className="mt-auto">
                        <div className="flex items-center gap-x-3 py-3 text-sm font-medium leading-6 text-dark-text-primary border-t border-dark-border-subtle">
                          <div className="h-8 w-8 rounded-full bg-accent-blue flex items-center justify-center text-white">
                            {user.avatarUrl ? (
                              <img src={user.avatarUrl} alt="" className="h-8 w-8 rounded-full" />
                            ) : (
                              <span>{user.name?.charAt(0) || user.email.charAt(0).toUpperCase()}</span>
                            )}
                          </div>
                          <div className="flex flex-col truncate flex-1">
                            <span className="truncate">{user.name || user.email}</span>
                            <span className="text-xs text-dark-text-muted font-normal truncate">{user.email}</span>
                          </div>
                          <button
                            onClick={onLogout}
                            className="text-dark-text-muted hover:text-dark-text-primary"
                            title="Logout"
                          >
                            <svg xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24" strokeWidth={1.5} stroke="currentColor" className="w-5 h-5">
                              <path strokeLinecap="round" strokeLinejoin="round" d="M15.75 9V5.25A2.25 2.25 0 0 0 13.5 3h-6a2.25 2.25 0 0 0-2.25 2.25v13.5A2.25 2.25 0 0 0 7.5 21h6a2.25 2.25 0 0 0 2.25-2.25V15M12 9l-3 3m0 0 3 3m-3-3h12.75" />
                            </svg>
                          </button>
                        </div>
                      </li>
                    </ul>
                  </nav>
                </div>
              </Dialog.Panel>
            </Transition.Child>
          </div>
        </Dialog>
      </Transition.Root>

      {/* Desktop NavRail */}
      <div className="hidden lg:block">
        <NavRail
          user={user}
          onLogout={onLogout}
          projects={projects}
          environments={environments}
          selectedProject={selectedProject}
          selectedEnvironment={selectedEnvironment}
          onSelectProject={selectProject}
          onSelectEnvironment={selectEnvironment}
          loading={loading}
        />
      </div>

      {/* Main Content */}
      <div className="lg:pl-14">
        {/* Top Bar */}
        <div className="sticky top-0 z-30 flex h-12 shrink-0 items-center gap-x-4 border-b border-dark-border-subtle bg-dark-bg-primary/95 backdrop-blur px-4">
          {/* Mobile menu button */}
          <button
            type="button"
            className="-m-2 p-2 text-dark-text-secondary lg:hidden"
            onClick={() => setMobileMenuOpen(true)}
          >
            <span className="sr-only">Open sidebar</span>
            <Bars3Icon className="h-5 w-5" aria-hidden="true" />
          </button>

          {/* Breadcrumb */}
          <nav className="flex items-center gap-1 text-sm">
            {selectedProject && (
              <>
                <span className="text-dark-text-muted">{selectedProject.name}</span>
                <ChevronRightIcon className="h-3 w-3 text-dark-text-muted" />
              </>
            )}
            <span className="text-dark-text-primary font-medium">{getCurrentPageName()}</span>
          </nav>

          {/* Spacer */}
          <div className="flex-1" />

          {/* Search Button */}
          <button
            type="button"
            onClick={() => setShowSearch(true)}
            className="flex items-center gap-2 rounded-md border border-dark-border-subtle bg-dark-bg-secondary px-2.5 py-1 text-sm text-dark-text-muted hover:text-dark-text-secondary hover:border-dark-border-medium transition-colors"
          >
            <MagnifyingGlassIcon className="h-4 w-4" />
            <span className="hidden sm:inline">Search...</span>
            <kbd className="hidden sm:inline-flex items-center gap-0.5 rounded border border-dark-border-subtle bg-dark-bg-tertiary px-1 text-xs text-dark-text-muted">
              {navigator.platform.includes('Mac') ? '⌘' : 'Ctrl'}K
            </kbd>
          </button>

          {/* Environment indicator */}
          {selectedEnvironment && (
            <div className="flex items-center gap-2 text-sm">
              <span
                className="h-2 w-2 rounded-full"
                style={{ backgroundColor: selectedEnvironment.color }}
              />
              <span className="text-dark-text-secondary hidden sm:inline">
                {selectedEnvironment.name}
              </span>
            </div>
          )}
        </div>

        {/* Page Content */}
        <main className="py-6">
          <div className="px-4 sm:px-6 lg:px-8">
            {children}
          </div>
        </main>
      </div>

      {/* Global Search Modal */}
      <GlobalSearch open={showSearch} onClose={() => setShowSearch(false)} />
    </div>
  );
}
