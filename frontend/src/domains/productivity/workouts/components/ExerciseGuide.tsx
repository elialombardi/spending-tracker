import { useState } from 'react';
import {
  Alert, Box, Button, Dialog, DialogActions, DialogContent, DialogTitle, Link, Stack, Typography,
} from '@mui/material';
import { findGuide, validImageUrl } from '../exerciseGuides';
import { findPhotos } from '../exercisePhotos';
import { usePhotoCatalog } from './usePhotoCatalog';
import type { Timer } from '../types';
import WgerLibrary from './WgerLibrary';

function CustomImage({ url, name }: { url: string; name: string }) {
  const [status, setStatus] = useState<'hidden' | 'visible' | 'failed'>('hidden');
  if (!validImageUrl(url) || status === 'failed') {
    return <Alert severity="warning">Image unavailable. Check the HTTPS link in Edit Timer.</Alert>;
  }
  return status === 'hidden' ? (
    <Button variant="outlined" onClick={() => setStatus('visible')}>
      Load external image from {new URL(url).hostname}
    </Button>
  ) : (
    <Box component="img" src={url} alt={`Custom reference for ${name}`} referrerPolicy="no-referrer"
      onError={() => setStatus('failed')} sx={{ maxHeight: 320, objectFit: 'contain' }} />
  );
}

function ExercisePhotos({ title }: { title: string }) {
  const { photos, failed } = usePhotoCatalog();
  if (failed) return <Alert severity="warning">Free Exercise DB unavailable. Reopen the guide to retry.</Alert>;
  if (!photos) return <Typography role="status">Looking for exercise photos...</Typography>;
  const match = findPhotos(photos, title);
  if (!match) return <Typography variant="body2">No exact photo match. Choose an English lookup name in Edit Timer.</Typography>;
  return (
    <Stack spacing={1}>
      <Link href="https://github.com/yuhonas/free-exercise-db" target="_blank" rel="noreferrer">
        {match.name} · Free Exercise DB
      </Link>
      <Typography variant="body2">Check that the variation and equipment match your instructions.</Typography>
      {match.images.map((url, index) => (
        <Box key={url} component="img" src={url} alt={`${match.name} · position ${index + 1}`}
          referrerPolicy="no-referrer" loading="lazy" sx={{ maxHeight: 300, objectFit: 'contain' }}
          onError={event => { event.currentTarget.alt = `Photo ${index + 1} unavailable`; }} />
      ))}
    </Stack>
  );
}

export default function ExerciseGuide({ timer, onPause }: { timer: Timer; onPause?: () => void }) {
  const [open, setOpen] = useState(false);
  const lookup = timer.lookupName?.trim() || timer.name;
  const guide = findGuide(lookup);
  const [browse, setBrowse] = useState(false);
  const close = () => { setOpen(false); setBrowse(false); };
  return (
    <>
      <Button size="small" color={onPause ? 'inherit' : 'primary'}
        onClick={() => { onPause?.(); setOpen(true); }}>
        {onPause ? 'Guide' : `${timer.name} · ${guide ? 'Guide' : 'Review'}`}
      </Button>
      {open && <Dialog open onClose={close} fullWidth maxWidth="xs" sx={{ zIndex: 10000 }}>
        <DialogTitle>{timer.name}</DialogTitle>
        <DialogContent>
          <Stack spacing={1.5} sx={{ overflowWrap: 'anywhere' }}>
            {guide ? (
              <>
                <Typography variant="subtitle1">Illustrated variation: {guide.name}</Typography>
                <Box component="svg" viewBox="0 0 260 112" role="img"
                  aria-label={`${guide.name}: starting position on the left, movement on the right`}
                  sx={{ width: '100%', bgcolor: 'action.hover', borderRadius: 2 }}>
                  {[guide.start, guide.finish].map((path, i) => (
                    <g key={i} transform={`translate(${i * 140},0)`}>
                      <path d="M6 107H114" stroke="currentColor" opacity=".4" />
                      {guide.prop && <path d={guide.prop} stroke="currentColor" fill="none" strokeWidth="3" />}
                      <path d={path} stroke="currentColor" fill="none" strokeWidth="6" strokeLinecap="round" strokeLinejoin="round" />
                      <circle cx={guide.heads[i][0]} cy={guide.heads[i][1]} r="8" fill="currentColor" />
                    </g>
                  ))}
                  <path d="M117 55H141M134 48L141 55L134 62" stroke="currentColor" strokeWidth="3" fill="none" />
                </Box>
                {guide.instructions.map((step, index) => <Typography key={step}>{index + 1}. {step}</Typography>)}
                <Link href={guide.source} target="_blank" rel="noopener noreferrer">
                  See {guide.source.includes('nhs.uk') ? 'NHS' : 'ACE'} reference: {guide.name}
                </Link>
              </>
            ) : (
              <Alert severity="warning">No built-in guide. Check the exact variation with a qualified trainer if unsure.</Alert>
            )}
            {(timer.description || timer.imageUrl) && (
              <Typography variant="subtitle2">Custom or imported reference · not verified</Typography>
            )}
            {timer.description && <Typography sx={{ whiteSpace: 'pre-wrap' }}>{timer.description}</Typography>}
            {timer.imageUrl && <CustomImage key={timer.imageUrl} url={timer.imageUrl} name={timer.name} />}
            <ExercisePhotos title={timer.lookupName?.trim() || guide?.name || timer.name} />
            {!guide || browse ? <WgerLibrary title={lookup} /> :
              <Button variant="outlined" onClick={() => setBrowse(true)}>Browse wger library</Button>}
            <Typography variant="body2">Skip the exercise if you’re unsure of the movement. Stop if you feel pain or dizziness.</Typography>
            {onPause && <Typography variant="body2">Timer paused. Press Play when ready.</Typography>}
          </Stack>
        </DialogContent>
        <DialogActions><Button onClick={close}>Close</Button></DialogActions>
      </Dialog>}
    </>
  );
}
