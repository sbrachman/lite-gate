import { Switch } from '@headlessui/react'
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

function cn(...inputs: ClassValue[]) {
    return twMerge(clsx(inputs));
}

interface ToggleProps {
    checked: boolean;
    onChange: (checked: boolean) => void;
    label?: string;
    description?: string;
    disabled?: boolean;
}

export function Toggle({ checked, onChange, label, description, disabled }: ToggleProps) {
    return (
        <Switch.Group as="div" className="flex items-center justify-between">
            {(label || description) && (
                <span className="flex flex-col flex-grow mr-4">
                    {label && (
                        <Switch.Label as="span" className="text-sm font-medium leading-6 text-gray-900" passive>
                            {label}
                        </Switch.Label>
                    )}
                    {description && (
                        <Switch.Description as="span" className="text-sm text-gray-500">
                            {description}
                        </Switch.Description>
                    )}
                </span>
            )}
            <Switch
                checked={checked}
                onChange={onChange}
                disabled={disabled}
                className={cn(
                    checked ? 'bg-primary-600' : 'bg-gray-200',
                    'relative inline-flex h-6 w-11 flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent transition-colors duration-200 ease-in-out focus:outline-none focus:ring-2 focus:ring-primary-600 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed'
                )}
            >
                <span
                    aria-hidden="true"
                    className={cn(
                        checked ? 'translate-x-5' : 'translate-x-0',
                        'pointer-events-none inline-block h-5 w-5 transform rounded-full bg-white shadow ring-0 transition duration-200 ease-in-out'
                    )}
                />
            </Switch>
        </Switch.Group>
    )
}
