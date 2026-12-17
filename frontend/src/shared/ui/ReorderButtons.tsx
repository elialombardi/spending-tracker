import ArrowDownward from '@mui/icons-material/ArrowDownward';
import ArrowUpward from '@mui/icons-material/ArrowUpward';
import IconButton from '@mui/material/IconButton';
import Stack from '@mui/material/Stack';

interface ReorderButtonsProps {
  label: string;
  index: number;
  count: number;
  busy?: boolean;
  onMove: (offset: number) => void;
}

export default function ReorderButtons({ label, index, count, busy, onMove }: ReorderButtonsProps) {
  if (count < 2) return null;

  return (
    <Stack direction="row">
      {[-1, 1].map(offset => {
        const disabled = busy || index + offset < 0 || index + offset >= count;
        const direction = offset < 0 ? 'up' : 'down';
        return (
          <IconButton
            key={direction}
            size="small"
            aria-label={`Move ${label} ${direction}`}
            aria-disabled={disabled}
            sx={disabled ? { color: 'action.disabled', cursor: 'default' } : undefined}
            onClick={() => { if (!disabled) onMove(offset); }}
          >
            {offset < 0 ? <ArrowUpward fontSize="small" /> : <ArrowDownward fontSize="small" />}
          </IconButton>
        );
      })}
    </Stack>
  );
}
