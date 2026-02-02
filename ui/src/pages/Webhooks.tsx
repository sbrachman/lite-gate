import { useEffect, useState } from 'react';
import { PlusIcon, TrashIcon, PencilIcon, CheckCircleIcon, XCircleIcon } from '@heroicons/react/24/outline';
import toast from 'react-hot-toast';
import { webhooks } from '../services/api';
import type { Webhook, WebhookDelivery, WebhookEventType } from '../types';
import { Card } from '../components/ui/Card';
import { Badge } from '../components/ui/Badge';
import { Button } from '../components/ui/Button';
import { Input } from '../components/ui/Input';
import { Toggle } from '../components/ui/Toggle';
import { clsx } from 'clsx';
import { useProject } from '../contexts/ProjectContext';

const EVENT_LABELS: Record<WebhookEventType, string> = {
  'flag.created': 'Flag Created',
  'flag.updated': 'Flag Updated',
  'flag.deleted': 'Flag Deleted',
  'flag.toggled': 'Flag Toggled',
  'rule.created': 'Rule Created',
  'rule.updated': 'Rule Updated',
  'rule.deleted': 'Rule Deleted',
};

const ALL_EVENTS: WebhookEventType[] = [
  'flag.created',
  'flag.updated',
  'flag.deleted',
  'flag.toggled',
  'rule.created',
  'rule.updated',
  'rule.deleted',
];

export default function Webhooks() {
  const { selectedProject, loading: projectLoading } = useProject();
  const [webhookList, setWebhookList] = useState<Webhook[]>([]);
  const [loading, setLoading] = useState(true);
  const [showModal, setShowModal] = useState(false);
  const [editingWebhook, setEditingWebhook] = useState<Webhook | null>(null);
  const [selectedWebhook, setSelectedWebhook] = useState<Webhook | null>(null);
  const [deliveries, setDeliveries] = useState<WebhookDelivery[]>([]);

  useEffect(() => {
    if (!selectedProject) {
      setWebhookList([]);
      setLoading(false);
      return;
    }

    const loadWebhooks = async () => {
      setLoading(true);
      try {
        const data = await webhooks.list(selectedProject.id);
        setWebhookList(data || []);
      } catch (err) {
        console.error('Failed to load webhooks:', err);
        toast.error('Failed to load webhooks');
      } finally {
        setLoading(false);
      }
    };
    loadWebhooks();
  }, [selectedProject]);

  useEffect(() => {
    if (!selectedWebhook) {
      setDeliveries([]);
      return;
    }

    const loadDeliveries = async () => {
      try {
        const data = await webhooks.listDeliveries(selectedWebhook.id, 20);
        setDeliveries(data || []);
      } catch (err) {
        console.error('Failed to load deliveries:', err);
      }
    };
    loadDeliveries();
  }, [selectedWebhook]);

  const handleToggleEnabled = async (webhook: Webhook) => {
    try {
      const updated = await webhooks.update(webhook.id, { enabled: !webhook.enabled });
      setWebhookList(webhookList.map(w => w.id === webhook.id ? updated : w));
      toast.success(`Webhook ${updated.enabled ? 'enabled' : 'disabled'}`);
    } catch (err) {
      toast.error('Failed to update webhook');
    }
  };

  const handleDelete = async (webhook: Webhook) => {
    if (!confirm(`Delete webhook "${webhook.name}"?`)) return;
    try {
      await webhooks.delete(webhook.id);
      setWebhookList(webhookList.filter(w => w.id !== webhook.id));
      if (selectedWebhook?.id === webhook.id) {
        setSelectedWebhook(null);
      }
      toast.success('Webhook deleted');
    } catch (err) {
      toast.error('Failed to delete webhook');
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
      {/* Header */}
      <div className="flex items-center justify-between">
        <div>
          <h1 className="text-2xl font-bold text-dark-text-primary font-mono">Webhooks</h1>
          <p className="mt-1 text-sm text-dark-text-secondary">
            Receive HTTP notifications when events occur in your project.
          </p>
        </div>
        <div className="flex items-center gap-4">
          <Button
            onClick={() => {
              setEditingWebhook(null);
              setShowModal(true);
            }}
          >
            <PlusIcon className="-ml-0.5 mr-1.5 h-4 w-4" />
            Add Webhook
          </Button>
        </div>
      </div>

      <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
        {/* Webhook List */}
        <div className="lg:col-span-2">
          <Card>
            <div className="px-5 py-4 border-b border-dark-border-subtle">
              <h2 className="text-sm font-medium text-dark-text-primary">Configured Webhooks</h2>
            </div>
            <div className="divide-y divide-dark-border-subtle">
              {loading ? (
                <div className="p-6 text-center">
                  <div className="animate-spin rounded-full h-6 w-6 border-b-2 border-accent-blue mx-auto" />
                </div>
              ) : webhookList.length === 0 ? (
                <div className="p-6 text-center text-dark-text-muted">
                  No webhooks configured for this project.
                </div>
              ) : (
                webhookList.map((webhook) => (
                  <div
                    key={webhook.id}
                    className={clsx(
                      'p-4 cursor-pointer transition-colors',
                      selectedWebhook?.id === webhook.id ? 'bg-accent-blue/10' : 'hover:bg-dark-bg-tertiary'
                    )}
                    onClick={() => setSelectedWebhook(webhook)}
                  >
                    <div className="flex items-start justify-between">
                      <div className="flex-1 min-w-0">
                        <div className="flex items-center gap-2">
                          <span className="font-medium text-dark-text-primary">{webhook.name}</span>
                          <Badge variant={webhook.enabled ? 'success' : 'neutral'} size="sm">
                            {webhook.enabled ? 'Active' : 'Disabled'}
                          </Badge>
                        </div>
                        <p className="mt-1 text-sm text-dark-text-muted truncate font-mono">{webhook.url}</p>
                        <div className="mt-2 flex flex-wrap gap-1">
                          {webhook.events.map((event) => (
                            <Badge key={event} variant="neutral" size="sm">
                              {EVENT_LABELS[event] || event}
                            </Badge>
                          ))}
                        </div>
                      </div>
                      <div className="flex items-center gap-2 ml-4">
                        <Toggle
                          checked={webhook.enabled}
                          onChange={() => handleToggleEnabled(webhook)}
                          size="sm"
                        />
                        <Button
                          variant="ghost"
                          size="sm"
                          onClick={(e) => {
                            e.stopPropagation();
                            setEditingWebhook(webhook);
                            setShowModal(true);
                          }}
                        >
                          <PencilIcon className="h-4 w-4" />
                        </Button>
                        <Button
                          variant="ghost"
                          size="sm"
                          className="text-accent-red hover:bg-accent-red/10"
                          onClick={(e) => {
                            e.stopPropagation();
                            handleDelete(webhook);
                          }}
                        >
                          <TrashIcon className="h-4 w-4" />
                        </Button>
                      </div>
                    </div>
                  </div>
                ))
              )}
            </div>
          </Card>
        </div>

        {/* Delivery History */}
        <div className="lg:col-span-1">
          <Card>
            <div className="px-5 py-4 border-b border-dark-border-subtle">
              <h2 className="text-sm font-medium text-dark-text-primary">Recent Deliveries</h2>
            </div>
            <div className="p-4 max-h-[500px] overflow-y-auto">
              {!selectedWebhook ? (
                <p className="text-sm text-dark-text-muted text-center py-4">
                  Select a webhook to view delivery history.
                </p>
              ) : deliveries.length === 0 ? (
                <p className="text-sm text-dark-text-muted text-center py-4">
                  No deliveries yet.
                </p>
              ) : (
                <div className="space-y-3">
                  {deliveries.map((delivery) => (
                    <div
                      key={delivery.id}
                      className="p-3 bg-dark-bg-tertiary rounded-md border border-dark-border-subtle"
                    >
                      <div className="flex items-center justify-between">
                        <Badge variant="neutral" size="sm">
                          {EVENT_LABELS[delivery.eventType] || delivery.eventType}
                        </Badge>
                        {delivery.success ? (
                          <CheckCircleIcon className="h-5 w-5 text-accent-green" />
                        ) : (
                          <XCircleIcon className="h-5 w-5 text-accent-red" />
                        )}
                      </div>
                      <div className="mt-2 text-xs text-dark-text-muted space-y-0.5">
                        <p>Status: <span className="text-dark-text-secondary">{delivery.responseStatus || 'N/A'}</span></p>
                        <p>Attempts: <span className="text-dark-text-secondary">{delivery.attempts}</span></p>
                        <p>{new Date(delivery.createdAt).toLocaleString()}</p>
                      </div>
                    </div>
                  ))}
                </div>
              )}
            </div>
          </Card>
        </div>
      </div>

      {/* Add/Edit Modal */}
      {showModal && selectedProject && (
        <WebhookModal
          projectId={selectedProject.id}
          webhook={editingWebhook}
          onClose={() => {
            setShowModal(false);
            setEditingWebhook(null);
          }}
          onSaved={(webhook) => {
            if (editingWebhook) {
              setWebhookList(webhookList.map(w => w.id === webhook.id ? webhook : w));
            } else {
              setWebhookList([webhook, ...webhookList]);
            }
            setShowModal(false);
            setEditingWebhook(null);
            toast.success(editingWebhook ? 'Webhook updated' : 'Webhook created');
          }}
        />
      )}
    </div>
  );
}

function WebhookModal({
  projectId,
  webhook,
  onClose,
  onSaved,
}: {
  projectId: string;
  webhook: Webhook | null;
  onClose: () => void;
  onSaved: (webhook: Webhook) => void;
}) {
  const [name, setName] = useState(webhook?.name || '');
  const [url, setUrl] = useState(webhook?.url || '');
  const [secret, setSecret] = useState('');
  const [events, setEvents] = useState<WebhookEventType[]>(webhook?.events || ['flag.created', 'flag.updated']);
  const [loading, setLoading] = useState(false);

  const toggleEvent = (event: WebhookEventType) => {
    if (events.includes(event)) {
      setEvents(events.filter(e => e !== event));
    } else {
      setEvents([...events, event]);
    }
  };

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault();

    if (events.length === 0) {
      toast.error('Please select at least one event');
      return;
    }

    setLoading(true);

    try {
      let result: Webhook;
      if (webhook) {
        result = await webhooks.update(webhook.id, {
          name,
          url,
          ...(secret ? { secret } : {}),
          events,
        });
      } else {
        result = await webhooks.create(projectId, {
          name,
          url,
          secret: secret || undefined,
          events,
        });
      }
      onSaved(result);
    } catch (err) {
      toast.error(webhook ? 'Failed to update webhook' : 'Failed to create webhook');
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
                {webhook ? 'Edit Webhook' : 'Add Webhook'}
              </h3>
              <div className="space-y-4">
                <Input
                  label="Name"
                  value={name}
                  onChange={(e) => setName(e.target.value)}
                  placeholder="e.g., Slack Notifications"
                  required
                />
                <Input
                  label="URL"
                  type="url"
                  value={url}
                  onChange={(e) => setUrl(e.target.value)}
                  placeholder="https://example.com/webhook"
                  required
                />
                <Input
                  label="Secret (optional)"
                  type="password"
                  value={secret}
                  onChange={(e) => setSecret(e.target.value)}
                  placeholder={webhook ? '••••••••' : 'Enter a secret for HMAC verification'}
                  helperText="Used to sign webhook payloads with HMAC-SHA256."
                />

                <div className="space-y-1.5">
                  <label className="block text-xs font-medium text-dark-text-secondary">
                    Events
                  </label>
                  <div className="grid grid-cols-2 gap-2">
                    {ALL_EVENTS.map((event) => (
                      <label
                        key={event}
                        className={clsx(
                          'flex items-center p-2 rounded-md border cursor-pointer transition-colors',
                          events.includes(event)
                            ? 'border-accent-blue/50 bg-accent-blue/10'
                            : 'border-dark-border-subtle hover:border-dark-border-medium'
                        )}
                      >
                        <input
                          type="checkbox"
                          checked={events.includes(event)}
                          onChange={() => toggleEvent(event)}
                          className="sr-only"
                        />
                        <span className="text-sm text-dark-text-primary">{EVENT_LABELS[event]}</span>
                      </label>
                    ))}
                  </div>
                </div>
              </div>
            </div>
            <div className="bg-dark-bg-primary px-6 py-4 flex flex-row-reverse gap-3 border-t border-dark-border-subtle">
              <Button
                type="submit"
                disabled={loading || !name.trim() || !url.trim() || events.length === 0}
                isLoading={loading}
              >
                {webhook ? 'Update' : 'Create'}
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
