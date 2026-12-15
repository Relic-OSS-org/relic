import type { ComponentType } from 'react';
import Setup from './screens/Setup';

export type Screen = { path: string; title: string; Component: ComponentType; phone?: boolean };

/** In the order of the design: desktop flow first, then the phone browser. */
export const SCREENS: Screen[] = [
  { path: '/app/setup', title: 'Set up on this computer', Component: Setup },
];
