import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { PlusIcon, MagnifyingGlassIcon, FlagIcon } from '@heroicons/react/24/outline';
import toast from 'react-hot-toast';
import { flags } from '../services/api';
import type { Flag } from '../types';
import { clsx } from 'clsx';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { Toggle } from '../components/ui/Toggle';
import { useProject } from '../contexts/ProjectContext';


export default function Flags() {
  const { selectedProject, environments, selectedEnvironment, selectEnvironment, loading: projectLoading } = useProject();
  const [flagList, setFlagList] = useState<Flag[]>([]);
  const [search, setSearch] = useState('');
  const [loading, setLoading] = useState(true);
  const [showCreateModal, setShowCreateModal] = useState(false);

  const [showDeleted, setShowDeleted] = useState(false);

  useEffect(() => {
    if (!selectedProject) {
      setFlagList([]);
      setLoading(false);
      return;
    }

    const loadFlags = async () => {
      setLoading(true);
      try {
        const data = await flags.list(selectedProject.id, showDeleted);
        setFlagList(data || []);
      } catch (error) {
        console.error('Failed to load flags:', error);
      } finally {
        setLoading(false);
      }
    };
    loadFlags();
  }, [selectedProject, showDeleted]);

  const filteredFlags = flagList.filter(
    (flag) =>
      flag.name.toLowerCase().includes(search.toLowerCase()) ||
      flag.key.toLowerCase().includes(search.toLowerCase())
  );

  if (projectLoading || loading) {
    return (
      <div className="flex items-center justify-center h-64">
        <div className="animate-spin rounded-full h-8 w-8 border-b-2 border-accent-blue" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
        <div>
          <h1 className="text-2xl font-bold tracking-tight text-dark-text-primary font-mono">Feature Flags</h1>
          <p className="mt-1 text-sm text-dark-text-secondary">
            Manage your feature flags and targeting rules
          </p>
        </div>
        <div className="flex items-center gap-3">
          <Button onClick={() => setShowCreateModal(true)}>
            <PlusIcon className="-ml-1 mr-2 h-4 w-4" />
            New Flag
          </Button>
        </div>
      </div>

      <Card>
        <div className="p-4 border-b border-dark-border-subtle flex flex-col sm:flex-row gap-4 items-center justify-between">
          <div className="relative w-full sm:w-72">
            <div className="absolute inset-y-0 left-0 pl-3 flex items-center pointer-events-none">
              <MagnifyingGlassIcon className="h-4 w-4 text-dark-text-muted" />
            </div>
            <input
              type="text"
              placeholder="Search flags..."
              value={search}
              onChange={(e) => setSearch(e.target.value)}
              className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary pl-9 pr-3 text-sm text-dark-text-primary placeholder:text-dark-text-muted focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
            />
          </div>

          {environments.length > 0 && (
            <div className="flex space-x-1 bg-dark-bg-tertiary p-1 rounded-md">
              {environments.map((env) => (
                <button
                  key={env.id}
                  onClick={() => selectEnvironment(env.id)}
                  className={clsx(
                    'px-3 py-1.5 text-xs font-medium rounded transition-colors flex items-center gap-1.5',
                    selectedEnvironment?.id === env.id
                      ? 'bg-dark-bg-secondary text-dark-text-primary'
                      : 'text-dark-text-muted hover:text-dark-text-secondary'
                  )}
                >
                  <span
                    className="w-2 h-2 rounded-full"
                    style={{ backgroundColor: env.color }}
                  />
                  {env.name}
                </button>
              ))}
            </div>
          )}

          <div className="flex items-center gap-2 border-l border-dark-border-subtle pl-4">
            <Toggle
              checked={showDeleted}
              onChange={setShowDeleted}
              size="sm"
            />
            <span className="text-xs text-dark-text-muted">Show deleted</span>
          </div>
        </div>

        {filteredFlags.length === 0 ? (
          <div className="text-center py-16 p-6">
            <div className="mx-auto h-12 w-12 rounded-full bg-dark-bg-tertiary flex items-center justify-center mb-4">
              <FlagIcon className="h-6 w-6 text-dark-text-muted" />
            </div>
            <h3 className="text-sm font-medium text-dark-text-primary">No flags found</h3>
            <p className="mt-1 text-sm text-dark-text-muted">
              Get started by creating a new feature flag.
            </p>
            <div className="mt-6">
              <Button onClick={() => setShowCreateModal(true)} variant="secondary">
                <PlusIcon className="-ml-1 mr-2 h-4 w-4" />
                New Flag
              </Button>
            </div>
          </div>
        ) : (
          <ul className="divide-y divide-dark-border-subtle">
            {filteredFlags.map((flag) => (
              <li key={flag.id} className="group hover:bg-dark-bg-tertiary transition-colors">
                <div className="px-4 py-3 flex items-center justify-between">
                  <div className="flex-1 min-w-0 pr-4">
                    <div className="flex items-center gap-3">
                      <Link
                        to={`/flags/${flag.id}`}
                        className="text-sm font-medium text-dark-text-primary hover:text-accent-blue transition-colors"
                      >
                        {flag.name}
                      </Link>
                      <Badge variant="neutral" size="sm" className="font-mono">
                        {flag.key}
                      </Badge>
                      {flag.deletedAt && (
                        <Badge variant="error" size="sm">Deleted</Badge>
                      )}
                    </div>
                    {flag.description && (
                      <p className="mt-1 text-sm text-dark-text-muted truncate max-w-2xl">
                        {flag.description}
                      </p>
                    )}
                  </div>
                  <div className="flex items-center gap-3">
                    <Badge variant="neutral" size="sm" className="uppercase font-mono">{flag.type}</Badge>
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
          projectId={selectedProject.id}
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
  const [defaultValue, setDefaultValue] = useState('false');
  const [loading, setLoading] = useState(false);
  const [errorStatus, setErrorStatus] = useState<string | null>(null);

  const handleTypeChange = (newType: typeof type) => {
    setType(newType);
    if (newType === 'boolean') {
      setDefaultValue('false');
    } else if (newType === 'number') {
      setDefaultValue('0');
    } else if (newType === 'json') {
      setDefaultValue('{}');
    } else {
      setDefaultValue('');
    }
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
      const flag = await flags.create(projectId, {
        name,
        key: key || name.toLowerCase().replace(/\s+/g, '-'),
        description,
        type,
        defaultValue: parseValue(defaultValue, type),
      });
      onCreated(flag);
    } catch (error) {
      console.error('Flag creation error:', error);
      setErrorStatus(error instanceof Error ? error.message : 'Failed to create flag.');
    } finally {
      setLoading(false);
    }
  };

  return (
    <div className="fixed inset-0 z-50 overflow-y-auto">
      <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
        <div className="fixed inset-0 bg-black/80 backdrop-blur-sm" onClick={onClose} />
        <div className="relative transform overflow-hidden rounded-md bg-dark-bg-secondary border border-dark-border-subtle text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-xl">
          <form onSubmit={handleSubmit}>
            <div className="px-6 py-5">
              <h3 className="text-lg font-bold text-dark-text-primary mb-6 font-mono">
                Create Feature Flag
              </h3>
              <div className="space-y-4">
                <Input
                  label="Name"
                  name="name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  required
                  placeholder="e.g. New User Experience"
                />
                <Input
                  label="Key"
                  name="key"
                  value={key}
                  onChange={(e) => setKey(e.target.value)}
                  placeholder={name.toLowerCase().replace(/\s+/g, '-') || 'auto-generated-from-name'}
                  helperText="URL-safe identifier. Auto-generated from name if empty."
                />
                <div className="space-y-1.5">
                  <label className="block text-xs font-medium text-dark-text-secondary">
                    Description
                  </label>
                  <textarea
                    value={description}
                    onChange={(e) => setDescription(e.target.value)}
                    rows={2}
                    className="block w-full rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 py-2 text-sm text-dark-text-primary placeholder:text-dark-text-muted focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                    placeholder="Optional description of this flag's purpose"
                  />
                </div>
                <div>
                  <label htmlFor="flag-type" className="block text-xs font-medium text-dark-text-secondary mb-1.5">
                    Type
                  </label>
                  <select
                    id="flag-type"
                    name="type"
                    value={type}
                    onChange={(e) => handleTypeChange(e.target.value as typeof type)}
                    className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                  >
                    <option value="boolean">Boolean</option>
                    <option value="string">String</option>
                    <option value="number">Number</option>
                    <option value="json">JSON</option>
                  </select>
                </div>

                <div>
                  <label className="block text-xs font-medium text-dark-text-secondary mb-1.5">
                    Default Value
                  </label>
                  {type === 'boolean' ? (
                    <select
                      value={defaultValue}
                      onChange={(e) => setDefaultValue(e.target.value)}
                      className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                    >
                      <option value="true">true</option>
                      <option value="false">false</option>
                    </select>
                  ) : type === 'json' ? (
                    <textarea
                      value={defaultValue}
                      onChange={(e) => setDefaultValue(e.target.value)}
                      placeholder='{"key": "value"}'
                      rows={4}
                      className="block w-full rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 py-2 text-sm text-dark-text-primary font-mono placeholder:text-dark-text-muted focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                    />
                  ) : (
                    <input
                      type={type === 'number' ? 'number' : 'text'}
                      name="defaultValue"
                      value={defaultValue}
                      onChange={(e) => setDefaultValue(e.target.value)}
                      placeholder={type === 'number' ? '0' : 'value'}
                      required
                      className="block w-full h-9 rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 text-sm text-dark-text-primary placeholder:text-dark-text-muted focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                    />
                  )}
                </div>
              </div>

              {errorStatus && (
                <div className="mt-4 p-3 bg-accent-red/10 border border-accent-red/20 rounded-md text-sm text-accent-red">
                  {errorStatus}
                </div>
              )}
            </div>
            <div className="bg-dark-bg-primary px-6 py-4 flex flex-row-reverse gap-3 border-t border-dark-border-subtle">
              <Button
                type="submit"
                isLoading={loading}
              >
                Create Flag
              </Button>
              <Button
                type="button"
                variant="secondary"
                onClick={onClose}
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
