import { describe, expect, it } from 'vitest';

import { getApplicationPath, parseApplicationPath } from '@/shared/navigation';

describe('ApplicationAddress', () => {
  it('opens the dashboard at the root address', () => {
    expect(parseApplicationPath('/')).toEqual({ section: 'dashboard' });
  });

  it('keeps the dashboard of a workspace when its path is parsed back', () => {
    const path = getApplicationPath({ section: 'dashboard', workspaceId: 'team' });

    expect(path).toBe('/workspaces/team/dashboard');
    expect(parseApplicationPath(path)).toMatchObject({ section: 'dashboard', workspaceId: 'team' });
  });
});
