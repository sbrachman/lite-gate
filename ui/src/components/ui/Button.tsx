import * as React from 'react';
import { clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';

function cn(...inputs: any[]) {
    return twMerge(clsx(inputs));
}

export interface ButtonProps
    extends React.ButtonHTMLAttributes<HTMLButtonElement> {
    variant?: 'primary' | 'secondary' | 'ghost' | 'danger';
    size?: 'sm' | 'md' | 'lg' | 'icon';
    isLoading?: boolean;
    as?: any;
    to?: string;
}

export const buttonVariants = {
    primary: 'bg-accent-blue text-white hover:bg-accent-blue-hover active:bg-accent-blue-muted border-transparent',
    secondary: 'bg-transparent text-dark-text-primary border-dark-border-subtle hover:bg-dark-bg-tertiary active:bg-dark-bg-elevated',
    ghost: 'bg-transparent text-dark-text-secondary hover:text-dark-text-primary hover:bg-dark-bg-tertiary border-transparent',
    danger: 'bg-accent-red text-white hover:bg-accent-red-muted active:brightness-90 border-transparent',
};

export const buttonSizes = {
    sm: 'h-7 px-2.5 text-xs gap-1',
    md: 'h-8 px-3 text-sm gap-1.5',
    lg: 'h-9 px-4 text-sm gap-2',
    icon: 'h-8 w-8 p-0',
};

export const Button = React.forwardRef<HTMLButtonElement, ButtonProps>(
    ({ className, variant = 'primary', size = 'md', isLoading, children, disabled, as: Component = 'button', ...props }, ref) => {
        return (
            <Component
                ref={ref}
                className={cn(
                    'inline-flex items-center justify-center font-medium rounded-md border transition-all duration-fast',
                    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-accent-blue focus-visible:ring-offset-2 focus-visible:ring-offset-dark-bg-primary',
                    'disabled:opacity-50 disabled:pointer-events-none',
                    buttonVariants[variant],
                    buttonSizes[size],
                    className
                )}
                disabled={disabled || isLoading}
                {...props}
            >
                {isLoading ? (
                    <svg className="animate-spin h-4 w-4 text-current" fill="none" viewBox="0 0 24 24">
                        <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4" />
                        <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z" />
                    </svg>
                ) : null}
                {children}
            </Component>
        );
    }
);

Button.displayName = 'Button';
