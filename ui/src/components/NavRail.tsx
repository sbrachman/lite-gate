import { Link, useLocation } from 'react-router-dom';
import { Listbox, Transition } from '@headlessui/react';
import { Fragment } from 'react';
import {
  FlagIcon,
  UsersIcon,
  Cog6ToothIcon,
  HomeIcon,
  BellAlertIcon,
  BeakerIcon,
  ChartBarIcon,
  CheckIcon,
  ArrowRightOnRectangleIcon,
} from '@heroicons/react/24/outline';
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';
import type { User, Project, Environment } from '../types';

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

interface NavRailProps {
  user: User;
  onLogout: () => void;
  projects: Project[];
  environments: Environment[];
  selectedProject: Project | null;
  selectedEnvironment: Environment | null;
  onSelectProject: (projectId: string) => void;
  onSelectEnvironment: (envId: string) => void;
  loading: boolean;
}

export default function NavRail({
  user,
  onLogout,
  projects,
  environments,
  selectedProject,
  selectedEnvironment,
  onSelectProject,
  onSelectEnvironment,
  loading,
}: NavRailProps) {
  const location = useLocation();

  return (
    <div className="fixed inset-y-0 left-0 z-50 flex w-14 flex-col bg-dark-bg-secondary border-r border-dark-border-subtle">
      {/* Logo */}
      <div className="flex h-14 items-center justify-center border-b border-dark-border-subtle">
        <div className="h-8 w-8 rounded-md bg-accent-blue flex items-center justify-center">
          <span className="text-white font-bold text-sm font-mono">LG</span>
        </div>
      </div>

      {/* Project/Environment Selector */}
      {!loading && projects.length > 0 && (
        <div className="relative px-2 py-3 border-b border-dark-border-subtle">
          <Listbox value={selectedProject?.id || ''} onChange={onSelectProject}>
            <div className="relative">
              <Listbox.Button className="w-full flex items-center justify-center p-1.5 rounded-md hover:bg-dark-bg-tertiary transition-colors group relative">
                <div
                  className="h-6 w-6 rounded flex items-center justify-center text-xs font-medium"
                  style={{
                    backgroundColor: selectedEnvironment?.color || '#3b82f6',
                  }}
                >
                  <span className="text-white">
                    {selectedProject?.name?.charAt(0).toUpperCase() || 'P'}
                  </span>
                </div>
                {/* Tooltip */}
                <div className="absolute left-full ml-2 px-2 py-1 bg-dark-bg-elevated text-dark-text-primary text-xs rounded whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-50 border border-dark-border-subtle">
                  {selectedProject?.name || 'Select Project'}
                  {selectedEnvironment && (
                    <span className="text-dark-text-secondary ml-1">
                      / {selectedEnvironment.name}
                    </span>
                  )}
                </div>
              </Listbox.Button>
              <Transition
                as={Fragment}
                leave="transition ease-in duration-100"
                leaveFrom="opacity-100"
                leaveTo="opacity-0"
              >
                <Listbox.Options className="absolute left-full ml-2 top-0 z-50 w-56 overflow-hidden rounded-md bg-dark-bg-elevated border border-dark-border-subtle shadow-lg focus:outline-none">
                  <div className="px-2 py-1.5 border-b border-dark-border-subtle">
                    <span className="text-xxs font-medium text-dark-text-muted uppercase tracking-wider">Projects</span>
                  </div>
                  {projects.map((project) => (
                    <Listbox.Option
                      key={project.id}
                      value={project.id}
                      className={({ active }) =>
                        cn(
                          'relative cursor-pointer select-none py-2 pl-8 pr-4 text-sm',
                          active ? 'bg-dark-bg-tertiary text-dark-text-primary' : 'text-dark-text-secondary'
                        )
                      }
                    >
                      {({ selected }) => (
                        <>
                          <span className={cn('block truncate', selected ? 'font-medium text-dark-text-primary' : '')}>
                            {project.name}
                          </span>
                          {selected && (
                            <span className="absolute inset-y-0 left-0 flex items-center pl-2 text-accent-blue">
                              <CheckIcon className="h-4 w-4" aria-hidden="true" />
                            </span>
                          )}
                        </>
                      )}
                    </Listbox.Option>
                  ))}
                </Listbox.Options>
              </Transition>
            </div>
          </Listbox>

          {/* Environment Pills */}
          {environments.length > 0 && (
            <div className="mt-2 flex flex-col gap-1">
              {environments.slice(0, 3).map((env) => (
                <button
                  key={env.id}
                  onClick={() => onSelectEnvironment(env.id)}
                  className={cn(
                    'w-full h-1.5 rounded-full transition-all',
                    selectedEnvironment?.id === env.id
                      ? 'opacity-100'
                      : 'opacity-30 hover:opacity-60'
                  )}
                  style={{ backgroundColor: env.color }}
                  title={env.name}
                />
              ))}
            </div>
          )}
        </div>
      )}

      {/* Navigation */}
      <nav className="flex-1 px-2 py-3">
        <ul className="space-y-1">
          {navigation.map((item) => {
            const isActive = location.pathname === item.href ||
              (item.href !== '/' && location.pathname.startsWith(item.href));

            return (
              <li key={item.name}>
                <Link
                  to={item.href}
                  className={cn(
                    'group relative flex items-center justify-center p-2 rounded-md transition-colors',
                    isActive
                      ? 'bg-dark-bg-tertiary text-dark-text-primary'
                      : 'text-dark-text-muted hover:text-dark-text-primary hover:bg-dark-bg-tertiary'
                  )}
                >
                  {isActive && (
                    <div className="absolute left-0 top-1/2 -translate-y-1/2 w-0.5 h-4 bg-accent-blue rounded-r" />
                  )}
                  <item.icon className="h-5 w-5" aria-hidden="true" />
                  {/* Tooltip */}
                  <div className="absolute left-full ml-2 px-2 py-1 bg-dark-bg-elevated text-dark-text-primary text-xs rounded whitespace-nowrap opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none z-50 border border-dark-border-subtle">
                    {item.name}
                  </div>
                </Link>
              </li>
            );
          })}
        </ul>
      </nav>

      {/* User */}
      <div className="px-2 py-3 border-t border-dark-border-subtle">
        <div className="group relative flex items-center justify-center">
          <button className="p-1.5 rounded-md hover:bg-dark-bg-tertiary transition-colors">
            {user.avatarUrl ? (
              <img
                src={user.avatarUrl}
                alt=""
                className="h-6 w-6 rounded-full"
              />
            ) : (
              <div className="h-6 w-6 rounded-full bg-accent-blue flex items-center justify-center text-white text-xs font-medium">
                {user.name?.charAt(0) || user.email.charAt(0).toUpperCase()}
              </div>
            )}
          </button>
          {/* User Menu Tooltip */}
          <div className="absolute left-full ml-2 p-2 bg-dark-bg-elevated rounded-md border border-dark-border-subtle opacity-0 group-hover:opacity-100 transition-opacity pointer-events-none group-hover:pointer-events-auto z-50 w-48">
            <div className="mb-2">
              <p className="text-sm font-medium text-dark-text-primary truncate">
                {user.name || user.email}
              </p>
              <p className="text-xs text-dark-text-muted truncate">{user.email}</p>
            </div>
            <button
              onClick={onLogout}
              className="w-full flex items-center gap-2 px-2 py-1.5 text-xs text-dark-text-secondary hover:text-dark-text-primary hover:bg-dark-bg-tertiary rounded transition-colors"
            >
              <ArrowRightOnRectangleIcon className="h-4 w-4" />
              Sign out
            </button>
          </div>
        </div>
      </div>
    </div>
  );
}
