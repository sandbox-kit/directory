import {
  useCallback,
  useMemo,
  useState,
  type ReactNode,
} from 'react';

import { applyColorMode, readStoredColorMode } from '@/modules/theme/lib';
import type { ColorMode, ThemeContextValue } from '@/modules/theme/types';
import { ThemeContext } from './theme-context';

export type ThemeProviderProps = Readonly<{
  children: ReactNode;
}>;

export function ThemeProvider({ children }: ThemeProviderProps) {
  const [colorMode, setColorModeState] = useState<ColorMode>(readStoredColorMode);

  const setColorMode = useCallback((mode: ColorMode) => {
    setColorModeState(mode);
    applyColorMode(mode);
  }, []);

  const toggleColorMode = useCallback(() => {
    setColorModeState((prev) => {
      const next: ColorMode = prev === 'light' ? 'dark' : 'light';
      applyColorMode(next);
      return next;
    });
  }, []);

  const value = useMemo((): ThemeContextValue => {
    return { colorMode, setColorMode, toggleColorMode };
  }, [colorMode, setColorMode, toggleColorMode]);

  return (
    <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>
  );
}