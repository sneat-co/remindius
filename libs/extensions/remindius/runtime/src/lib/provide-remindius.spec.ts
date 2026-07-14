import { REMINDIUS_SERVICE } from '@sneat/extension-remindius-contract';
import { ListService } from './services';
import { provideRemindius } from './provide-remindius';

describe('provideRemindius', () => {
  it('provides ListService and binds it to REMINDIUS_SERVICE', () => {
    const providers = provideRemindius();
    expect(providers).toContain(ListService);
    expect(providers).toContainEqual({
      provide: REMINDIUS_SERVICE,
      useExisting: ListService,
    });
  });
});
