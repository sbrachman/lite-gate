import React from 'react';
import { clsx, type ClassValue } from 'clsx';
import { twMerge } from 'tailwind-merge';

function cn(...inputs: ClassValue[]) {
    return twMerge(clsx(inputs));
}

export interface BadgeProps extends React.HTMLAttributes<HTMLSpanElement> {
    variant?: 'default' | 'success' | 'warning' | 'error' | 'neutral' | 'blue' | 'purple';
    size?: 'sm' | 'md';
}

export function Badge({ className, variant = 'default', size = 'md', ...props }: BadgeProps) {
    const variants = {
        default: 'bg-accent-blue/10 text-accent-blue border-accent-blue/20',
        success: 'bg-accent-green/10 text-accent-green border-accent-green/20',
        warning: 'bg-accent-amber/10 text-accent-amber border-accent-amber/20',
        error: 'bg-accent-red/10 text-accent-red border-accent-red/20',
        neutral: 'bg-dark-bg-tertiary text-dark-text-secondary border-dark-border-subtle',
        blue: 'bg-accent-blue/10 text-accent-blue border-accent-blue/20',
        purple: 'bg-accent-purple/10 text-accent-purple border-accent-purple/20',
    };

    const sizes = {
        sm: 'px-1.5 py-0.5 text-xxs',
        md: 'px-2 py-0.5 text-xs',
    };

    return (
        <span
            className={cn(
                'inline-flex items-center font-medium rounded border',
                variants[variant],
                sizes[size],
                className
            )}
            {...props}
        />
    );
}
