import { useState } from 'react';
import { Box, Button, Dialog, DialogActions, DialogContent, DialogTitle, Typography } from '@mui/material';
import KeyboardIcon from '@mui/icons-material/Keyboard';
import NotesWorkspace from './components/NotesWorkspace';

type Props = {
  canWrite: boolean
}

export default function NotesPage({ canWrite }: Props) {
  const [helpOpen, setHelpOpen] = useState(false);
  const shortcuts = [
    ['↑ / ↓', 'Browse folders or items. Down from the toolbar enters the list.'],
    ['Home / End', 'Jump to the first or last row.'],
    ['→', 'Enter the focused folder’s item list.'],
    ['←', 'Return to folders, or go to the parent folder.'],
    ['Enter', 'Select a folder, open an item or follow a bookmark.'],
    ['Tab / Shift+Tab', 'Move between controls, including row actions.'],
    ...(canWrite ? [
      ['Shift+↑ / ↓', 'Move the focused folder up or down among siblings.'],
      ['Shift+→', 'Nest under the previous sibling as its last child.'],
      ['Shift+←', 'Move out one level, just after the parent.'],
      ['Space', 'Toggle a focused checkbox.'],
      ['Enter in editor', 'Save from a single-line field. Multiline fields insert a new line.'],
    ] : []),
    ['?', 'Show shortcuts from the Notes workspace.'],
    ['Esc', 'Close a dialog or editor. Unsaved changes prompt for confirmation.'],
  ];
  return (
    <Box onKeyDown={event => {
      if (event.key === '?' && !event.altKey && !event.ctrlKey && !event.metaKey &&
          event.target instanceof HTMLElement && event.currentTarget.contains(event.target) &&
          !event.target.closest('input, textarea, [contenteditable]')) {
        event.preventDefault();
        setHelpOpen(true);
      }
    }}>
      <Box sx={{ mb: 3, mt: 1, display: 'flex', alignItems: 'center', justifyContent: 'space-between', flexWrap: 'wrap', gap: 1 }}>
        <Box>
          <Typography variant="h5" component="h1" sx={{ fontWeight: 600, mb: 0.5 }}>Notes &amp; lists</Typography>
          <Typography variant="body2" color="text.secondary">
            A little space for your thoughts, plans, and everyday things.
          </Typography>
        </Box>
        <Button startIcon={<KeyboardIcon />} aria-haspopup="dialog" onClick={() => setHelpOpen(true)}>
          Keyboard shortcuts
        </Button>
      </Box>
      <Dialog open={helpOpen} onClose={() => setHelpOpen(false)} aria-labelledby="notes-shortcuts-title">
        <DialogTitle id="notes-shortcuts-title">Notes keyboard shortcuts</DialogTitle>
        <DialogContent>
          <Box component="dl" sx={{ display: 'grid', gridTemplateColumns: 'auto 1fr', gap: 1.5, mt: 0 }}>
            {shortcuts.map(([keys, action]) => (
              <Box key={keys} component="div" sx={{ display: 'contents' }}>
                <Typography component="dt" variant="body2"><kbd>{keys}</kbd></Typography>
                <Typography component="dd" variant="body2">{action}</Typography>
              </Box>
            ))}
          </Box>
          {canWrite && <Typography variant="body2" color="text.secondary">
            Drag a folder to the top or bottom edge of another row to insert before or after it.
            Drop in the center to nest it. All contents move with the folder.
          </Typography>}
        </DialogContent>
        <DialogActions><Button onClick={() => setHelpOpen(false)}>Close</Button></DialogActions>
      </Dialog>
      <NotesWorkspace canWrite={canWrite} />
    </Box>
  );
}
