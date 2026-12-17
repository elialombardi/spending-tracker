import Checkbox from '@mui/material/Checkbox';
import ArrowForwardRoundedIcon from '@mui/icons-material/ArrowForwardRounded';
import Box from '@mui/material/Box';
import Stack from '@mui/material/Stack';
import { alpha } from '@mui/material/styles';
import List from '@mui/material/List';
import ListItem from '@mui/material/ListItem';
import ListItemButton from '@mui/material/ListItemButton';
import ListItemIcon from '@mui/material/ListItemIcon';
import ListItemText from '@mui/material/ListItemText';
import Typography from '@mui/material/Typography';
import IconButton from '@mui/material/IconButton';
import Tooltip from '@mui/material/Tooltip';
import OpenInNewRoundedIcon from '@mui/icons-material/OpenInNewRounded';
import EditOutlinedIcon from '@mui/icons-material/EditOutlined';
import FolderOutlinedIcon from '@mui/icons-material/FolderOutlined';
import { getBookmarkURL, Note, NoteFolderTree, noteTypeLabels } from '../types';
import { noteTypeAppearance } from './types';
import { useReorderDrag } from './useReorderDrag';
import ReorderButtons from '../../../../shared/ui/ReorderButtons';

type NoteListProps = {
    folder: NoteFolderTree;
    selectedNoteID: number | null;
    canWrite: boolean;
    isBusy: boolean;
    onSelectNote: (note: Note) => void;
    onToggleCompleted: (note: Note) => void;
    onMoveNote: (noteId: number, offset: number) => void;
};

export function NoteList({ folder, selectedNoteID, canWrite, isBusy, onSelectNote, onToggleCompleted, onMoveNote }: NoteListProps) {
    const drag = useReorderDrag<Note, number>(canWrite && !isBusy && folder.notes.length > 1,
        (_event, source, target) => {
            const from = folder.notes.findIndex(note => note.id === source.id);
            return from === -1 ? null : folder.notes.indexOf(target) - from;
        }, (source, _target, offset) => onMoveNote(source.id, offset));
    if (folder.notes.length === 0) {
        return (
            <Stack spacing={1} sx={{ alignItems: 'center', textAlign: 'center', py: 6, px: 2, border: '1px dashed', borderColor: 'divider', borderRadius: '16px' }}>
                <Box sx={(theme) => ({
                    display: 'grid', placeItems: 'center', width: 56, height: 56, mb: 1,
                    borderRadius: '18px', bgcolor: alpha(theme.palette.primary.main, 0.1), color: theme.palette.primary[theme.palette.mode === 'dark' ? 'light' : 'main'],
                })}>
                    <FolderOutlinedIcon />
                </Box>
                <Typography role="status" data-note-target tabIndex={-1} sx={{ fontWeight: 700 }}>
                    No items in this folder.
                </Typography>
                <Typography color="text.secondary" variant="body2">Add a diary note, todo, bookmark, or buy list item.</Typography>
            </Stack>
        );
    }

    return (
        <List disablePadding aria-label="Folder items">
            {folder.notes.map((note, index) => {
                const { icon: NoteTypeIcon, color } = noteTypeAppearance[note.type];
                const isBookmark = note.type === 'links';
                const hasCheckbox = note.type === 'buy_list' || note.type === 'tasks_list';
                const bookmarkURL = isBookmark ? getBookmarkURL(note.url ?? '') : null;
                const detail = isBookmark ? (note.url || 'Add a URL to this bookmark')
                    : note.type === 'diary' && note.updatedAt ? `Updated ${new Date(note.updatedAt).toLocaleString()}`
                    : note.type === 'tasks_list' && note.endDate ? `End date: ${note.endDate}` : '';
                return (
                <ListItem key={note.id} disablePadding {...drag.rowProps(note)} sx={(theme) => ({
                    mb: 1, border: '1px solid', borderRadius: '14px', overflow: 'hidden',
                    outline: drag.drop?.id === note.id ? '2px solid' : undefined,
                    outlineColor: 'primary.main',
                    borderColor: selectedNoteID === note.id ? alpha(theme.palette.primary.main, 0.3) : 'divider',
                    bgcolor: 'background.default',
                    transition: theme.transitions.create(['border-color', 'box-shadow']),
                    '&:last-child': { mb: 0 },
                    '&:hover': { borderColor: alpha(theme.palette.primary.main, 0.3), boxShadow: `0 3px 12px ${alpha(theme.palette.text.primary, 0.04)}` },
                    '&[draggable="true"] > .MuiListItemButton-root': { cursor: 'grab', '&:active': { cursor: 'grabbing' } },
                })}>
                    {hasCheckbox && (
                        <ListItemIcon sx={{ minWidth: 44, pl: 1 }}>
                            <Checkbox
                                checked={note.completed}
                                disabled={!canWrite || isBusy}
                                onChange={() => onToggleCompleted(note)}
                                slotProps={{ input: { 'aria-label': `${note.type === 'buy_list' ? 'Purchased' : 'Done'}: ${note.title}` } }}
                            />
                        </ListItemIcon>
                    )}
                    <ListItemButton
                        data-note-target
                        component={isBookmark ? 'a' : 'div'}
                        draggable={isBookmark ? false : undefined}
                        href={isBookmark && !isBusy ? bookmarkURL ?? undefined : undefined}
                        target={isBookmark ? '_blank' : undefined}
                        rel={isBookmark ? 'noopener noreferrer' : undefined}
                        aria-label={bookmarkURL ? `Open bookmark: ${note.title}` : undefined}
                        selected={selectedNoteID === note.id}
                        disabled={isBusy || (isBookmark && !bookmarkURL)}
                        onClick={isBookmark ? undefined : () => onSelectNote(note)}
                        sx={(theme) => ({
                            gap: 1.5, py: 1.75, minHeight: 72,
                            '&.Mui-selected': { bgcolor: alpha(theme.palette.primary.main, 0.05) },
                            '&.Mui-focusVisible': { outline: '2px solid', outlineColor: 'primary.main', outlineOffset: -2 },
                        })}
                    >
                        {!hasCheckbox && (
                            <Box sx={(theme) => ({
                                display: 'grid', placeItems: 'center', width: 40, height: 40, flexShrink: 0,
                                borderRadius: '12px', bgcolor: alpha(theme.palette[color].main, 0.1), color: theme.palette[color][theme.palette.mode === 'dark' ? 'light' : 'main'],
                            })}>
                                <NoteTypeIcon fontSize="small" />
                            </Box>
                        )}
                        <ListItemText
                            primary={note.title}
                            sx={{ my: 0 }}
                            slotProps={{
                                primary: { variant: 'body2', sx: { fontWeight: 500, textDecoration: hasCheckbox && note.completed ? 'line-through' : 'none', overflowWrap: 'anywhere' } },
                                secondary: { variant: 'caption', sx: { mt: 0.5, overflowWrap: 'anywhere' } },
                            }}
                            secondary={[noteTypeLabels[note.type], detail].filter(Boolean).join(' · ')}
                        />
                        {isBookmark
                            ? <OpenInNewRoundedIcon sx={{ fontSize: 18, color: 'text.secondary', flexShrink: 0 }} />
                            : <ArrowForwardRoundedIcon sx={{ fontSize: 18, color: 'text.secondary', flexShrink: 0 }} />}
                    </ListItemButton>
                    {canWrite && (
                        <ReorderButtons label={note.title} index={index} count={folder.notes.length}
                            busy={isBusy} onMove={offset => onMoveNote(note.id, offset)} />
                    )}
                    {isBookmark && (
                        <Tooltip title={canWrite ? 'Edit bookmark' : 'View bookmark'}>
                            <IconButton
                                data-note-target={!bookmarkURL || undefined}
                                onClick={() => onSelectNote(note)}
                                disabled={isBusy}
                                aria-label={`${canWrite ? 'Edit' : 'View'} bookmark: ${note.title}`}
                                sx={{ mx: 1 }}
                            >
                                <EditOutlinedIcon fontSize="small" />
                            </IconButton>
                        </Tooltip>
                    )}
                </ListItem>
                );
            })}
        </List>
    );
}
