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
    size?: 'sm' | 'md';
}

export function Toggle({ checked, onChange, label, description, disabled, size = 'md' }: ToggleProps) {
    const sizes = {
        sm: {
            switch: 'h-5 w-9',
            thumb: 'h-4 w-4',
            translate: 'translate-x-4',
        },
        md: {
            switch: 'h-6 w-11',
            thumb: 'h-5 w-5',
            translate: 'translate-x-5',
        },
    };

    return (
        <Switch.Group as="div" className="flex items-center justify-between">
            {(label || description) && (
                <span className="flex flex-col flex-grow mr-4">
                    {label && (
                        <Switch.Label as="span" className="text-sm font-medium text-dark-text-primary" passive>
                            {label}
                        </Switch.Label>
                    )}
                    {description && (
                        <Switch.Description as="span" className="text-xs text-dark-text-secondary">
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
                    'relative inline-flex flex-shrink-0 cursor-pointer rounded-full border-2 border-transparent',
                    'transition-colors duration-normal ease-in-out',
                    'focus:outline-none focus-visible:ring-2 focus-visible:ring-accent-blue focus-visible:ring-offset-2 focus-visible:ring-offset-dark-bg-primary',
                    'disabled:opacity-50 disabled:cursor-not-allowed',
                    checked ? 'bg-accent-green' : 'bg-dark-border-medium',
                    sizes[size].switch
                )}
            >
                <span
                    aria-hidden="true"
                    className={cn(
                        'pointer-events-none inline-block transform rounded-full bg-white shadow-sm ring-0',
                        'transition duration-normal ease-in-out',
                        checked ? sizes[size].translate : 'translate-x-0',
                        sizes[size].thumb
                    )}
                />
            </Switch>
        </Switch.Group>
    )
}
