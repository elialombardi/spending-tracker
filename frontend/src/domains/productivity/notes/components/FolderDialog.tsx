import Dialog from '@mui/material/Dialog';
import DialogActions from '@mui/material/DialogActions';
import DialogContent from '@mui/material/DialogContent';
import DialogTitle from '@mui/material/DialogTitle';
import TextField from '@mui/material/TextField';
import Button from '@mui/material/Button';
import Alert from '@mui/material/Alert';

type FolderDialogProps = {
    open: boolean;
    mode: 'create' | 'rename';
    folderName: string;
    errorMessage: string;
    isSaving: boolean;
    onClose: () => void;
    onChange: (value: string) => void;
    onSubmit: () => void;
};

export function FolderDialog({
    open,
    mode,
    folderName,
    errorMessage,
    isSaving,
    onClose,
    onChange,
    onSubmit,
}: FolderDialogProps) {
    return (
        <Dialog
            open={open}
            onClose={onClose}
            fullWidth
            maxWidth="xs"
            slotProps={{
                paper: {
                    component: 'form',
                    onSubmit: (event) => {
                        event.preventDefault();
                        onSubmit();
                    },
                },
            }}
        >
            <DialogTitle>{mode === 'create' ? 'Create folder' : 'Edit folder'}</DialogTitle>
            <DialogContent>
                {errorMessage && <Alert severity="error">{errorMessage}</Alert>}
                <TextField
                    autoFocus
                    fullWidth
                    margin="dense"
                    label="Folder name"
                    value={folderName}
                    onChange={(e) => onChange(e.target.value)}
                    disabled={isSaving}
                />
            </DialogContent>
            <DialogActions>
                <Button type="button" onClick={onClose}>Cancel</Button>
                <Button
                    variant="contained"
                    type="submit"
                    disabled={!folderName.trim() || isSaving}
                >
                    Save
                </Button>
            </DialogActions>
        </Dialog>
    );
}