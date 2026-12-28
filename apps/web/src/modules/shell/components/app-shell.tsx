import type { ReactNode } from 'react';

import { ThemeToggle } from '@/modules/theme';

import { DuneBackground } from './dune-background';
import { LogoMark } from './logo-mark';

export function AppShell() {
  return (
    <>
      <DuneBackground />
      <ThemeToggle />
      <main className="text-foreground flex min-h-svh flex-col items-center justify-center gap-3 p-8 text-center">
        <LogoMark className="size-12" title="Sandbox Directory" />
        <h1>Sandbox Directory</h1>
        <p className="text-muted-foreground max-w-md">
          Minimal Nx + Vite + React app. Add routes and features from here.
        </p>
      </main>
    </>
  );
}

export type AppShellLayoutProps = Readonly<{
  children: ReactNode;
}>;

/** Wraps future routed content with global chrome (theme toggle). */
export function AppShellLayout({ children }: AppShellLayoutProps) {
  return (
    <>
      <ThemeToggle />
      {children}
    </>
  );
}