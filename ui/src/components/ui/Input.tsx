import React from 'react';
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

function cn(...inputs: ClassValue[]) {
    return twMerge(clsx(inputs));
}

export interface InputProps
    extends React.InputHTMLAttributes<HTMLInputElement> {
    label?: string;
    error?: string;
    helperText?: string;
}

export const Input = React.forwardRef<HTMLInputElement, InputProps>(
    ({ className, label, error, helperText, id, ...props }, ref) => {
        const generatedId = React.useId();
        const inputId = id || generatedId;

        return (
            <div className="w-full">
                {label && (
                    <label
                        htmlFor={inputId}
                        className="block text-xs font-medium text-dark-text-secondary mb-1.5"
                    >
                        {label}
                    </label>
                )}
                <div className="relative">
                    <input
                        id={inputId}
                        ref={ref}
                        className={cn(
                            'block w-full h-9 px-3 rounded-md text-sm',
                            'bg-dark-bg-tertiary text-dark-text-primary',
                            'border border-dark-border-subtle',
                            'placeholder:text-dark-text-muted',
                            'focus:outline-none focus:border-dark-border-focus focus:ring-1 focus:ring-dark-border-focus',
                            'transition-colors duration-fast',
                            'disabled:opacity-50 disabled:cursor-not-allowed',
                            error && 'border-accent-red focus:border-accent-red focus:ring-accent-red',
                            className
                        )}
                        {...props}
                    />
                </div>
                {helperText && !error && (
                    <p className="mt-1.5 text-xs text-dark-text-muted">{helperText}</p>
                )}
                {error && (
                    <p className="mt-1.5 text-xs text-accent-red" role="alert">{error}</p>
                )}
            </div>
        );
    }
);

Input.displayName = 'Input';
