import { NgModule } from '@angular/core';
import {
  IRemindiusAppStateService,
  RemindiusAppStateService,
} from './remindius-app-state.service';

// Provides the template UI-state service. The concrete ListService is no longer
// provided here — it is bound to the REMINDIUS_SERVICE contract token by
// provideRemindiusInternal() at app bootstrap (the app is the composition root).
@NgModule({
  providers: [
    {
      provide: IRemindiusAppStateService,
      useClass: RemindiusAppStateService,
    },
  ],
})
export class RemindiusCoreServicesModule {}
