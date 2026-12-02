export const colors = {
  light: {
    background: '#F7F8FA',
    surface: '#FFFFFF',
    text: '#12141A',
    textMuted: '#5B6472',
    primary: '#208AEF',
    success: '#1F9D55',
    error: '#D64545',
    border: '#E3E6EB',
  },
  dark: {
    background: '#0E1013',
    surface: '#171A1F',
    text: '#F2F4F7',
    textMuted: '#9AA4B2',
    primary: '#4DA9FF',
    success: '#37C46F',
    error: '#F27070',
    border: '#272B33',
  },
} as const;

export const spacing = {
  xs: 4,
  sm: 8,
  md: 16,
  lg: 24,
  xl: 32,
} as const;

export const radii = {
  sm: 6,
  md: 12,
  lg: 20,
} as const;
