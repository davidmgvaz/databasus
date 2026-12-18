import type { ApplicationSection } from '@/shared/navigation/ApplicationAddress';

// The section `/` opens. It stands in its own file so that the tests of other sections, which start
// at `/`, can open theirs.
export const LANDING_SECTION: ApplicationSection = 'dashboard';
