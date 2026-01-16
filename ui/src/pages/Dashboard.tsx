import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { FlagIcon, UsersIcon, FolderIcon, ArrowRightIcon } from '@heroicons/react/24/outline';
import { projects, flags, segments } from '../services/api';
import type { Project, Flag, Segment } from '../types';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';

function cn(...inputs: any[]) {
  return twMerge(clsx(inputs));
}

export default function Dashboard() {
  const [projectList, setProjectList] = useState<Project[]>([]);
  const [flagList, setFlagList] = useState<Flag[]>([]);
  const [segmentList, setSegmentList] = useState<Segment[]>([]);
  const [selectedProject, setSelectedProject] = useState<string | null>(null);
  const [loading, setLoading] = useState(true);

  useEffect(() => {
    const loadProjects = async () => {
      try {
        const data = await projects.list();
        setProjectList(data || []);
        if (data && data.length > 0) {
          setSelectedProject(data[0].id);
        }
      } catch (error) {
        console.error('Failed to load projects:', error);
      } finally {
        setLoading(false);
      }
    };
    loadProjects();
  }, []);

  useEffect(() => {
    if (!selectedProject) return;

    const loadData = async () => {
      try {
        const [flagData, segmentData] = await Promise.all([
          flags.list(selectedProject),
          segments.list(selectedProject),
        ]);
        setFlagList(flagData || []);
        setSegmentList(segmentData || []);
      } catch (error) {
        console.error('Failed to load data:', error);
      }
    };
    loadData();
  }, [selectedProject]);

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600" />
      </div>
    );
  }

  const stats = [
    { name: 'Projects', value: projectList.length, icon: FolderIcon, color: 'text-blue-600', bg: 'bg-blue-50' },
    { name: 'Feature Flags', value: flagList.length, icon: FlagIcon, color: 'text-primary-600', bg: 'bg-primary-50' },
    { name: 'Segments', value: segmentList.length, icon: UsersIcon, color: 'text-purple-600', bg: 'bg-purple-50' },
  ];

  return (
    <div className="space-y-8">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-gray-900">Dashboard</h1>
          <p className="mt-1 text-sm text-gray-500">
            Welcome back! Here's what's happening in your projects.
          </p>
        </div>
        {projectList.length > 0 && (
          <div className="w-full sm:w-64">
            <label htmlFor="project-select" className="sr-only">Select Project</label>
            <select
              id="project-select"
              value={selectedProject || ''}
              onChange={(e) => setSelectedProject(e.target.value)}
              className="block w-full rounded-md border-0 py-1.5 pl-3 pr-10 text-gray-900 ring-1 ring-inset ring-gray-300 focus:ring-2 focus:ring-primary-600 sm:text-sm sm:leading-6"
            >
              {projectList.map((project) => (
                <option key={project.id} value={project.id}>
                  {project.name}
                </option>
              ))}
            </select>
          </div>
        )}
      </div>

      {/* Stats Grid */}
      <div className="grid grid-cols-1 gap-6 sm:grid-cols-2 lg:grid-cols-3">
        {stats.map((stat) => (
          <Card key={stat.name} className="p-6 transition-all hover:shadow-md border-transparent hover:border-gray-200">
            <div className="flex items-center gap-4">
              <div className={cn("p-3 rounded-xl", stat.bg)}>
                <stat.icon className={cn("h-6 w-6", stat.color)} />
              </div>
              <div>
                <p className="text-sm font-medium text-gray-500">{stat.name}</p>
                <p className="text-2xl font-bold text-gray-900">{stat.value}</p>
              </div>
            </div>
          </Card>
        ))}
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Recent Flags */}
        <div className="lg:col-span-2 space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-lg font-bold text-gray-900">Recent Flags</h2>
            <Button as={Link} to="/flags" variant="ghost" size="sm">
              View all
            </Button>
          </div>
          <Card className="overflow-hidden">
            {flagList.length === 0 ? (
              <div className="p-12 text-center">
                <FlagIcon className="mx-auto h-12 w-12 text-gray-300" />
                <h3 className="mt-2 text-sm font-semibold text-gray-900">No flags yet</h3>
                <p className="mt-1 text-sm text-gray-500">Get started by creating your first feature flag.</p>
                <div className="mt-6">
                  <Button as={Link} to="/flags">Create Flag</Button>
                </div>
              </div>
            ) : (
              <ul className="divide-y divide-gray-100">
                {flagList.slice(0, 5).map((flag) => (
                  <li key={flag.id} className="group hover:bg-gray-50/50 transition-colors">
                    <Link to={`/flags/${flag.id}`} className="block px-6 py-4">
                      <div className="flex items-center justify-between">
                        <div className="flex-1 min-w-0 pr-4">
                          <p className="text-sm font-semibold text-gray-900 group-hover:text-primary-600 transition-colors">
                            {flag.name}
                          </p>
                          <p className="text-xs text-gray-500 mt-0.5 font-mono">{flag.key}</p>
                        </div>
                        <div className="flex items-center gap-4">
                          <Badge variant="neutral" className="text-[10px] uppercase font-bold tracking-wider">
                            {flag.type}
                          </Badge>
                          <ArrowRightIcon className="h-4 w-4 text-gray-300 group-hover:text-gray-400 group-hover:translate-x-0.5 transition-all" />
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
        <div className="space-y-4">
          <h2 className="text-lg font-bold text-gray-900">Quick Actions</h2>
          <div className="space-y-3">
            <Card
              as={Link}
              to="/flags"
              className="p-4 flex items-center gap-4 hover:border-primary-200 hover:bg-primary-50/30 transition-all group"
            >
              <div className="p-2 bg-primary-100 rounded-lg group-hover:bg-primary-200 transition-colors">
                <FlagIcon className="h-5 w-5 text-primary-600" />
              </div>
              <div>
                <p className="text-sm font-semibold text-gray-900">Flags</p>
                <p className="text-xs text-gray-500">Configure feature flags</p>
              </div>
            </Card>

            <Card
              as={Link}
              to="/segments"
              className="p-4 flex items-center gap-4 hover:border-purple-200 hover:bg-purple-50/30 transition-all group"
            >
              <div className="p-2 bg-purple-100 rounded-lg group-hover:bg-purple-200 transition-colors">
                <UsersIcon className="h-5 w-5 text-purple-600" />
              </div>
              <div>
                <p className="text-sm font-semibold text-gray-900">Segments</p>
                <p className="text-xs text-gray-500">Manage user groups</p>
              </div>
            </Card>

            <Card
              as={Link}
              to="/settings"
              className="p-4 flex items-center gap-4 hover:border-gray-200 hover:bg-gray-50 transition-all group"
            >
              <div className="p-2 bg-gray-100 rounded-lg group-hover:bg-gray-200 transition-colors">
                <FolderIcon className="h-5 w-5 text-gray-600" />
              </div>
              <div>
                <p className="text-sm font-semibold text-gray-900">Settings</p>
                <p className="text-xs text-gray-500">Project configuration</p>
              </div>
            </Card>
          </div>
        </div>
      </div>
    </div>
  );
}
