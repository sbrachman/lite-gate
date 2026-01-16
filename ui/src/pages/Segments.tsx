import { useEffect, useState } from 'react';
import { PlusIcon, UsersIcon } from '@heroicons/react/24/outline';
import toast from 'react-hot-toast';
import { projects, segments } from '../services/api';
import type { Project, Segment } from '../types';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { clsx } from 'clsx';

export default function Segments() {
  const [projectList, setProjectList] = useState<Project[]>([]);
  const [selectedProject, setSelectedProject] = useState<string | null>(null);
  const [segmentList, setSegmentList] = useState<Segment[]>([]);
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

    const loadSegments = async () => {
      try {
        const data = await segments.list(selectedProject);
        setSegmentList(data || []);
      } catch (error) {
        console.error('Failed to load segments:', error);
      }
    };
    loadSegments();
  }, [selectedProject]);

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
          <h1 className="text-2xl font-bold tracking-tight text-gray-900">Segments</h1>
          <p className="mt-1 text-sm text-gray-500">
            Define reusable user groups for detailed targeting rules.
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
            New Segment
          </Button>
        </div>
      </div>

      {segmentList.length === 0 ? (
        <Card className="py-16 p-6">
          <div className="text-center">
            <UsersIcon className="mx-auto h-12 w-12 text-gray-300" />
            <h3 className="mt-2 text-sm font-semibold text-gray-900">No segments found</h3>
            <p className="mt-1 text-sm text-gray-500">
              Create segments to target specific user groups based on their attributes.
            </p>
            <div className="mt-6">
              <Button onClick={() => setShowCreateModal(true)} variant="secondary">
                <PlusIcon className="-ml-1 mr-2 h-5 w-5" />
                New Segment
              </Button>
            </div>
          </div>
        </Card>
      ) : (
        <Card className="overflow-hidden">
          <ul className="divide-y divide-gray-100">
            {segmentList.map((segment) => (
              <li key={segment.id} className="group hover:bg-gray-50/50 transition-colors">
                <div className="px-6 py-5">
                  <div className="flex items-center justify-between">
                    <div>
                      <div className="flex items-center gap-3">
                        <p className="text-sm font-semibold text-gray-900 group-hover:text-primary-600 transition-colors">
                          {segment.name}
                        </p>
                        <Badge variant="neutral" className="text-[10px] font-mono font-bold tracking-wider uppercase">
                          {segment.key}
                        </Badge>
                      </div>
                      {segment.description && (
                        <p className="mt-1 text-sm text-gray-500">{segment.description}</p>
                      )}
                    </div>
                    <div className="text-xs font-semibold text-gray-400 bg-gray-100 px-2 py-1 rounded-md">
                      {(segment.rules || []).length} rule{(segment.rules || []).length !== 1 ? 's' : ''}
                    </div>
                  </div>
                  {segment.rules && segment.rules.length > 0 && (
                    <div className="mt-4 flex flex-wrap gap-2">
                      {segment.rules.map((rule) => (
                        <code
                          key={rule.id}
                          className="text-xs bg-primary-50 text-primary-700 px-2.5 py-1 rounded border border-primary-100 font-mono shadow-sm"
                        >
                          {rule.condition}
                        </code>
                      ))}
                    </div>
                  )}
                </div>
              </li>
            ))}
          </ul>
        </Card>
      )}

      {/* Create Segment Modal */}
      {showCreateModal && selectedProject && (
        <CreateSegmentModal
          projectId={selectedProject}
          onClose={() => setShowCreateModal(false)}
          onCreated={(segment) => {
            setSegmentList([segment, ...segmentList]);
            setShowCreateModal(false);
            toast.success('Segment created successfully');
          }}
        />
      )}
    </div>
  );
}

function CreateSegmentModal({
  projectId,
  onClose,
  onCreated,
}: {
  projectId: string;
  onClose: () => void;
  onCreated: (segment: Segment) => void;
}) {
  const [name, setName] = useState('');
  const [key, setKey] = useState('');
  const [description, setDescription] = useState('');
  const [condition, setCondition] = useState('');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);

    try {
      const segment = await segments.create(projectId, {
        name,
        key: key || name.toLowerCase().replace(/\s+/g, '-'),
        description,
        rules: condition ? [{ condition }] : [],
      });
      onCreated(segment);
    } catch (error) {
      toast.error('Failed to create segment');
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
                Create Segment
              </h3>
              <div className="space-y-5">
                <Input
                  label="Name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  required
                  placeholder="e.g. Beta Testers"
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
                    placeholder="Describe the purpose of this segment..."
                  />
                </div>
                <div className="space-y-1">
                  <label className="block text-sm font-semibold text-gray-700">
                    Condition
                  </label>
                  <textarea
                    value={condition}
                    onChange={(e) => setCondition(e.target.value)}
                    rows={3}
                    placeholder='user.tier == "beta" OR user.email.endsWith("@company.com")'
                    className="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono"
                  />
                  <p className="mt-1 text-xs text-gray-500">
                    Use CEL (Common Expression Language) syntax for rules.
                  </p>
                </div>
              </div>
            </div>
            <div className="bg-gray-50 px-4 py-3 sm:flex sm:flex-row-reverse sm:px-6">
              <Button
                type="submit"
                isLoading={loading}
                className="w-full sm:ml-3 sm:w-auto"
              >
                Create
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
