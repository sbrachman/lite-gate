import { useEffect, useState } from 'react';
import { ClipboardIcon, ArrowPathIcon, PlusIcon, FolderIcon } from '@heroicons/react/24/outline';
import toast from 'react-hot-toast';
import { projects, environments, organizations } from '../services/api';
import type { Project, Environment, Organization } from '../types';
import { Card } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { clsx } from 'clsx';
import { useProject } from '../contexts/ProjectContext';


export default function Settings() {
  const { refreshProjects, refreshEnvironments, selectProject } = useProject();
  const [organizationList, setOrganizationList] = useState<Organization[]>([]);
  const [projectList, setProjectList] = useState<Project[]>([]);
  const [selectedProject, setSelectedProject] = useState<string | null>(null);
  const [envList, setEnvList] = useState<Environment[]>([]);
  const [loading, setLoading] = useState(true);
  const [showProjectModal, setShowProjectModal] = useState(false);
  const [showEnvModal, setShowEnvModal] = useState(false);

  useEffect(() => {
    const loadData = async () => {
      try {
        const [orgs, projs] = await Promise.all([
          organizations.list(),
          projects.list(),
        ]);
        setOrganizationList(orgs || []);
        setProjectList(projs || []);
        if (projs && projs.length > 0) {
          setSelectedProject(projs[0].id);
        }
      } catch (error) {
        console.error('Failed to load data:', error);
      } finally {
        setLoading(false);
      }
    };
    loadData();
  }, []);

  // ... (existing code)

  // Pass organizationId to modal or handle it here
  const handleCreateProject = async (name: string, key: string) => {
    if (organizationList.length === 0) {
      toast.error('No organization found');
      return;
    }
    // Default to first organization for now
    const orgId = organizationList[0].id;

    try {
      const project = await projects.create({
        name,
        key: key || name.toLowerCase().replace(/\s+/g, '-'),
        organizationId: orgId,
      });
      setProjectList([project, ...projectList]);
      setSelectedProject(project.id);
      setShowProjectModal(false);
      toast.success('Project created successfully');

      // Refresh global context so other pages see the new project
      await refreshProjects();
      selectProject(project.id);
    } catch (error) {
      toast.error('Failed to create project');
    }
  };

  useEffect(() => {
    if (!selectedProject) return;

    const loadEnvs = async () => {
      try {
        const data = await environments.list(selectedProject);
        setEnvList(data || []);
      } catch (error) {
        console.error('Failed to load environments:', error);
      }
    };
    loadEnvs();
  }, [selectedProject]);

  const handleRotateKey = async (envId: string) => {
    if (!confirm('Are you sure? This will invalidate the current SDK key immediately.')) return;

    try {
      const updated = await environments.rotateKey(envId);
      setEnvList(envList.map((e) => (e.id === envId ? updated : e)));
      toast.success('SDK key rotated successfully');
    } catch (error) {
      toast.error('Failed to rotate key');
    }
  };

  const copyToClipboard = (text: string) => {
    navigator.clipboard.writeText(text);
    toast.success('SDK Key copied to clipboard');
  };

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600" />
      </div>
    );
  }

  const currentProject = projectList.find((p) => p.id === selectedProject);

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-gray-900">Settings</h1>
        <p className="mt-1 text-sm text-gray-500">
          Manage your projects, environments, and SDK keys.
        </p>
      </div>

      {/* Organization Management */}
      {organizationList.length > 0 && (
        <Card className="p-6">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-lg font-bold text-gray-900">Organization</h2>
          </div>
          <div className="bg-gray-50 rounded-lg p-4 mb-4">
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 bg-primary-100 rounded-xl flex items-center justify-center text-primary-600 text-xl font-bold">
                {organizationList[0].name.charAt(0).toUpperCase()}
              </div>
              <div>
                <p className="text-lg font-bold text-gray-900">{organizationList[0].name}</p>
                <p className="text-sm text-gray-500">
                  Slug: <code className="text-primary-600 font-mono">{organizationList[0].slug}</code>
                  {organizationList[0].isPersonal && (
                    <span className="ml-2 px-2 py-0.5 bg-gray-200 rounded-full text-xs text-gray-600">Personal</span>
                  )}
                </p>
              </div>
            </div>
          </div>
          <p className="text-sm text-gray-500">
            Manage your organization settings, invite team members, and switch between organizations.
          </p>
        </Card>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Projects sidebar/list */}
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-sm font-bold text-gray-400 uppercase tracking-widest">Projects</h2>
            <Button size="sm" variant="ghost" onClick={() => setShowProjectModal(true)} className="h-8 w-8 p-0">
              <PlusIcon className="h-4 w-4" />
            </Button>
          </div>
          <div className="space-y-2">
            {projectList.map((project) => (
              <button
                key={project.id}
                onClick={() => setSelectedProject(project.id)}
                className={clsx(
                  "w-full text-left p-4 rounded-xl border transition-all group",
                  selectedProject === project.id
                    ? "bg-white border-primary-200 shadow-sm ring-1 ring-primary-100"
                    : "bg-gray-50/50 border-gray-100 hover:border-gray-200 hover:bg-gray-50"
                )}
              >
                <div className="flex items-center gap-3">
                  <div className={clsx(
                    "p-2 rounded-lg transition-colors",
                    selectedProject === project.id ? "bg-primary-100 text-primary-600" : "bg-gray-200 text-gray-400 group-hover:bg-gray-300"
                  )}>
                    <FolderIcon className="h-4 w-4" />
                  </div>
                  <div>
                    <p className={clsx(
                      "text-sm font-bold",
                      selectedProject === project.id ? "text-primary-900" : "text-gray-700"
                    )}>{project.name}</p>
                    <p className="text-[10px] text-gray-400 font-mono">{project.key}</p>
                  </div>
                </div>
              </button>
            ))}
            {projectList.length === 0 && (
              <div className="p-8 text-center bg-gray-50 rounded-xl border border-dashed border-gray-200">
                <p className="text-sm text-gray-400">No projects yet</p>
              </div>
            )}
          </div>
        </div>

        {/* Project Details / Environments */}
        <div className="lg:col-span-2 space-y-6">
          {currentProject ? (
            <>
              <Card className="p-6">
                <div className="flex items-center justify-between">
                  <div>
                    <h3 className="text-lg font-bold text-gray-900">{currentProject.name} Details</h3>
                    <p className="text-sm text-gray-500">Project identifier: <code className="text-primary-600 font-bold">{currentProject.key}</code></p>
                  </div>
                  <Button variant="secondary" size="sm">Edit Project</Button>
                </div>
              </Card>

              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <h2 className="text-sm font-bold text-gray-400 uppercase tracking-widest">Environments</h2>
                  <Button size="sm" variant="ghost" onClick={() => setShowEnvModal(true)}>Manage Envs</Button>
                </div>

                <div className="grid gap-4">
                  {envList.map((env) => (
                    <Card key={env.id} className="p-0 overflow-hidden group">
                      <div className="px-6 py-4 flex flex-col md:flex-row md:items-center justify-between gap-4">
                        <div className="flex items-center gap-4">
                          <div
                            className="w-10 h-10 rounded-xl flex items-center justify-center shadow-inner"
                            style={{ backgroundColor: `${env.color}20`, color: env.color }}
                          >
                            <div className="w-3 h-3 rounded-full" style={{ backgroundColor: env.color }} />
                          </div>
                          <div>
                            <p className="text-sm font-bold text-gray-900">{env.name}</p>
                            <p className="text-xs text-gray-400 font-mono uppercase tracking-tighter">{env.key}</p>
                          </div>
                        </div>

                        <div className="flex-1 max-w-lg">
                          <div className="flex items-center gap-2 p-1.5 bg-gray-50 rounded-lg border border-gray-100 group-hover:bg-white group-hover:border-gray-200 transition-all">
                            <code className="flex-1 text-[11px] font-mono text-gray-600 px-2 truncate">
                              {env.rawSdkKey || env.sdkKey}
                            </code>
                            <div className="flex items-center gap-1">
                              <button
                                onClick={() => copyToClipboard(env.sdkKey)}
                                className="p-1.5 text-gray-400 hover:text-primary-600 hover:bg-primary-50 rounded-md transition-all"
                                title="Copy SDK Key"
                              >
                                <ClipboardIcon className="h-4 w-4" />
                              </button>
                              <button
                                onClick={() => handleRotateKey(env.id)}
                                className="p-1.5 text-gray-400 hover:text-red-600 hover:bg-red-50 rounded-md transition-all"
                                title="Rotate Key"
                              >
                                <ArrowPathIcon className="h-4 w-4" />
                              </button>
                            </div>
                          </div>
                        </div>
                      </div>
                    </Card>
                  ))}
                </div>
              </div>
            </>
          ) : (
            <Card className="p-20 text-center">
              <div className="mx-auto w-16 h-16 bg-gray-50 rounded-full flex items-center justify-center mb-4">
                <FolderIcon className="h-8 w-8 text-gray-300" />
              </div>
              <h3 className="text-lg font-bold text-gray-900">Select a project</h3>
              <p className="text-sm text-gray-500 max-w-xs mx-auto mt-1">
                Select a project from the sidebar to view and manage its environments and SDK keys.
              </p>
            </Card>
          )}
        </div>
      </div>

      {/* Create Project Modal */}
      {showProjectModal && (
        <CreateProjectModal
          onClose={() => setShowProjectModal(false)}
          onCreate={handleCreateProject}
        />
      )}

      {showEnvModal && selectedProject && (
        <EnvironmentModal
          projectId={selectedProject}
          onClose={() => setShowEnvModal(false)}
          onCreated={async (env) => {
            setEnvList([...envList, env]);
            // Refresh global context so other pages see the new environment
            await refreshEnvironments();
          }}
        />
      )}
    </div>
  );
}

function EnvironmentModal({
  projectId,
  onClose,
  onCreated,
}: {
  projectId: string;
  onClose: () => void;
  onCreated: (env: Environment) => void;
}) {
  const [name, setName] = useState('');
  const [key, setKey] = useState('');
  const [color, setColor] = useState('#6366f1');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);

    try {
      const env = await environments.create(projectId, {
        name,
        key: key || name.toLowerCase().replace(/\s+/g, '-'),
        color,
      });
      onCreated(env);
      toast.success('Environment created successfully');
      onClose();
    } catch (error) {
      toast.error('Failed to create environment');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
        <div className="fixed inset-0 bg-gray-500 bg-opacity-75" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-lg bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
          <form onSubmit={handleSubmit}>
            <div className="bg-white px-4 pb-4 pt-5 sm:p-6 sm:pb-4">
              <h3 className="text-lg font-bold leading-6 text-gray-900 mb-6">
                Manage Environments
              </h3>
              <div className="space-y-4">
                <Input
                  label="Environment Name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  required
                  placeholder="e.g. Production"
                />
                <Input
                  label="Environment Key"
                  value={key}
                  onChange={(e) => setKey(e.target.value)}
                  placeholder={name.toLowerCase().replace(/\s+/g, '-')}
                />
                <div>
                  <label className="block text-sm font-semibold text-gray-700 mb-2">
                    Brand Color
                  </label>
                  <div className="flex items-center gap-3">
                    <input
                      type="color"
                      value={color}
                      onChange={(e) => setColor(e.target.value)}
                      className="h-10 w-20 p-1 rounded-md border border-gray-300 cursor-pointer"
                    />
                    <code className="text-sm text-gray-500 font-mono">{color.toUpperCase()}</code>
                  </div>
                </div>
              </div>
            </div>
            <div className="bg-gray-50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6">
              <Button
                type="submit"
                isLoading={loading}
                className="w-full sm:ml-3 sm:w-auto"
              >
                Create Environment
              </Button>
              <Button
                type="button"
                variant="secondary"
                onClick={onClose}
                className="mt-3 w-full sm:mt-0 sm:w-auto"
              >
                Close
              </Button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
}

function CreateProjectModal({
  onClose,
  onCreate,
}: {
  onClose: () => void;
  onCreate: (name: string, key: string) => Promise<void>;
}) {
  const [name, setName] = useState('');
  const [key, setKey] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);

    try {
      await onCreate(name, key);
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
        <div className="fixed inset-0 bg-gray-500 bg-opacity-75" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-lg bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
          <form onSubmit={handleSubmit}>
            <div className="bg-white px-4 pb-4 pt-5 sm:p-6 sm:pb-4">
              <h3 className="text-lg font-bold leading-6 text-gray-900 mb-6">
                Create New Project
              </h3>
              <div className="space-y-4">
                <Input
                  label="Project Name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  required
                  placeholder="e.g. My Web App"
                />
                <Input
                  label="Project Key"
                  value={key}
                  onChange={(e) => setKey(e.target.value)}
                  placeholder={name.toLowerCase().replace(/\s+/g, '-')}
                />
              </div>
            </div>
            <div className="bg-gray-50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6">
              <Button
                type="submit"
                isLoading={loading}
                className="w-full sm:ml-3 sm:w-auto"
              >
                Create Project
              </Button>
              <Button
                type="button"
                variant="secondary"
                onClick={onClose}
                className="mt-3 w-full sm:mt-0 sm:w-auto"
              >
                Cancel
              </Button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
}
