export const colors = {
  brand: '#166534',
  brandDark: '#14532d',
  brandSoft: '#dcfce7',
  background: '#f8fafc',
  surface: '#ffffff',
  text: '#0f172a',
  muted: '#64748b',
  border: '#e2e8f0',
  subtle: '#f1f5f9',
  danger: '#b91c1c',
  dangerSoft: '#fee2e2',
  warning: '#b45309',
  warningSoft: '#fef3c7',
  success: '#15803d',
  successSoft: '#dcfce7',
  white: '#ffffff',
} as const;

export const spacing = {
  xs: 4,
  sm: 8,
  md: 12,
  lg: 16,
  xl: 24,
  xxl: 32,
} as const;

export const radius = { sm: 8, md: 12, lg: 16, pill: 999 } as const;

export const font = { small: 12, body: 15, label: 13, title: 20, hero: 26 } as const;
