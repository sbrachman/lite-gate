import { useEffect, useState } from 'react';
import { PlusIcon, UsersIcon, TrashIcon, BeakerIcon } from '@heroicons/react/24/outline';
import toast from 'react-hot-toast';
import { segments } from '../services/api';
import type { Segment } from '../types';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import ConditionBuilder from '../components/ConditionBuilder';
import EvaluationModal from '../components/EvaluationModal';
import { useProject } from '../contexts/ProjectContext';


export default function Segments() {
  const { selectedProject, loading: projectLoading } = useProject();
  const [segmentList, setSegmentList] = useState<Segment[]>([]);
  const [loading, setLoading] = useState(true);
  const [showModal, setShowModal] = useState(false);
  const [editingSegment, setEditingSegment] = useState<Segment | null>(null);
  const [showTestModal, setShowTestModal] = useState(false);
  const [testingSegment, setTestingSegment] = useState<Segment | null>(null);

  useEffect(() => {
    if (!selectedProject) {
      setSegmentList([]);
      setLoading(false);
      return;
    }

    const loadSegments = async () => {
      setLoading(true);
      try {
        const data = await segments.list(selectedProject.id);
        setSegmentList(data || []);
      } catch (error) {
        console.error('Failed to load segments:', error);
      } finally {
        setLoading(false);
      }
    };
    loadSegments();
  }, [selectedProject]);

  const handleDelete = async (segment: Segment) => {
    if (!confirm(`Are you sure you want to delete segment "${segment.name}"?`)) return;
    try {
      await segments.delete(segment.id);
      setSegmentList(segmentList.filter(s => s.id !== segment.id));
      toast.success('Segment deleted');
    } catch (error) {
      toast.error('Failed to delete segment');
    }
  };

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
          <h1 className="text-2xl font-bold tracking-tight text-dark-text-primary font-mono">Segments</h1>
          <p className="mt-1 text-sm text-dark-text-secondary">
            Define reusable user groups for detailed targeting rules.
          </p>
        </div>
        <div className="flex items-center gap-3">
          <Button onClick={() => setShowModal(true)}>
            <PlusIcon className="-ml-1 mr-2 h-4 w-4" />
            New Segment
          </Button>
        </div>
      </div>

      {segmentList.length === 0 ? (
        <Card className="py-16 p-6">
          <div className="text-center">
            <div className="mx-auto h-12 w-12 rounded-full bg-dark-bg-tertiary flex items-center justify-center mb-4">
              <UsersIcon className="h-6 w-6 text-dark-text-muted" />
            </div>
            <h3 className="text-sm font-medium text-dark-text-primary">No segments found</h3>
            <p className="mt-1 text-sm text-dark-text-muted">
              Create segments to target specific user groups based on their attributes.
            </p>
            <div className="mt-6">
              <Button onClick={() => setShowModal(true)} variant="secondary">
                <PlusIcon className="-ml-1 mr-2 h-4 w-4" />
                New Segment
              </Button>
            </div>
          </div>
        </Card>
      ) : (
        <Card className="overflow-hidden">
          <ul className="divide-y divide-dark-border-subtle">
            {segmentList.map((segment) => (
              <li key={segment.id} className="group hover:bg-dark-bg-tertiary transition-colors">
                <div className="px-5 py-4">
                  <div className="flex items-center justify-between">
                    <div>
                      <div className="flex items-center gap-3">
                        <p className="text-sm font-medium text-dark-text-primary group-hover:text-accent-blue transition-colors">
                          {segment.name}
                        </p>
                        <Badge variant="neutral" size="sm" className="font-mono">
                          {segment.key}
                        </Badge>
                      </div>
                      {segment.description && (
                        <p className="mt-1 text-sm text-dark-text-muted">{segment.description}</p>
                      )}
                    </div>
                    <div className="flex items-center gap-3">
                      <Badge variant="neutral" size="sm">
                        {(segment.rules || []).length} rule{(segment.rules || []).length !== 1 ? 's' : ''}
                      </Badge>
                      <div className="flex items-center gap-1">
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => {
                            setTestingSegment(segment);
                            setShowTestModal(true);
                          }}
                        >
                          <BeakerIcon className="h-4 w-4 mr-1 text-accent-purple" />
                          Test
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={() => {
                            setEditingSegment(segment);
                            setShowModal(true);
                          }}
                        >
                          Edit
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-accent-red hover:bg-accent-red/10"
                          onClick={() => handleDelete(segment)}
                        >
                          <TrashIcon className="h-4 w-4" />
                        </Button>
                      </div>
                    </div>
                  </div>
                  {segment.rules && segment.rules.length > 0 && (
                    <div className="mt-3 flex flex-wrap gap-2">
                      {segment.rules.map((rule) => (
                        <code
                          key={rule.id}
                          className="text-xs bg-accent-purple/10 text-accent-purple px-2.5 py-1 rounded border border-accent-purple/20 font-mono"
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

      {/* Segment Modal (Create/Edit) */}
      {showModal && selectedProject && (
        <SegmentModal
          projectId={selectedProject.id}
          segment={editingSegment}
          onClose={() => {
            setShowModal(false);
            setEditingSegment(null);
          }}
          onSaved={(segment) => {
            if (editingSegment) {
              setSegmentList(segmentList.map(s => s.id === segment.id ? segment : s));
              toast.success('Segment updated successfully');
            } else {
              setSegmentList([segment, ...segmentList]);
              toast.success('Segment created successfully');
            }
            setShowModal(false);
            setEditingSegment(null);
          }}
        />
      )}

      {showTestModal && testingSegment && (
        <EvaluationModal
          isOpen={showTestModal}
          onClose={() => {
            setShowTestModal(false);
            setTestingSegment(null);
          }}
          target={{
            type: 'segment',
            id: testingSegment.id,
            name: testingSegment.name
          }}
        />
      )}
    </div>
  );
}

function SegmentModal({
  projectId,
  segment,
  onClose,
  onSaved,
}: {
  projectId: string;
  segment: Segment | null;
  onClose: () => void;
  onSaved: (segment: Segment) => void;
}) {
  const [name, setName] = useState(segment?.name || '');
  const [key, setKey] = useState(segment?.key || '');
  const [description, setDescription] = useState(segment?.description || '');
  const [condition, setCondition] = useState(segment?.rules?.[0]?.condition || '');
  const [loading, setLoading] = useState(false);

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    setLoading(true);

    try {
      let savedSegment: Segment;
      const data: any = {
        name,
        key: key || name.toLowerCase().replace(/\s+/g, '-'),
        description,
        rules: condition ? [{ condition }] : [],
      };

      if (segment) {
        savedSegment = await segments.update(segment.id, data);
      } else {
        savedSegment = await segments.create(projectId, data);
      }
      onSaved(savedSegment);
    } catch (error) {
      toast.error(`Failed to ${segment ? 'update' : 'create'} segment`);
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
                {segment ? 'Edit Segment' : 'Create Segment'}
              </h3>
              <div className="space-y-4">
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
                  placeholder={name.toLowerCase().replace(/\s+/g, '-') || 'auto-generated-from-name'}
                  helperText="URL-safe identifier. Auto-generated from name if empty."
                  disabled={!!segment}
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
                    placeholder="Describe the purpose of this segment..."
                  />
                </div>

                <div className="space-y-1.5">
                  <label className="block text-xs font-medium text-dark-text-secondary">
                    Targeting Conditions
                  </label>
                  <ConditionBuilder
                    onChange={(cel) => setCondition(cel)}
                  />
                  {condition && (
                    <div className="mt-2 p-3 bg-dark-bg-tertiary rounded-md border border-dark-border-subtle">
                      <p className="text-[10px] font-medium text-dark-text-muted uppercase tracking-wider mb-1">Generated Expression</p>
                      <code className="text-xs text-accent-blue font-mono break-all">{condition}</code>
                    </div>
                  )}
                </div>
              </div>
            </div>
            <div className="bg-dark-bg-primary px-6 py-4 flex flex-row-reverse gap-3 border-t border-dark-border-subtle">
              <Button type="submit" isLoading={loading}>
                {segment ? 'Save Changes' : 'Create Segment'}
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
