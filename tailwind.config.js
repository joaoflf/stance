/** @type {import('tailwindcss').Config} */
module.exports = {
  content: [
    "./internal/views/**/*.tmpl.html",
  ],
  safelist: [
    // Include all DaisyUI component classes
    {
      pattern: /^(btn|card|navbar|hero|badge|form|footer|select|file-input|label|input)(-.*)?$/,
      variants: ['hover', 'focus', 'active'],
    },
    // Base colors and utilities
    'bg-primary', 'bg-secondary', 'bg-accent', 'bg-base-100', 'bg-base-200', 'bg-base-300',
    'text-primary', 'text-secondary', 'text-accent', 'text-primary-content', 'text-base-content',
    'border-base-300', 'shadow-xl', 'shadow-lg', 'min-h-96', 'rounded-lg', 
    'grid', 'gap-8', 'gap-6', 'gap-4', 'space-y-4', 'space-x-3',
    'md:grid-cols-2', 'md:grid-cols-3', 'flex', 'items-center', 'items-start', 'justify-center',
    'w-full', 'w-6', 'w-5', 'w-12', 'h-6', 'h-5', 'h-12', 'max-w-md', 'mx-auto', 'mb-4', 'mb-8', 'mt-12', 'mt-auto',
    'text-xl', 'text-2xl', 'text-3xl', 'text-5xl', 'text-lg', 'text-sm', 'font-bold', 'font-semibold',
    'py-6', 'py-8', 'px-4', 'p-4', 'opacity-70', 'opacity-90', 'container', 'min-h-screen'
  ],
  theme: {
    extend: {},
  },
  plugins: [
    require('daisyui'),
  ],
  daisyui: {
    themes: ["light"],
    base: true,
    styled: true,
    utils: true,
  },
}

