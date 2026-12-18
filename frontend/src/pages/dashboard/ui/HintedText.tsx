import { Tooltip } from '@mantine/core';
import type { ReactNode } from 'react';

interface Props {
  hint: ReactNode;
  className?: string;
  children: ReactNode;
}

export const HintedText = ({ hint, className, children }: Props) => (
  <Tooltip
    label={hint}
    multiline
    maw={320}
    events={{ hover: true, focus: true, touch: true }}
    disabled={!hint}
  >
    <span tabIndex={0} className={className}>
      {children}
    </span>
  </Tooltip>
);
