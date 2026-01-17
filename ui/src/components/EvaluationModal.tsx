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
                <div className="fixed inset-0 bg-gray-500 bg-opacity-75 transition-opacity" onClick={onClose} />

                <div className="relative transform overflow-hidden rounded-lg bg-white text-left shadow-xl transition-all sm:my-8 sm:w-full sm:max-w-2xl">
                    <div className="bg-white px-4 pb-4 pt-5 sm:p-6">
                        <div className="flex items-center justify-between mb-4">
                            <div className="flex items-center gap-2">
                                <div className="p-2 bg-primary-50 rounded-lg">
                                    <BeakerIcon className="h-6 w-6 text-primary-600" />
                                </div>
                                <div>
                                    <h3 className="text-lg font-semibold leading-6 text-gray-900">
                                        Test Targeting: {target.name}
                                    </h3>
                                    <p className="text-sm text-gray-500">
                                        {target.type === 'flag' ? 'Evaluate flag targeting rules' : 'Test segment membership logic'}
                                    </p>
                                </div>
                            </div>
                            <button onClick={onClose} className="text-gray-400 hover:text-gray-500">
                                <XMarkIcon className="h-6 w-6" />
                            </button>
                        </div>

                        <div className="grid grid-cols-1 md:grid-cols-2 gap-6">
                            <div className="space-y-4">
                                <div>
                                    <label className="block text-sm font-medium text-gray-700 mb-1">
                                        Evaluation Context (JSON)
                                    </label>
                                    <textarea
                                        name="context"
                                        value={context}
                                        onChange={(e) => setContext(e.target.value)}
                                        rows={12}
                                        className="block w-full rounded-md border-gray-300 shadow-sm focus:border-primary-500 focus:ring-primary-500 sm:text-sm font-mono bg-gray-50"
                                        placeholder="Enter context JSON..."
                                    />
                                    <p className="mt-2 text-xs text-gray-500">
                                        Provide the user attributes to test against targeting rules.
                                    </p>
                                </div>
                                <Button
                                    onClick={handleEvaluate}
                                    disabled={loading}
                                    className="w-full"
                                >
                                    {loading ? 'Evaluating...' : 'Run Evaluation'}
                                </Button>
                            </div>

                            <div>
                                <label className="block text-sm font-medium text-gray-700 mb-1">
                                    Evaluation Result
                                </label>
                                {result ? (
                                    <Card className="p-4 bg-gray-50 h-full">
                                        {target.type === 'flag' ? (
                                            <div className="space-y-4">
                                                <div className="flex items-center justify-between">
                                                    <span className="text-sm text-gray-500">Value:</span>
                                                    <span className="font-mono text-lg font-bold text-primary-600">
                                                        {JSON.stringify(result.value)}
                                                    </span>
                                                </div>
                                                {result.variationName && (
                                                    <div className="flex items-center justify-between">
                                                        <span className="text-sm text-gray-500">Variation:</span>
                                                        <Badge variant="neutral">{result.variationName}</Badge>
                                                    </div>
                                                )}
                                                <div className="flex items-center justify-between">
                                                    <span className="text-sm text-gray-500">Reason:</span>
                                                    <Badge variant={result.reason === 'rule_match' ? 'success' : 'neutral'}>
                                                        {result.reason}
                                                    </Badge>
                                                </div>
                                                {result.ruleId && (
                                                    <div className="pt-2 border-t border-gray-200">
                                                        <p className="text-xs text-gray-400">Matched Rule:</p>
                                                        <p className="text-sm font-medium text-gray-700">
                                                            {result.ruleName || `Rule ${result.ruleId.slice(0, 8)}...`}
                                                        </p>
                                                    </div>
                                                )}
                                            </div>
                                        ) : (
                                            <div className="flex flex-col items-center justify-center h-full py-8 space-y-4">
                                                {result.match ? (
                                                    <>
                                                        <CheckCircleIcon className="h-16 w-16 text-green-500" />
                                                        <div className="text-center">
                                                            <p className="text-lg font-bold text-green-600">Matched</p>
                                                            <p className="text-sm text-gray-500">The context matches segment rules.</p>
                                                        </div>
                                                    </>
                                                ) : (
                                                    <>
                                                        <XCircleIcon className="h-16 w-16 text-red-500" />
                                                        <div className="text-center">
                                                            <p className="text-lg font-bold text-red-600">No Match</p>
                                                            <p className="text-sm text-gray-500">The context does not match segment rules.</p>
                                                        </div>
                                                    </>
                                                )}
                                            </div>
                                        )}
                                    </Card>
                                ) : error ? (
                                    <Card className="p-4 bg-red-50 border-red-200 h-full flex flex-col items-center justify-center text-red-600">
                                        <XCircleIcon className="h-12 w-12 mb-2" />
                                        <p className="text-sm font-medium">{error}</p>
                                    </Card>
                                ) : (
                                    <Card className="p-4 border-dashed border-2 bg-gray-50 h-[calc(100%-1.25rem)] flex flex-col items-center justify-center text-gray-400">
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
