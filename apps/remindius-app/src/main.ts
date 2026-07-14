// Main entry point for template.app
import { bootstrapApplication } from '@angular/platform-browser';
import { provideRouter } from '@angular/router';
import { SneatApiBaseUrl } from '@sneat/api';
import {
  getStandardSneatProviders,
  provideAppInfo,
  provideRolesByType,
} from '@sneat/app';
import type { SneatApp } from '@sneat/core';
import { authRoutes } from '@sneat/auth-ui';
import { provideContactus } from '@sneat/extension-contactus';
import { provideRemindius } from '@sneat/extension-remindius';
import { App } from './app/app';
import { appRoutes } from './app/app.routes';
import { remindiusAppEnvironmentConfig } from './environments/environment';
import { registerIonicons } from './register-ionicons';

bootstrapApplication(App, {
  providers: [
    ...getStandardSneatProviders(remindiusAppEnvironmentConfig),
    // BRIDGE — remove once @sneat/api + @sneat/app are bumped past the version
    // where DefaultSneatAppApiBaseUrl flipped to api.sneat.cloud (remindius is
    // pinned to 0.9.0, which still defaults to the retired api.sneat.ws). The
    // ecosystem moved the API to the dedicated api.sneat.cloud zone; the old
    // api.sneat.ws served a stale binary. This override wins because it comes
    // AFTER getStandardSneatProviders, which provides the same token
    // (Angular = last-provider-wins).
    { provide: SneatApiBaseUrl, useValue: 'https://api.sneat.cloud/v0/' },
    // Bind the template contract token (REMINDIUS_SERVICE) to its concrete
    // implementation. The app is the composition root and may wire the runtime.
    ...provideContactus(),
    ...provideRemindius(),
    // `as SneatApp`: the template's placeholder appId isn't in @sneat/core's
    // SneatApp union yet. Remove the cast once @sneat/core allows any string
    // (or once the renamed app's id is registered).
    provideAppInfo({ appId: 'remindius' as SneatApp, appTitle: 'Remindius.app' }),
    provideRouter([...appRoutes, ...authRoutes]),
    provideRolesByType(undefined),
  ],
}).catch((err) => console.error(err));

registerIonicons();
