import { createContext } from 'react';

import type { ThemeContextValue } from '@/modules/theme/types';

export const ThemeContext = createContext<ThemeContextValue | null>(null);