import React from 'react';
import { Box, Dialog, Button, Typography } from '@mui/material';

interface AutoSaveRestoreDialogProps {
  open: boolean;
  onRestore: () => void;
  onDiscard: () => void;
}

export const AutoSaveRestoreDialog: React.FC<AutoSaveRestoreDialogProps> = ({
  open,
  onRestore,
  onDiscard,
}) => {
  return (
    <Dialog open={open} aria-labelledby="restore-diary-title">
      <Box sx={{ p: 4, maxWidth: 500, textAlign: 'center' }}>
        <Typography id="restore-diary-title" variant="h5" component="h3" gutterBottom>
          Restore Unsaved Content?
        </Typography>
        <Typography variant="body1" sx={{ mb: 3 }}>
          You have unsaved content from a previous session. Would you like to restore it?
        </Typography>
        <Box sx={{ display: 'flex', gap: 2, justifyContent: 'center' }}>
          <Button
            autoFocus
            variant="contained"
            color="primary"
            onClick={onRestore}
          >
            Restore
          </Button>
          <Button
            variant="outlined"
            color="secondary"
            onClick={onDiscard}
          >
            Discard
          </Button>
        </Box>
      </Box>
    </Dialog>
  );
};