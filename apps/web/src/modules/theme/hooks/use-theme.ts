import { useContext } from 'react';

import { ThemeContext } from '@/modules/theme/context/theme-context';
import type { ThemeContextValue } from '@/modules/theme/types';

export function useTheme(): ThemeContextValue {
  const ctx = useContext(ThemeContext);
  if (!ctx) {
    throw new Error('useTheme must be used within ThemeProvider');
  }
  return ctx;
}