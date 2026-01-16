import * as React from 'react';
import { clsx } from 'clsx';
import { twMerge } from 'tailwind-merge';

function cn(...inputs: any[]) {
    return twMerge(clsx(inputs));
}

interface CardProps extends React.HTMLAttributes<HTMLDivElement> {
    as?: any;
    to?: string;
}

export const Card = React.forwardRef<HTMLDivElement, CardProps>(
    ({ className, as: Component = 'div', children, ...props }, ref) => {
        return (
            <Component
                ref={ref}
                className={cn(
                    'bg-white border border-gray-100 rounded-2xl shadow-sm',
                    className
                )}
                {...props}
            >
                {children}
            </Component>
        );
    }
);

Card.displayName = 'Card';
