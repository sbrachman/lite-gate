import { useEffect, useState, Fragment } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { PlusIcon, MagnifyingGlassIcon, TrashIcon } from '@heroicons/react/24/outline';
import { Dialog, Transition } from '@headlessui/react';
import toast from 'react-hot-toast';
import { projects, flags, environments } from '../services/api';
import type { Project, Flag, Environment } from '../types';
import { clsx } from 'clsx';
import { Button, buttonVariants, buttonSizes } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { twMerge } from 'tailwind-merge';

function cn(...inputs: any[]) {
  return twMerge(clsx(inputs));
}

export default function Flags() {
  const navigate = useNavigate();
  const [projectList, setProjectList] = useState<Project[]>([]);
  const [selectedProject, setSelectedProject] = useState<string | null>(null);
  const [envList, setEnvList] = useState<Environment[]>([]);
  const [selectedEnv, setSelectedEnv] = useState<string | null>(null);
  const [flagList, setFlagList] = useState<Flag[]>([]);
  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(true);
  const [showCreateModal, setShowCreateModal] = useState(false);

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

    const loadEnvs = async () => {
      try {
        const data = await environments.list(selectedProject);
        setEnvList(data || []);
        if (data && data.length > 0) {
          setSelectedEnv(data[0].id);
        }
      } catch (error) {
        console.error('Failed to load environments:', error);
      }
    };
    loadEnvs();
  }, [selectedProject]);

  useEffect(() => {
    if (!selectedProject) return;

    const loadFlags = async () => {
      try {
        const data = await flags.list(selectedProject);
        setFlagList(data || []);
      } catch (error) {
        console.error('Failed to load flags:', error);
      }
    };
    loadFlags();
  }, [selectedProject]);

  const handleToggle = async (flag: Flag, enabled: boolean) => {
    if (!selectedEnv) return;
    try {
      await flags.toggle(flag.id, selectedEnv, enabled);
      toast.success(`Flag ${enabled ? 'enabled' : 'disabled'}`);
    } catch (error) {
      toast.error('Failed to toggle flag');
    }
  };

  const filteredFlags = flagList.filter(
    (flag) =>
      flag.name.toLowerCase().includes(search.toLowerCase()) ||
      flag.key.toLowerCase().includes(search.toLowerCase())
  );

  if (loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-primary-600" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-gray-900">Feature Flags</h1>
          <p className="mt-1 text-sm text-gray-500">
            Manage your feature flags and targeting rules
          </p>
        </div>
        <div className="flex items-center gap-3">
          {projectList.length > 0 && (
            <div className="w-48">
              <select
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
          <Button onClick={() => setShowCreateModal(true)}>
            <PlusIcon className="-ml-1 mr-2 h-5 w-5" />
            New Flag
          </Button>
        </div>
      </div>

      <Card>
        <div className="p-4 border-b border-gray-100 bg-gray-50/50 flex flex-col sm:flex-row gap-4 items-center justify-between">
          <div className="relative w-full sm:w-72">
            <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
              <MagnifyingGlassIcon className="h-4 w-4 text-gray-400" />
            </div>
            <input
              type="text"
              placeholder="Search flags..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="block w-full rounded-md border-0 py-1.5 pl-9 text-gray-900 ring-1 ring-inset ring-gray-300 placeholder:text-gray-400 focus:ring-2 focus:ring-inset focus:ring-primary-600 sm:text-sm sm:leading-6"
            />
          </div>

          {envList.length > 0 && (
            <div className="flex space-x-1 bg-gray-200/50 p-1 rounded-lg">
              {envList.map((env) => (
                <button
                  key={env.id}
                  onClick={() => setSelectedEnv(env.id)}
                  className={clsx(
                    'px-3 py-1.5 text-xs font-medium rounded-md transition-colors',
                    selectedEnv === env.id
                      ? 'bg-white text-gray-900 shadow-sm'
                      : 'text-gray-500 hover:text-gray-700 hover:bg-gray-200/50'
                  )}
                >
                  <span
                    className={clsx("inline-block w-2 h-2 rounded-full mr-1.5")}
                    style={{ backgroundColor: env.color }}
                  />
                  {env.name}
                </button>
              ))}
            </div>
          )}
        </div>

        {filteredFlags.length === 0 ? (
          <div className="text-center py-16 p-6">
            <div className="mx-auto h-12 w-12 text-gray-400">
              <PlusIcon className="h-full w-full opacity-20" />
            </div>
            <h3 className="mt-2 text-sm font-semibold text-gray-900">No flags found</h3>
            <p className="mt-1 text-sm text-gray-500">
              Get started by creating a new feature flag.
            </p>
            <div className="mt-6">
              <Button onClick={() => setShowCreateModal(true)} variant="secondary">
                <PlusIcon className="-ml-1 mr-2 h-5 w-5" />
                New Flag
              </Button>
            </div>
          </div>
        ) : (
          <ul className="divide-y divide-gray-100">
            {filteredFlags.map((flag) => (
              <li key={flag.id} className="group hover:bg-gray-50/50 transition-colors">
                <div className="px-6 py-4 flex items-center justify-between">
                  <div className="flex-1 min-w-0 pr-4">
                    <div className="flex items-center gap-3">
                      <Link
                        to={`/flags/${flag.id}`}
                        className="text-sm font-semibold text-gray-900 hover:text-primary-600"
                      >
                        {flag.name}
                      </Link>
                      <Badge variant="neutral" className="font-mono text-[10px] uppercase tracking-wider">
                        {flag.key}
                      </Badge>
                    </div>
                    {flag.description && (
                      <p className="mt-1 text-sm text-gray-500 truncate max-w-2xl">
                        {flag.description}
                      </p>
                    )}
                  </div>
                  <div className="flex items-center gap-4">
                    <Badge variant="neutral">{flag.type}</Badge>
                    <Button variant="ghost" size="sm" as={Link} to={`/flags/${flag.id}`}>
                      Manage
                    </Button>
                  </div>
                </div>
              </li>
            ))}
          </ul>
        )}
      </Card>

      {/* Create Flag Modal */}
      {showCreateModal && selectedProject && (
        <CreateFlagModal
          projectId={selectedProject}
          onClose={() => setShowCreateModal(false)}
          onCreated={(flag) => {
            setFlagList([flag, ...flagList]);
            setShowCreateModal(false);
            toast.success('Flag created successfully');
          }}
        />
      )}
    </div>
  );
}

interface VariationInput {
  name: string;
  value: string;
}

function CreateFlagModal({
  projectId,
  onClose,
  onCreated,
}: {
  projectId: string;
  onClose: () => void;
  onCreated: (flag: Flag) => void;
}) {
  const [name, setName] = useState('');
  const [key, setKey] = useState('');
  const [description, setDescription] = useState('');
  const [type, setType] = useState<'boolean' | 'string' | 'number' | 'json'>('boolean');
  const [variations, setVariations] = useState<VariationInput[]>([
    { name: 'On', value: 'true' },
    { name: 'Off', value: 'false' },
  ]);
  const [loading, setLoading] = useState(false);
  const [errorStatus, setErrorStatus] = useState<string | null>(null);

  // Update variations when type changes
  const handleTypeChange = (newType: typeof type) => {
    setType(newType);
    if (newType === 'boolean') {
      setVariations([
        { name: 'On', value: 'true' },
        { name: 'Off', value: 'false' },
      ]);
    } else if (newType === 'string') {
      setVariations([
        { name: 'Variation A', value: 'value-a' },
        { name: 'Variation B', value: 'value-b' },
      ]);
    } else if (newType === 'number') {
      setVariations([
        { name: 'Low', value: '10' },
        { name: 'High', value: '100' },
      ]);
    } else {
      setVariations([
        { name: 'Config A', value: '{"enabled": true}' },
        { name: 'Config B', value: '{"enabled": false}' },
      ]);
    }
  };

  const addVariation = () => {
    setVariations([...variations, { name: '', value: '' }]);
  };

  const removeVariation = (index: number) => {
    if (variations.length > 2) {
      setVariations(variations.filter((_, i) => i !== index));
    }
  };

  const updateVariation = (index: number, field: 'name' | 'value', value: string) => {
    const newVariations = [...variations];
    newVariations[index][field] = value;
    setVariations(newVariations);
  };

  const parseValue = (value: string, flagType: typeof type): unknown => {
    if (flagType === 'boolean') {
      return value === 'true';
    } else if (flagType === 'number') {
      return parseFloat(value) || 0;
    } else if (flagType === 'json') {
      try {
        return JSON.parse(value);
      } catch {
        return {};
      }
    }
    return value;
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setErrorStatus(null);
    setLoading(true);

    try {
      const validVariations = variations.filter(v => v.name.trim().length > 0);

      if (validVariations.length < 2) {
        setErrorStatus('Please provide at least 2 variations with names.');
        setLoading(false);
        return;
      }

      const parsedVariations = validVariations.map(v => ({
        name: v.name,
        value: parseValue(v.value, type),
      }));

      const flag = await flags.create(projectId, {
        name,
        key: key || name.toLowerCase().replace(/\s+/g, '-'),
        description,
        type,
        defaultValue: parsedVariations[0]?.value ?? (type === 'boolean' ? false : type === 'number' ? 0 : ''),
        variations: parsedVariations,
      });
      onCreated(flag);
    } catch (error) {
      console.error('Flag creation error:', error);
      setErrorStatus(error instanceof Error ? error.message : 'Failed to create flag. Check console for details.');
    } finally {
      setLoading(false);
    }
  };

  const variationCount = variations.filter(v => v.name.trim().length > 0).length;

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
        <div className="fixed inset-0 bg-gray-500 bg-opacity-75" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-lg bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-xl">
          <form onSubmit={handleSubmit}>
            <div className="bg-white px-4 pb-4 pt-5 sm:p-6 sm:pb-4 max-h-[80vh] overflow-y-auto">
              <h3 className="text-lg font-bold leading-6 text-gray-900 mb-6">
                Create Feature Flag
              </h3>
              <div className="space-y-4">
                <Input
                  label="Name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  required
                  placeholder="e.g. New User Experience"
                />
                <Input
                  label="Key"
                  value={key}
                  onChange={(e) => setKey(e.target.value)}
                  placeholder={name.toLowerCase().replace(/\s+/g, '-')}
                />
                <div className="space-y-1">
                  <label className="block text-sm font-semibold text-gray-700">
                    Description
                  </label>
                  <textarea
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                    rows={2}
                    className="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                  />
                </div>
                <div>
                  <label htmlFor="flag-type" className="block text-sm font-semibold text-gray-700">
                    Type
                  </label>
                  <select
                    id="flag-type"
                    value={type}
                    onChange={(e) => handleTypeChange(e.target.value as typeof type)}
                    className="mt-1 block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                  >
                    <option value="boolean">Boolean</option>
                    <option value="string">String</option>
                    <option value="number">Number</option>
                    <option value="json">JSON</option>
                  </select>
                </div>

                {/* Variations */}
                <div className="mt-6">
                  <div className="flex items-center justify-between mb-2">
                    <label className="block text-sm font-semibold text-gray-700">
                      Variations
                    </label>
                    <button
                      type="button"
                      onClick={addVariation}
                      className="text-xs font-bold text-primary-600 hover:text-primary-700 uppercase tracking-wider"
                    >
                      + Add variation
                    </button>
                  </div>
                  <div className="space-y-2">
                    {variations.map((variation, index) => (
                      <div key={index} className="flex gap-2 items-start">
                        <div className="flex-1">
                          <input
                            type="text"
                            value={variation.name}
                            onChange={(e) => updateVariation(index, 'name', e.target.value)}
                            placeholder="Name"
                            className="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                          />
                        </div>
                        <div className="flex-1">
                          {type === 'json' ? (
                            <textarea
                              value={variation.value}
                              onChange={(e) => updateVariation(index, 'value', e.target.value)}
                              placeholder='{"key": "value"}'
                              rows={1}
                              className="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono text-xs"
                            />
                          ) : type === 'boolean' ? (
                            <select
                              value={variation.value}
                              onChange={(e) => updateVariation(index, 'value', e.target.value)}
                              className="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                            >
                              <option value="true">true</option>
                              <option value="false">false</option>
                            </select>
                          ) : (
                            <input
                              type={type === 'number' ? 'number' : 'text'}
                              value={variation.value}
                              onChange={(e) => updateVariation(index, 'value', e.target.value)}
                              placeholder="Value"
                              className="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm"
                            />
                          )}
                        </div>
                        {variations.length > 2 && (
                          <button
                            type="button"
                            onClick={() => removeVariation(index)}
                            className="text-gray-400 hover:text-red-500 p-2"
                          >
                            <TrashIcon className="h-4 w-4" />
                          </button>
                        )}
                      </div>
                    ))}
                  </div>
                  <p className={cn("mt-2 text-xs", variationCount < 2 ? "text-red-500 font-semibold" : "text-gray-500")}>
                    At least 2 variations are required.
                  </p>
                </div>

                {errorStatus && (
                  <div className="p-3 bg-red-50 border border-red-100 rounded-md text-sm text-red-600">
                    {errorStatus}
                  </div>
                )}
              </div>
            </div>
            <div className="bg-gray-50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6">
              <Button
                type="submit"
                isLoading={loading}
                disabled={variationCount < 2}
                className="w-full sm:ml-3 sm:w-auto"
              >
                Create Flag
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
