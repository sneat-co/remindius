import { Route } from '@angular/router';
import {
  remindiusRoutes,
  RemindiusSpaceMenuComponent,
} from '@sneat/extension-remindius-shared';
import { SpaceComponentBaseParams } from '@sneat/space-components';

// Thin, remindius-only space shell. It provides SpaceComponentBaseParams (which
// resolves the active space from the :spaceType/:spaceID route params) to all
// children, then mounts ONLY the template routes — unlike sneat-app's
// @sneat/space-pages, which bundles every extension. This keeps template.app
// decoupled while reusing the published @sneat/space-components context wiring.
export const remindiusSpaceRoutes: Route[] = [
  {
    path: '',
    providers: [SpaceComponentBaseParams],
    children: [
      {
        // remindius-specific side menu (space selector + the space's lists) instead
        // of the generic SpaceMenuComponent, which hardcodes every sneat-app
        // extension (Assets, Budget, Contacts, …) — none of which exist here.
        path: '',
        component: RemindiusSpaceMenuComponent,
        outlet: 'menu',
      },
      {
        path: '',
        pathMatch: 'full',
        redirectTo: 'lists',
      },
      {
        // Space-scoped reminders (create → assign → mark-done), backed by the
        // Go facade API + a live Firestore read of this space's reminders.
        path: 'reminders',
        data: { title: 'Reminders' },
        loadComponent: () =>
          import('../reminders/reminders-page.component').then(
            (m) => m.RemindersPageComponent,
          ),
      },
      ...remindiusRoutes,
    ],
  },
];
