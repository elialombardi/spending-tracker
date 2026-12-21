import { useState } from 'react';
import { Button, Menu, MenuItem } from '@mui/material';
import Sort from '@mui/icons-material/Sort';
import type { SessionSort } from '../sessionOrder';

const options = [
  ['nameAsc', 'Name: A to Z'],
  ['nameDesc', 'Name: Z to A'],
  ['shortest', 'Duration: shortest first'],
  ['longest', 'Duration: longest first'],
] as const;

interface Props {
  onSort: (sort: SessionSort) => void;
  view?: SessionSort | 'manual';
  onManual?: () => void;
  disabled?: boolean;
}

export default function SessionSortMenu({ onSort, view, onManual, disabled }: Props) {
  const [anchor, setAnchor] = useState<HTMLElement | null>(null);
  const label = options.find(([value]) => value === view)?.[1];
  return (
    <>
      <Button size="small" startIcon={<Sort />} disabled={disabled} aria-haspopup="menu"
        onClick={event => setAnchor(event.currentTarget)}>
        {view ? label ?? 'Manual order' : 'Sort workout'}
      </Button>
      <Menu anchorEl={anchor} open={Boolean(anchor)} onClose={() => setAnchor(null)}>
        {onManual && (
          <MenuItem selected={view === 'manual'} onClick={() => { onManual(); setAnchor(null); }}>
            Manual order
          </MenuItem>
        )}
        {options.map(([value, text]) => (
          <MenuItem key={value} selected={view === value} onClick={() => { onSort(value); setAnchor(null); }}>
            {text}
          </MenuItem>
        ))}
      </Menu>
    </>
  );
}
