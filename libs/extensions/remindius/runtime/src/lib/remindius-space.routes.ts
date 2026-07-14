import { Route } from '@angular/router';
import { SpaceComponentBaseParams } from '@sneat/space-components';
import { RemindersPageComponent } from './pages/reminders/reminders-page.component';
import { RemindiusSpaceMenuComponent } from './space-menu/remindius-space-menu.component';
import { remindiusRoutes } from './remindius-routing';

export const remindiusSpaceRoutes: Route[] = [
  {
    path: '',
    providers: [SpaceComponentBaseParams],
    children: [
      {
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
        path: 'reminders',
        data: { title: 'Reminders' },
        component: RemindersPageComponent,
      },
      ...remindiusRoutes,
    ],
  },
];
