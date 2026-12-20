import { COLOR_MODE_STORAGE_KEY } from './constants';

import { isColorMode, type ColorMode } from '@/modules/theme/types';

export function readStoredColorMode(): ColorMode {
  try {
    const mode = localStorage.getItem(COLOR_MODE_STORAGE_KEY);
    if (mode !== null && isColorMode(mode)) return mode;
  } catch {
    /* private mode / blocked storage */
  }
  return document.documentElement.classList.contains('dark') ? 'dark' : 'light';
}

export function applyColorMode(mode: ColorMode): void {
  const dark = mode === 'dark';
  document.documentElement.classList.toggle('dark', dark);
  document.documentElement.style.colorScheme = dark ? 'dark' : 'light';
  try {
    localStorage.setItem(COLOR_MODE_STORAGE_KEY, mode);
  } catch {
    /* ignore */
  }
}