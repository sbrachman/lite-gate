import { Fragment, useEffect, useState, useMemo } from 'react';
import { Dialog, Transition, Combobox } from '@headlessui/react';
import { MagnifyingGlassIcon } from '@heroicons/react/24/outline';
import { FlagIcon } from '@heroicons/react/24/solid';
import { useNavigate } from 'react-router-dom';
import { clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';
import { flags } from '../services/api';
import type { Flag } from '../types';
import { useProject } from '../contexts/ProjectContext';

function cn(...inputs: any[]) {
  return twMerge(clsx(inputs));
}

interface GlobalSearchProps {
  open: boolean;
  onClose: () => void;
}

export default function GlobalSearch({ open, onClose }: GlobalSearchProps) {
  const navigate = useNavigate();
  const { selectedProject } = useProject();
  const [query, setQuery] = useState('');
  const [flagList, setFlagList] = useState<Flag[]>([]);
  const [loading, setLoading] = useState(false);

  // Load flags when modal opens
  useEffect(() => {
    if (!open || !selectedProject) return;

    const loadFlags = async () => {
      setLoading(true);
      try {
        const data = await flags.list(selectedProject.id);
        setFlagList(data || []);
      } catch (error) {
        console.error('Failed to load flags for search:', error);
      } finally {
        setLoading(false);
      }
    };

    loadFlags();
  }, [open, selectedProject]);

  // Filter flags based on query
  const filteredFlags = useMemo(() => {
    if (!query) return flagList.slice(0, 10);
    const lowerQuery = query.toLowerCase();
    return flagList.filter(
      (flag) =>
        flag.name.toLowerCase().includes(lowerQuery) ||
        flag.key.toLowerCase().includes(lowerQuery)
    );
  }, [query, flagList]);

  const handleSelect = (flag: Flag | null) => {
    if (flag) {
      navigate(`/flags/${flag.id}`);
      onClose();
      setQuery('');
    }
  };

  const handleClose = () => {
    onClose();
    setQuery('');
  };

  return (
    <Transition.Root show={open} as={Fragment} afterLeave={() => setQuery('')}>
      <Dialog as="div" className="relative z-50" onClose={handleClose}>
        <Transition.Child
          as={Fragment}
          enter="ease-out duration-300"
          enterFrom="opacity-0"
          enterTo="opacity-100"
          leave="ease-in duration-200"
          leaveFrom="opacity-100"
          leaveTo="opacity-0"
        >
          <div className="fixed inset-0 bg-black/80 backdrop-blur-sm transition-opacity" />
        </Transition.Child>

        <div className="fixed inset-0 z-10 overflow-y-auto p-4 sm:p-6 md:p-20">
          <Transition.Child
            as={Fragment}
            enter="ease-out duration-300"
            enterFrom="opacity-0 scale-95"
            enterTo="opacity-100 scale-100"
            leave="ease-in duration-200"
            leaveFrom="opacity-100 scale-100"
            leaveTo="opacity-0 scale-95"
          >
            <Dialog.Panel className="mx-auto max-w-xl transform overflow-hidden rounded-md bg-dark-bg-secondary border border-dark-border-subtle shadow-2xl transition-all">
              <Combobox onChange={handleSelect}>
                <div className="relative">
                  <MagnifyingGlassIcon
                    className="pointer-events-none absolute left-4 top-3.5 h-5 w-5 text-dark-text-muted"
                    aria-hidden="true"
                  />
                  <Combobox.Input
                    className="h-12 w-full border-0 bg-transparent pl-11 pr-4 text-dark-text-primary placeholder:text-dark-text-muted focus:ring-0 sm:text-sm"
                    placeholder="Search flags..."
                    onChange={(event) => setQuery(event.target.value)}
                    autoComplete="off"
                  />
                </div>

                {loading ? (
                  <div className="border-t border-dark-border-subtle px-6 py-14 text-center text-sm">
                    <div className="animate-spin rounded-full h-6 w-6 border-b-2 border-accent-blue mx-auto" />
                    <p className="mt-2 text-dark-text-muted">Loading flags...</p>
                  </div>
                ) : !selectedProject ? (
                  <div className="border-t border-dark-border-subtle px-6 py-14 text-center text-sm">
                    <p className="text-dark-text-muted">Please select a project first</p>
                  </div>
                ) : filteredFlags.length === 0 && query !== '' ? (
                  <div className="border-t border-dark-border-subtle px-6 py-14 text-center text-sm">
                    <FlagIcon className="mx-auto h-6 w-6 text-dark-text-muted" />
                    <p className="mt-2 text-dark-text-muted">No flags found for "{query}"</p>
                  </div>
                ) : filteredFlags.length > 0 ? (
                  <Combobox.Options
                    static
                    className="max-h-72 scroll-py-2 overflow-y-auto py-2 text-sm text-dark-text-secondary border-t border-dark-border-subtle"
                  >
                    {filteredFlags.map((flag) => (
                      <Combobox.Option
                        key={flag.id}
                        value={flag}
                        className={({ active }) =>
                          cn(
                            'cursor-pointer select-none px-4 py-2',
                            active && 'bg-accent-blue text-white'
                          )
                        }
                      >
                        {({ active }) => (
                          <div className="flex items-center">
                            <FlagIcon
                              className={cn(
                                'h-5 w-5 flex-shrink-0',
                                active ? 'text-white' : 'text-dark-text-muted'
                              )}
                            />
                            <div className="ml-3 flex-auto truncate">
                              <span className={cn('font-medium', active ? 'text-white' : 'text-dark-text-primary')}>
                                {flag.name}
                              </span>
                              <span
                                className={cn(
                                  'ml-2 text-xs font-mono',
                                  active ? 'text-blue-200' : 'text-dark-text-muted'
                                )}
                              >
                                {flag.key}
                              </span>
                            </div>
                            <span
                              className={cn(
                                'ml-2 flex-none text-xs font-medium uppercase',
                                active ? 'text-blue-100' : 'text-dark-text-muted'
                              )}
                            >
                              {flag.type}
                            </span>
                          </div>
                        )}
                      </Combobox.Option>
                    ))}
                  </Combobox.Options>
                ) : (
                  <div className="border-t border-dark-border-subtle px-6 py-14 text-center text-sm">
                    <FlagIcon className="mx-auto h-6 w-6 text-dark-text-muted" />
                    <p className="mt-2 text-dark-text-muted">No flags in this project</p>
                  </div>
                )}

                <div className="flex flex-wrap items-center bg-dark-bg-primary px-4 py-2.5 text-xs text-dark-text-muted border-t border-dark-border-subtle">
                  <kbd className="mx-1 flex h-5 w-5 items-center justify-center rounded border border-dark-border-subtle bg-dark-bg-tertiary font-medium text-dark-text-secondary">
                    <svg className="h-2.5 w-2.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M19 9l-7 7-7-7" />
                    </svg>
                  </kbd>
                  <kbd className="mx-1 flex h-5 w-5 items-center justify-center rounded border border-dark-border-subtle bg-dark-bg-tertiary font-medium text-dark-text-secondary">
                    <svg className="h-2.5 w-2.5" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                      <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M5 15l7-7 7 7" />
                    </svg>
                  </kbd>
                  <span className="ml-1">to navigate</span>
                  <kbd className="mx-1 ml-4 flex h-5 w-8 items-center justify-center rounded border border-dark-border-subtle bg-dark-bg-tertiary font-medium text-dark-text-secondary text-[10px]">
                    Enter
                  </kbd>
                  <span className="ml-1">to select</span>
                  <kbd className="mx-1 ml-4 flex h-5 w-6 items-center justify-center rounded border border-dark-border-subtle bg-dark-bg-tertiary font-medium text-dark-text-secondary text-[10px]">
                    Esc
                  </kbd>
                  <span className="ml-1">to close</span>
                </div>
              </Combobox>
            </Dialog.Panel>
          </Transition.Child>
        </div>
      </Dialog>
    </Transition.Root>
  );
}
