import { useEffect, useState } from 'react';
import { ClipboardIcon, ArrowPathIcon, PlusIcon, FolderIcon } from '@heroicons/react/24/outline';
import toast from 'react-hot-toast';
import { projects, environments, organizations } from '../services/api';
import type { Project, Environment, Organization } from '../types';
import { Card } from '../components/ui/Card';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { Badge } from '../components/ui/Badge';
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

  const handleCreateProject = async (name: string, key: string) => {
    if (organizationList.length === 0) {
      toast.error('No organization found');
      return;
    }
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
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-accent-blue" />
      </div>
    );
  }

  const currentProject = projectList.find((p) => p.id === selectedProject);

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-bold tracking-tight text-dark-text-primary font-mono">Settings</h1>
        <p className="mt-1 text-sm text-dark-text-secondary">
          Manage your projects, environments, and SDK keys.
        </p>
      </div>

      {/* Organization Management */}
      {organizationList.length > 0 && (
        <Card className="p-6">
          <div className="flex items-center justify-between mb-4">
            <h2 className="text-lg font-bold text-dark-text-primary font-mono">Organization</h2>
          </div>
          <div className="bg-dark-bg-tertiary rounded-md p-4 mb-4 border border-dark-border-subtle">
            <div className="flex items-center gap-4">
              <div className="w-12 h-12 bg-accent-blue/20 rounded-md flex items-center justify-center text-accent-blue text-xl font-bold font-mono">
                {organizationList[0].name.charAt(0).toUpperCase()}
              </div>
              <div>
                <p className="text-lg font-bold text-dark-text-primary">{organizationList[0].name}</p>
                <p className="text-sm text-dark-text-muted">
                  Slug: <code className="text-accent-blue font-mono">{organizationList[0].slug}</code>
                  {organizationList[0].isPersonal && (
                    <Badge variant="neutral" size="sm" className="ml-2">Personal</Badge>
                  )}
                </p>
              </div>
            </div>
          </div>
          <p className="text-sm text-dark-text-muted">
            Manage your organization settings, invite team members, and switch between organizations.
          </p>
        </Card>
      )}

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-8">
        {/* Projects sidebar/list */}
        <div className="space-y-4">
          <div className="flex items-center justify-between">
            <h2 className="text-xs font-medium text-dark-text-muted uppercase tracking-wider">Projects</h2>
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
                  "w-full text-left p-4 rounded-md border transition-all group",
                  selectedProject === project.id
                    ? "bg-dark-bg-tertiary border-accent-blue/30 ring-1 ring-accent-blue/20"
                    : "bg-dark-bg-secondary border-dark-border-subtle hover:border-dark-border-medium hover:bg-dark-bg-tertiary"
                )}
              >
                <div className="flex items-center gap-3">
                  <div className={clsx(
                    "p-2 rounded-md transition-colors",
                    selectedProject === project.id ? "bg-accent-blue/20 text-accent-blue" : "bg-dark-bg-elevated text-dark-text-muted group-hover:text-dark-text-secondary"
                  )}>
                    <FolderIcon className="h-4 w-4" />
                  </div>
                  <div>
                    <p className={clsx(
                      "text-sm font-medium",
                      selectedProject === project.id ? "text-dark-text-primary" : "text-dark-text-secondary"
                    )}>{project.name}</p>
                    <p className="text-[10px] text-dark-text-muted font-mono">{project.key}</p>
                  </div>
                </div>
              </button>
            ))}
            {projectList.length === 0 && (
              <div className="p-8 text-center bg-dark-bg-tertiary rounded-md border border-dashed border-dark-border-subtle">
                <p className="text-sm text-dark-text-muted">No projects yet</p>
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
                    <h3 className="text-lg font-bold text-dark-text-primary font-mono">{currentProject.name}</h3>
                    <p className="text-sm text-dark-text-muted">Project identifier: <code className="text-accent-blue font-mono">{currentProject.key}</code></p>
                  </div>
                  <Button variant="secondary" size="sm">Edit Project</Button>
                </div>
              </Card>

              <div className="space-y-4">
                <div className="flex items-center justify-between">
                  <h2 className="text-xs font-medium text-dark-text-muted uppercase tracking-wider">Environments</h2>
                  <Button size="sm" variant="ghost" onClick={() => setShowEnvModal(true)}>
                    <PlusIcon className="h-4 w-4 mr-1" />
                    Add Environment
                  </Button>
                </div>

                <div className="grid gap-4">
                  {envList.map((env) => (
                    <Card key={env.id} className="p-0 overflow-hidden group">
                      <div className="px-5 py-4 flex flex-col md:flex-row md:items-center justify-between gap-4">
                        <div className="flex items-center gap-4">
                          <div
                            className="w-10 h-10 rounded-md flex items-center justify-center"
                            style={{ backgroundColor: `${env.color}20` }}
                          >
                            <div className="w-3 h-3 rounded-full" style={{ backgroundColor: env.color }} />
                          </div>
                          <div>
                            <p className="text-sm font-medium text-dark-text-primary">{env.name}</p>
                            <p className="text-xs text-dark-text-muted font-mono uppercase">{env.key}</p>
                          </div>
                        </div>

                        <div className="flex-1 max-w-lg">
                          <div className="flex items-center gap-2 p-1.5 bg-dark-bg-tertiary rounded-md border border-dark-border-subtle group-hover:border-dark-border-medium transition-colors">
                            <code className="flex-1 text-[11px] font-mono text-dark-text-secondary px-2 truncate">
                              {env.rawSdkKey || env.sdkKey}
                            </code>
                            <div className="flex items-center gap-1">
                              <button
                                onClick={() => copyToClipboard(env.sdkKey)}
                                className="p-1.5 text-dark-text-muted hover:text-accent-blue hover:bg-accent-blue/10 rounded transition-colors"
                                title="Copy SDK Key"
                              >
                                <ClipboardIcon className="h-4 w-4" />
                              </button>
                              <button
                                onClick={() => handleRotateKey(env.id)}
                                className="p-1.5 text-dark-text-muted hover:text-accent-red hover:bg-accent-red/10 rounded transition-colors"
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

                  {envList.length === 0 && (
                    <div className="p-8 text-center bg-dark-bg-tertiary rounded-md border border-dashed border-dark-border-subtle">
                      <p className="text-sm text-dark-text-muted">No environments yet</p>
                      <Button
                        variant="secondary"
                        size="sm"
                        onClick={() => setShowEnvModal(true)}
                        className="mt-4"
                      >
                        <PlusIcon className="h-4 w-4 mr-1" />
                        Create Environment
                      </Button>
                    </div>
                  )}
                </div>
              </div>
            </>
          ) : (
            <Card className="p-20 text-center">
              <div className="mx-auto w-16 h-16 bg-dark-bg-tertiary rounded-full flex items-center justify-center mb-4">
                <FolderIcon className="h-8 w-8 text-dark-text-muted" />
              </div>
              <h3 className="text-lg font-bold text-dark-text-primary">Select a project</h3>
              <p className="text-sm text-dark-text-muted max-w-xs mx-auto mt-1">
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
  const [color, setColor] = useState('#3b82f6');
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

  const presetColors = [
    '#22c55e', // green
    '#3b82f6', // blue
    '#f59e0b', // amber
    '#ef4444', // red
    '#8b5cf6', // purple
    '#ec4899', // pink
  ];

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
        <div className="fixed inset-0 bg-black/80 backdrop-blur-sm" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-md bg-dark-bg-secondary border border-dark-border-subtle text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
          <form onSubmit={handleSubmit}>
            <div className="px-6 py-5">
              <h3 className="text-lg font-bold text-dark-text-primary mb-6 font-mono">
                Create Environment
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
                  placeholder={name.toLowerCase().replace(/\s+/g, '-') || 'auto-generated-from-name'}
                  helperText="URL-safe identifier. Auto-generated from name if empty."
                />
                <div className="space-y-1.5">
                  <label className="block text-xs font-medium text-dark-text-secondary">
                    Environment Color
                  </label>
                  <div className="flex items-center gap-3">
                    <div className="flex gap-2">
                      {presetColors.map((presetColor) => (
                        <button
                          key={presetColor}
                          type="button"
                          onClick={() => setColor(presetColor)}
                          className={clsx(
                            "w-8 h-8 rounded-md transition-all",
                            color === presetColor ? "ring-2 ring-offset-2 ring-offset-dark-bg-secondary ring-white/50" : "hover:scale-110"
                          )}
                          style={{ backgroundColor: presetColor }}
                        />
                      ))}
                    </div>
                    <input
                      type="color"
                      value={color}
                      onChange={(e) => setColor(e.target.value)}
                      className="h-8 w-8 rounded-md border border-dark-border-subtle cursor-pointer bg-transparent"
                    />
                    <code className="text-xs text-dark-text-muted font-mono">{color.toUpperCase()}</code>
                  </div>
                </div>
              </div>
            </div>
            <div className="bg-dark-bg-primary px-6 py-4 flex flex-row-reverse gap-3 border-t border-dark-border-subtle">
              <Button type="submit" isLoading={loading}>
                Create Environment
              </Button>
              <Button type="button" variant="secondary" onClick={onClose}>
                Cancel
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
        <div className="fixed inset-0 bg-black/80 backdrop-blur-sm" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-md bg-dark-bg-secondary border border-dark-border-subtle text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-lg">
          <form onSubmit={handleSubmit}>
            <div className="px-6 py-5">
              <h3 className="text-lg font-bold text-dark-text-primary mb-6 font-mono">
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
                  placeholder={name.toLowerCase().replace(/\s+/g, '-') || 'auto-generated-from-name'}
                  helperText="URL-safe identifier. Auto-generated from name if empty."
                />
              </div>
            </div>
            <div className="bg-dark-bg-primary px-6 py-4 flex flex-row-reverse gap-3 border-t border-dark-border-subtle">
              <Button type="submit" isLoading={loading}>
                Create Project
              </Button>
              <Button type="button" variant="secondary" onClick={onClose}>
                Cancel
              </Button>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
}
