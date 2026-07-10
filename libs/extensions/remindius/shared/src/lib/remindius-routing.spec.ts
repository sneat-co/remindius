import { remindiusRoutes } from './remindius-routing';

describe('remindiusRoutes', () => {
  it('exposes the lists overview route', () => {
    expect(remindiusRoutes.some((r) => r.path === 'lists')).toBe(true);
  });

  it('exposes the list detail route with listType + listID params', () => {
    expect(
      remindiusRoutes.some((r) => r.path === 'list/:listType/:listID'),
    ).toBe(true);
  });

  it('lazy-loads every route via loadComponent', () => {
    for (const route of remindiusRoutes) {
      expect(typeof route.loadComponent).toBe('function');
    }
  });
});
