import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { FlagIcon, UsersIcon, FolderIcon, ArrowRightIcon } from '@heroicons/react/24/outline';
import { flags, segments } from '../services/api';
import type { Flag, Segment } from '../types';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';
import { useProject } from '../contexts/ProjectContext';

function cn(...inputs: any[]) {
  return twMerge(clsx(inputs));
}

export default function Dashboard() {
  const { projects, selectedProject, loading: projectLoading } = useProject();
  const [flagList, setFlagList] = useState<Flag[]>([]);
  const [segmentList, setSegmentList] = useState<Segment[]>([]);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    if (!selectedProject) {
      setFlagList([]);
      setSegmentList([]);
      setLoading(false);
      return;
    }

    const loadData = async () => {
      setLoading(true);
      try {
        const [flagData, segmentData] = await Promise.all([
          flags.list(selectedProject.id),
          segments.list(selectedProject.id),
        ]);
        setFlagList(flagData || []);
        setSegmentList(segmentData || []);
      } catch (error) {
        console.error('Failed to load data:', error);
      } finally {
        setLoading(false);
      }
    };
    loadData();
  }, [selectedProject]);

  if (projectLoading || loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-accent-blue" />
      </div>
    );
  }

  const stats = [
    { name: 'Projects', value: projects.length, icon: FolderIcon, color: 'text-accent-blue', bg: 'bg-accent-blue/10', href: '/settings' },
    { name: 'Feature Flags', value: flagList.length, icon: FlagIcon, color: 'text-accent-green', bg: 'bg-accent-green/10', href: '/flags' },
    { name: 'Segments', value: segmentList.length, icon: UsersIcon, color: 'text-accent-purple', bg: 'bg-accent-purple/10', href: '/segments' },
  ];

  return (
    <div className="space-y-8">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-dark-text-primary font-mono">Dashboard</h1>
          <p className="mt-1 text-sm text-dark-text-secondary">
            Welcome back! Here's what's happening in your projects.
          </p>
        </div>
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-1 gap-4 sm:grid-cols-2 lg:grid-cols-3" data-testid="stats-grid">
        {stats.map((stat) => (
          <Card
            key={stat.name}
            as={Link}
            to={stat.href}
            className="p-5 transition-all hover:border-dark-border-medium cursor-pointer group"
          >
            <div className="flex items-center gap-4">
              <div className={cn("p-3 rounded-md transition-colors", stat.bg)}>
                <stat.icon className={cn("h-5 w-5", stat.color)} />
              </div>
              <div>
                <p className="text-xs font-medium text-dark-text-muted uppercase tracking-wider">{stat.name}</p>
                <p className="text-3xl font-bold text-dark-text-primary font-mono">{stat.value}</p>
              </div>
            </div>
          </Card>
        ))}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Recent Flags */}
        <div className="lg:col-span-2 space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-medium text-dark-text-secondary uppercase tracking-wider">Recent Flags</h2>
            <Button as={Link} to="/flags" variant="ghost" size="sm">
              View all
            </Button>
          </div>
          <Card className="overflow-hidden">
            {flagList.length === 0 ? (
              <div className="p-12 text-center">
                <div className="mx-auto h-12 w-12 rounded-full bg-dark-bg-tertiary flex items-center justify-center mb-4">
                  <FlagIcon className="h-6 w-6 text-dark-text-muted" />
                </div>
                <h3 className="text-sm font-medium text-dark-text-primary">No flags yet</h3>
                <p className="mt-1 text-sm text-dark-text-muted">Get started by creating your first feature flag.</p>
                <div className="mt-6">
                  <Button as={Link} to="/flags">Create Flag</Button>
                </div>
              </div>
            ) : (
              <ul className="divide-y divide-dark-border-subtle">
                {flagList.slice(0, 5).map((flag) => (
                  <li key={flag.id} className="group hover:bg-dark-bg-tertiary transition-colors">
                    <Link to={`/flags/${flag.id}`} className="block px-4 py-3">
                      <div className="flex items-center justify-between">
                        <div className="flex-1 min-w-0 pr-4">
                          <p className="text-sm font-medium text-dark-text-primary group-hover:text-accent-blue transition-colors">
                            {flag.name}
                          </p>
                          <p className="text-xs text-dark-text-muted mt-0.5 font-mono">{flag.key}</p>
                        </div>
                        <div className="flex items-center gap-3">
                          <Badge variant="neutral" size="sm" className="font-mono uppercase">
                            {flag.type}
                          </Badge>
                          <ArrowRightIcon className="h-4 w-4 text-dark-text-muted group-hover:text-dark-text-secondary group-hover:translate-x-0.5 transition-all" />
                        </div>
                      </div>
                    </Link>
                  </li>
                ))}
              </ul>
            )}
          </Card>
        </div>

        {/* Quick Actions */}
        <div className="space-y-4" data-testid="quick-actions">
          <h2 className="text-sm font-medium text-dark-text-secondary uppercase tracking-wider">Quick Actions</h2>
          <div className="space-y-2">
            <Card
              as={Link}
              to="/flags"
              className="p-4 flex items-center gap-4 hover:border-accent-blue/30 transition-all group"
            >
              <div className="p-2 bg-accent-blue/10 rounded-md group-hover:bg-accent-blue/20 transition-colors">
                <FlagIcon className="h-5 w-5 text-accent-blue" />
              </div>
              <div>
                <p className="text-sm font-medium text-dark-text-primary">Flags</p>
                <p className="text-xs text-dark-text-muted">Configure feature flags</p>
              </div>
            </Card>

            <Card
              as={Link}
              to="/segments"
              className="p-4 flex items-center gap-4 hover:border-accent-purple/30 transition-all group"
            >
              <div className="p-2 bg-accent-purple/10 rounded-md group-hover:bg-accent-purple/20 transition-colors">
                <UsersIcon className="h-5 w-5 text-accent-purple" />
              </div>
              <div>
                <p className="text-sm font-medium text-dark-text-primary">Segments</p>
                <p className="text-xs text-dark-text-muted">Manage user groups</p>
              </div>
            </Card>

            <Card
              as={Link}
              to="/settings"
              className="p-4 flex items-center gap-4 hover:border-dark-border-medium transition-all group"
            >
              <div className="p-2 bg-dark-bg-tertiary rounded-md group-hover:bg-dark-bg-elevated transition-colors">
                <FolderIcon className="h-5 w-5 text-dark-text-secondary" />
              </div>
              <div>
                <p className="text-sm font-medium text-dark-text-primary">Settings</p>
                <p className="text-xs text-dark-text-muted">Project configuration</p>
              </div>
            </Card>
          </div>
        </div>
      </div>
    </div>
  );
}
