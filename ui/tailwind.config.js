/** @type {import('tailwindcss').Config} */
export default {
  content: [
    "./index.html",
    "./src/**/*.{js,ts,jsx,tsx}",
  ],
  theme: {
    extend: {
      fontFamily: {
        sans: ['IBM Plex Sans', 'system-ui', 'sans-serif'],
        mono: ['JetBrains Mono', 'ui-monospace', 'monospace'],
      },
      colors: {
        // Midnight Engineer Dark Theme
        dark: {
          bg: {
            primary: '#0a0a0b',
            secondary: '#141417',
            tertiary: '#1c1c21',
            elevated: '#202025',
          },
          border: {
            subtle: '#27272a',
            medium: '#3f3f46',
            focus: '#3b82f6',
          },
          text: {
            primary: '#fafafa',
            secondary: '#a1a1aa',
            muted: '#52525b',
            disabled: '#3f3f46',
          },
        },
        accent: {
          blue: '#3b82f6',
          'blue-hover': '#2563eb',
          'blue-muted': '#1d4ed8',
          green: '#22c55e',
          'green-muted': '#16a34a',
          amber: '#f59e0b',
          'amber-muted': '#d97706',
          red: '#ef4444',
          'red-muted': '#dc2626',
          purple: '#a855f7',
        },
      },
      spacing: {
        '4.5': '1.125rem',
        '13': '3.25rem',
        '14': '3.5rem',
        '18': '4.5rem',
        '72': '18rem',
        '80': '20rem',
        '84': '21rem',
        '88': '22rem',
      },
      borderRadius: {
        'sm': '4px',
        'md': '6px',
        'lg': '8px',
      },
      fontSize: {
        'xxs': ['0.625rem', { lineHeight: '0.875rem' }],
        'xs': ['0.75rem', { lineHeight: '1rem' }],
        'sm': ['0.8125rem', { lineHeight: '1.25rem' }],
        'base': ['0.875rem', { lineHeight: '1.5rem' }],
        'lg': ['1rem', { lineHeight: '1.75rem' }],
        'xl': ['1.125rem', { lineHeight: '1.75rem' }],
        '2xl': ['1.25rem', { lineHeight: '1.75rem' }],
        '3xl': ['1.5rem', { lineHeight: '2rem' }],
        '4xl': ['2rem', { lineHeight: '2.5rem' }],
      },
      boxShadow: {
        'sm': '0 1px 2px 0 rgb(0 0 0 / 0.3)',
        'md': '0 4px 6px -1px rgb(0 0 0 / 0.4), 0 2px 4px -2px rgb(0 0 0 / 0.3)',
        'lg': '0 10px 15px -3px rgb(0 0 0 / 0.5), 0 4px 6px -4px rgb(0 0 0 / 0.4)',
        'xl': '0 20px 25px -5px rgb(0 0 0 / 0.5), 0 8px 10px -6px rgb(0 0 0 / 0.4)',
        'glow-blue': '0 0 20px rgba(59, 130, 246, 0.3)',
        'glow-green': '0 0 20px rgba(34, 197, 94, 0.3)',
      },
      animation: {
        'fade-in': 'fadeIn 150ms ease forwards',
        'slide-in-right': 'slideInRight 250ms ease-out forwards',
        'slide-out-right': 'slideOutRight 200ms ease-in forwards',
        'pulse-slow': 'pulse 3s cubic-bezier(0.4, 0, 0.6, 1) infinite',
        'shake': 'shake 200ms ease-in-out',
      },
      keyframes: {
        fadeIn: {
          from: { opacity: '0', transform: 'translateY(4px)' },
          to: { opacity: '1', transform: 'translateY(0)' },
        },
        slideInRight: {
          from: { transform: 'translateX(100%)', opacity: '0' },
          to: { transform: 'translateX(0)', opacity: '1' },
        },
        slideOutRight: {
          from: { transform: 'translateX(0)', opacity: '1' },
          to: { transform: 'translateX(100%)', opacity: '0' },
        },
        shake: {
          '0%, 100%': { transform: 'translateX(0)' },
          '25%': { transform: 'translateX(-4px)' },
          '75%': { transform: 'translateX(4px)' },
        },
      },
      transitionDuration: {
        'fast': '100ms',
        'normal': '150ms',
        'slow': '250ms',
      },
    },
  },
  plugins: [],
}
