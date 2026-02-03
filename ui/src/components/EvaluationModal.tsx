import { useState, useEffect } from 'react';
import { XMarkIcon, BeakerIcon, CheckCircleIcon, XCircleIcon } from '@heroicons/react/24/outline';
import { flags, segments } from '../services/api';
import { Button } from './ui/Button';
import { Badge } from './ui/Badge';
import { Card } from './ui/Card';
import toast from 'react-hot-toast';

interface EvaluationModalProps {
    isOpen: boolean;
    onClose: () => void;
    target: {
        type: 'flag' | 'segment';
        id: string;
        name: string;
        envId?: string;
    };
}

const DEFAULT_CONTEXT = JSON.stringify({
    entities: {
        user: {
            key: 'user-123',
            attributes: {
                email: 'user@example.com',
                plan: 'premium',
                country: 'US'
            }
        }
    }
}, null, 2);

export default function EvaluationModal({ isOpen, onClose, target }: EvaluationModalProps) {
    const [context, setContext] = useState(DEFAULT_CONTEXT);
    const [loading, setLoading] = useState(false);
    const [result, setResult] = useState<any>(null);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        if (isOpen) {
            setResult(null);
            setError(null);
        }
    }, [isOpen]);

    if (!isOpen) return null;

    const handleEvaluate = async () => {
        setLoading(true);
        setError(null);
        try {
            let parsedContext;
            try {
                parsedContext = JSON.parse(context);
            } catch (e) {
                throw new Error('Invalid JSON context');
            }

            let res;
            if (target.type === 'flag') {
                if (!target.envId) throw new Error('Environment ID is required for flag evaluation');
                res = await flags.evaluate(target.id, target.envId, parsedContext);
            } else {
                res = await segments.evaluate(target.id, parsedContext);
            }
            setResult(res);
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Evaluation failed');
            toast.error(err instanceof Error ? err.message : 'Evaluation failed');
        } finally {
            setLoading(false);
        }
    };

    return (
        <div className="fixed inset-0 z-50 overflow-y-auto">
            <div className="flex min-h-full items-end justify-center p-4 text-center sm:items-center sm:p-0">
                <div className="fixed inset-0 bg-black/80 backdrop-blur-sm transition-opacity" onClick={onClose} />

                <div className="relative transform overflow-hidden rounded-md bg-dark-bg-secondary border border-dark-border-subtle text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
                    <div className="px-6 py-5">
                        <div className="flex items-center justify-between mb-6">
                            <div className="flex items-center gap-3">
                                <div className="p-2 bg-accent-purple/10 rounded-md">
                                    <BeakerIcon className="h-6 w-6 text-accent-purple" />
                                </div>
                                <div>
                                    <h3 className="text-lg font-bold text-dark-text-primary font-mono">
                                        Test Targeting: {target.name}
                                    </h3>
                                    <p className="text-sm text-dark-text-muted">
                                        {target.type === 'flag' ? 'Evaluate flag targeting rules' : 'Test segment membership logic'}
                                    </p>
                                </div>
                            </div>
                            <button
                                onClick={onClose}
                                className="text-dark-text-muted hover:text-dark-text-primary transition-colors p-1 rounded hover:bg-dark-bg-tertiary"
                            >
                                <XMarkIcon className="h-5 w-5" />
                            </button>
                        </div>

                        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                            <div className="space-y-4">
                                <div>
                                    <label className="block text-xs font-medium text-dark-text-secondary mb-1.5 uppercase tracking-wider">
                                        Evaluation Context (JSON)
                                    </label>
                                    <textarea
                                        name="context"
                                        value={context}
                                        onChange={(e) => setContext(e.target.value)}
                                        rows={12}
                                        className="block w-full rounded-md border border-dark-border-subtle bg-dark-bg-tertiary px-3 py-2 text-sm text-dark-text-primary font-mono placeholder:text-dark-text-muted focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus"
                                        placeholder="Enter context JSON..."
                                    />
                                    <p className="mt-2 text-xs text-dark-text-muted">
                                        Provide the user attributes to test against targeting rules.
                                    </p>
                                </div>
                                <Button
                                    onClick={handleEvaluate}
                                    disabled={loading}
                                    isLoading={loading}
                                    className="w-full"
                                >
                                    {loading ? 'Evaluating...' : 'Run Evaluation'}
                                </Button>
                            </div>

                            <div>
                                <label className="block text-xs font-medium text-dark-text-secondary mb-1.5 uppercase tracking-wider">
                                    Evaluation Result
                                </label>
                                {result ? (
                                    <Card className="p-4 bg-dark-bg-tertiary h-full">
                                        {target.type === 'flag' ? (
                                            <div className="space-y-4">
                                                <div className="flex items-center justify-between">
                                                    <span className="text-sm text-dark-text-muted">Value:</span>
                                                    <span className="font-mono text-lg font-bold text-accent-blue">
                                                        {JSON.stringify(result.value)}
                                                    </span>
                                                </div>
                                                {result.variationName && (
                                                    <div className="flex items-center justify-between">
                                                        <span className="text-sm text-dark-text-muted">Variation:</span>
                                                        <Badge variant="neutral">{result.variationName}</Badge>
                                                    </div>
                                                )}
                                                <div className="flex items-center justify-between">
                                                    <span className="text-sm text-dark-text-muted">Reason:</span>
                                                    <Badge variant={result.reason === 'rule_match' ? 'success' : 'neutral'}>
                                                        {result.reason}
                                                    </Badge>
                                                </div>
                                                {result.ruleId && (
                                                    <div className="pt-3 border-t border-dark-border-subtle">
                                                        <p className="text-xs text-dark-text-muted uppercase tracking-wider mb-1">Matched Rule</p>
                                                        <p className="text-sm font-medium text-dark-text-primary">
                                                            {result.ruleName || `Rule ${result.ruleId.slice(0, 8)}...`}
                                                        </p>
                                                    </div>
                                                )}
                                            </div>
                                        ) : (
                                            <div className="flex flex-col items-center justify-center h-full py-8 space-y-4">
                                                {result.match ? (
                                                    <>
                                                        <CheckCircleIcon className="h-16 w-16 text-accent-green" />
                                                        <div className="text-center">
                                                            <p className="text-lg font-bold text-accent-green">Matched</p>
                                                            <p className="text-sm text-dark-text-muted">The context matches segment rules.</p>
                                                        </div>
                                                    </>
                                                ) : (
                                                    <>
                                                        <XCircleIcon className="h-16 w-16 text-accent-red" />
                                                        <div className="text-center">
                                                            <p className="text-lg font-bold text-accent-red">No Match</p>
                                                            <p className="text-sm text-dark-text-muted">The context does not match segment rules.</p>
                                                        </div>
                                                    </>
                                                )}
                                            </div>
                                        )}
                                    </Card>
                                ) : error ? (
                                    <Card className="p-4 bg-accent-red/10 border-accent-red/20 h-full flex flex-col items-center justify-center text-accent-red">
                                        <XCircleIcon className="h-12 w-12 mb-2" />
                                        <p className="text-sm font-medium">{error}</p>
                                    </Card>
                                ) : (
                                    <Card className="p-4 border-dashed border-2 border-dark-border-subtle bg-dark-bg-tertiary h-[calc(100%-1.25rem)] flex flex-col items-center justify-center text-dark-text-muted">
                                        <BeakerIcon className="h-12 w-12 mb-2 opacity-20" />
                                        <p className="text-sm">Run evaluation to see results</p>
                                    </Card>
                                )}
                            </div>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    );
}
