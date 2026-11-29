import Stack from '@mui/material/Stack';
import TextField from '@mui/material/TextField';
import Alert from '@mui/material/Alert';
import FormControl from '@mui/material/FormControl';
import InputLabel from '@mui/material/InputLabel';
import Select from '@mui/material/Select';
import MenuItem from '@mui/material/MenuItem';
import Checkbox from '@mui/material/Checkbox';
import FormControlLabel from '@mui/material/FormControlLabel';
import Link from '@mui/material/Link';
import OpenInNewRoundedIcon from '@mui/icons-material/OpenInNewRounded';
import Typography from '@mui/material/Typography';
import Divider from '@mui/material/Divider';
import { DatePicker } from '@mui/x-date-pickers/DatePicker';
import { format, isValid, parseISO } from 'date-fns';
import { NoteEditorToolbar } from './NoteEditorToolbar';
import { NotePreview } from './NotePreview';
import { getBookmarkURL, isNoteType, NoteFolderTree, NoteStyle, NoteType, noteTypeLabels } from '../../types/notes';

type NoteEditorProps = {
    title: string;
    content: string;
    url: string;
    onURLChange: (value: string) => void;
    style: NoteStyle;
    noteType: NoteType;
    onTypeChange: (value: NoteType) => void;
    description: string;
    endDate: string;
    completed: boolean;
    onDescriptionChange: (value: string) => void;
    onEndDateChange: (value: string) => void;
    onCompletedChange: (value: boolean) => void;
    canWrite: boolean;
    errorMessage: string;
    onTitleChange: (value: string) => void;
    onContentChange: (value: string) => void;
    onStyleChange: (style: NoteStyle) => void;
    tree?: NoteFolderTree[];
    selectedFolderID?: number | null;
    onFolderChange?: (id: number | null) => void;
};

export function NoteEditor({
    title,
    content,
    url,
    onURLChange,
    style,
    noteType,
    onTypeChange,
    description,
    endDate,
    completed,
    onDescriptionChange,
    onEndDateChange,
    onCompletedChange,
    canWrite,
    errorMessage,
    onTitleChange,
    onContentChange,
    onStyleChange,
    tree = [],
    selectedFolderID,
    onFolderChange,
}: NoteEditorProps) {

    function buildOptions(nodes: NoteFolderTree[], depth = 0, acc: { id: number; label: string }[] = []) {
        for (const node of nodes) {
            const prefix = depth > 0 ? '—'.repeat(depth) + ' ' : '';
            acc.push({ id: node.id, label: `${prefix}${node.name}` });
            if (node.children && node.children.length) buildOptions(node.children, depth + 1, acc);
        }
        return acc;
    }

    const folderOptions = buildOptions(tree || []);
    const bookmarkURL = getBookmarkURL(url);
    return (
        <Stack spacing={2}>
            {errorMessage && <Alert severity="error">{errorMessage}</Alert>}

            <TextField
                select
                label="Item type"
                value={noteType}
                disabled={!canWrite}
                onChange={(e) => {
                    if (isNoteType(e.target.value)) onTypeChange(e.target.value);
                }}
            >
                {Object.entries(noteTypeLabels).map(([value, label]) => (
                    <MenuItem key={value} value={value}>{label}</MenuItem>
                ))}
            </TextField>
            <TextField
                autoFocus
                label={noteType === 'diary' ? 'Note title' : 'Title'}
                required
                value={title}
                disabled={!canWrite}
                onChange={(e) => onTitleChange(e.target.value)}
                slotProps={{ htmlInput: { maxLength: 200 } }}
            />

            {(noteType === 'buy_list' || noteType === 'tasks_list') && (
                <FormControlLabel
                    label={noteType === 'buy_list' ? 'Purchased' : 'Done'}
                    control={<Checkbox checked={completed} disabled={!canWrite} onChange={(e) => onCompletedChange(e.target.checked)} />}
                />
            )}

            {noteType === 'links' && (
                <>
                    <TextField
                        label="URL"
                        type="url"
                        required
                        value={url}
                        disabled={!canWrite}
                        onChange={(e) => onURLChange(e.target.value)}
                        placeholder="https://example.com"
                        error={!!url && !bookmarkURL}
                        helperText={url && !bookmarkURL ? 'Enter a complete HTTP or HTTPS URL without credentials or spaces.' : 'Save a website to come back to later.'}
                    />
                    <TextField
                        label="Description"
                        multiline
                        minRows={3}
                        value={description}
                        disabled={!canWrite}
                        onChange={(e) => onDescriptionChange(e.target.value)}
                        placeholder="What makes this link worth keeping?"
                    />
                    {bookmarkURL && (
                        <Link href={bookmarkURL} target="_blank" rel="noopener noreferrer" sx={{ display: 'inline-flex', alignItems: 'center', gap: 1, alignSelf: 'flex-start' }}>
                            Open bookmark <OpenInNewRoundedIcon fontSize="small" />
                        </Link>
                    )}
                </>
            )}

            {noteType === 'tasks_list' && (
                <>
                    <TextField
                        label="Description"
                        multiline
                        minRows={3}
                        value={description}
                        disabled={!canWrite}
                        onChange={(e) => onDescriptionChange(e.target.value)}
                    />
                    <DatePicker
                        label="End date (optional)"
                        value={endDate ? parseISO(endDate) : null}
                        disabled={!canWrite}
                        onChange={(date) => onEndDateChange(date ? (isValid(date) ? format(date, 'yyyy-MM-dd') : 'invalid') : '')}
                        slotProps={{ field: { clearable: true }, textField: { fullWidth: true } }}
                    />
                </>
            )}

            {noteType === 'diary' && (
                <>
                    <NoteEditorToolbar style={style} canWrite={canWrite} onStyleChange={onStyleChange} />
                    <TextField
                        label="Content"
                        multiline
                        minRows={12}
                        value={content}
                        disabled={!canWrite}
                        onChange={(e) => onContentChange(e.target.value)}
                        placeholder="Write your thoughts here. Multiline notes are fully supported."
                    />
                    <NotePreview content={content} style={style} />
                </>
            )}
            <Divider />
            <Typography variant="overline" color="text.secondary">Organization</Typography>
            <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} sx={{ alignItems: 'flex-start' }}>
                <FormControl fullWidth sx={{ flex: 2 }}>
                    <InputLabel id="notes-folder-label">Folder</InputLabel>
                    <Select
                        labelId="notes-folder-label"
                        label="Folder"
                        value={selectedFolderID ?? ''}
                        onChange={(e) => onFolderChange?.(Number(e.target.value))}
                        disabled={!canWrite}
                    >
                        {folderOptions.map((opt) => (
                            <MenuItem key={opt.id} value={opt.id}>{opt.label}</MenuItem>
                        ))}
                    </Select>
                </FormControl>
            </Stack>
        </Stack>
    );
}