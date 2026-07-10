import { REMINDIUS_SERVICE } from '@sneat/extension-remindius-contract';
import { ListService } from './services';
import { provideRemindiusInternal } from './provide-remindius-internal';

describe('provideRemindiusInternal', () => {
  it('provides ListService and binds it to REMINDIUS_SERVICE', () => {
    const providers = provideRemindiusInternal();
    expect(providers).toContain(ListService);
    expect(providers).toContainEqual({
      provide: REMINDIUS_SERVICE,
      useExisting: ListService,
    });
  });
});
