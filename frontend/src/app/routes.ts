import type { ComponentType } from 'react';
import Setup from './screens/Setup';
import Empty from './screens/Empty';
import Add from './screens/Add';
import Shrinking from './screens/Shrinking';
import Done from './screens/Done';
import Library from './screens/Library';
import Album from './screens/Album';
import Restore from './screens/Restore';
import Health from './screens/Health';
import Phones from './screens/Phones';
import Settings from './screens/Settings';
import PhoneSend from './screens/PhoneSend';
import PhoneSending from './screens/PhoneSending';
import PhoneSafe from './screens/PhoneSafe';

export type Screen = { path: string; title: string; Component: ComponentType; phone?: boolean };

/** In the order of the design: desktop flow first, then the phone browser. */
export const SCREENS: Screen[] = [
  { path: '/app/setup', title: 'Set up on this computer', Component: Setup },
  { path: '/app/empty', title: 'First run, empty library', Component: Empty },
  { path: '/app/add', title: 'Add photos', Component: Add },
  { path: '/app/shrinking', title: 'Shrinking, live', Component: Shrinking },
  { path: '/app/done', title: 'Done, space saved', Component: Done },
  { path: '/app/library', title: 'Library home', Component: Library },
  { path: '/app/album', title: 'Album and photo details', Component: Album },
  { path: '/app/restore', title: 'Getting photos back', Component: Restore },
  { path: '/app/health', title: 'Health check', Component: Health },
  { path: '/app/phones', title: 'Connect a phone', Component: Phones },
  { path: '/app/settings', title: 'Settings', Component: Settings },
  { path: '/app/phone/send', title: 'Phone browser, send', Component: PhoneSend, phone: true },
  { path: '/app/phone/sending', title: 'Phone browser, sending', Component: PhoneSending, phone: true },
  { path: '/app/phone/safe', title: 'Phone browser, safe to delete', Component: PhoneSafe, phone: true },
];
