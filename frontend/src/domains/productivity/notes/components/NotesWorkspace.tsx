import { useEffect, useLayoutEffect, useMemo, useRef, useState, type KeyboardEvent } from 'react';
import { useSearchParams } from 'react-router-dom';
import Grid from '@mui/material/Grid';
import Paper from '@mui/material/Paper';
import Box from '@mui/material/Box';
import ChevronRightIcon from '@mui/icons-material/ChevronRight';
import Stack from '@mui/material/Stack';
import Typography from '@mui/material/Typography';
import Divider from '@mui/material/Divider';
import Alert from '@mui/material/Alert';
import Button from '@mui/material/Button';
import FolderOutlinedIcon from '@mui/icons-material/FolderOutlined';
import ContentCopyRoundedIcon from '@mui/icons-material/ContentCopyRounded';
import Tooltip from '@mui/material/Tooltip';
import Drawer from '@mui/material/Drawer';
import IconButton from '@mui/material/IconButton';
import CloseRoundedIcon from '@mui/icons-material/CloseRounded';
import Dialog from '@mui/material/Dialog';
import DialogTitle from '@mui/material/DialogTitle';
import DialogContent from '@mui/material/DialogContent';
import DialogContentText from '@mui/material/DialogContentText';
import DialogActions from '@mui/material/DialogActions';
import { isMatch } from 'date-fns';
import { useTheme, alpha } from '@mui/material/styles';
import { notesApi as api } from '../api';
import { FolderPlacement, Note, NoteFolderTree, NoteStyle, NoteType, isNoteType, noteTypeLabels, getBookmarkURL } from '../types';
import { NotesWorkspaceProps, defaultStyle, noteTypeAppearance } from './types';
import { findFolderByID, findFolderFromParam, findNoteByID, reorderItems } from './utils/noteTreeUtils';
import { formatFolderAsText } from './utils/folderExport';
import { useSnackbar } from '../../../../shared/hooks/useSnackbar';
import { FolderActions } from './FolderActions';
import { FolderDialog } from './FolderDialog';
import { FolderList } from './FolderList';
import { NoteActions } from './NoteActions';
import { NoteEditor } from './NoteEditor';
import { NoteList } from './NoteList';

export default function NotesWorkspace({ canWrite }: NotesWorkspaceProps) {
  const theme = useTheme();
  const snackbar = useSnackbar();
  const [searchParams, setSearchParams] = useSearchParams();
  const folderParam = searchParams.get('folderId');
  const [previousFolderParam, setPreviousFolderParam] = useState(folderParam);
  const [isSidebarOpen, setIsSidebarOpen] = useState(true);
  const [tree, setTree] = useState<NoteFolderTree[]>([]);
  const [isLoading, setIsLoading] = useState(true);
  const [isSaving, setIsSaving] = useState(false);
  const [errorMessage, setErrorMessage] = useState('');

  const [selectedNoteID, setSelectedNoteID] = useState<number | null>(null);
  const [isEditorOpen, setIsEditorOpen] = useState(false);
  const [editorFolderID, setEditorFolderID] = useState<number | null>(null);
  const [savedDraft, setSavedDraft] = useState('');
  const [isDiscardDialogOpen, setIsDiscardDialogOpen] = useState(false);

  const [title, setTitle] = useState('');
  const [noteType, setNoteType] = useState<NoteType>('diary');
  const [position, setPosition] = useState('0');
  const [content, setContent] = useState('');
  const [url, setURL] = useState('');
  const [description, setDescription] = useState('');
  const [endDate, setEndDate] = useState('');
  const [completed, setCompleted] = useState(false);
  const [style, setStyle] = useState<NoteStyle>(defaultStyle);

  const [isFolderDialogOpen, setIsFolderDialogOpen] = useState(false);
  const [folderDialogMode, setFolderDialogMode] = useState<'create' | 'rename'>('create');
  const [folderNameDraft, setFolderNameDraft] = useState('');
  const [folderPositionDraft, setFolderPositionDraft] = useState('0');
  const [folderParentID, setFolderParentID] = useState<number | null>(null);

  const selectedFolder = useMemo(
    () => findFolderFromParam(tree, folderParam),
    [folderParam, tree],
  );
  const selectedFolderID = selectedFolder?.id ?? null;
  const workspace = useRef<HTMLDivElement>(null);
  const pendingFocus = useRef<'folders' | 'items' | null>(null);
  const movedFolder = useRef<number | null>(null);
  const editorFolder = editorFolderID ? findFolderByID(tree, editorFolderID) : null;
  const itemLabel = noteTypeLabels[noteType].toLowerCase();
  const isDirty = isEditorOpen && savedDraft !== JSON.stringify([
    editorFolderID, noteType, title, position, content, url, description, endDate, completed, style,
  ]);
  const folderAccent = theme.palette.primary[theme.palette.mode === 'dark' ? 'light' : 'main'];
  const panelSx = {
    borderRadius: '20px',
    bgcolor: 'background.default',
    boxShadow: `0 8px 32px ${alpha(theme.palette.text.primary, 0.04)}`,
  };

  useEffect(() => {
    void reloadTree();
  }, []);

  useEffect(() => {
    if (!isDirty) return;
    const warnBeforeUnload = (event: BeforeUnloadEvent) => {
      event.preventDefault();
      event.returnValue = '';
    };
    window.addEventListener('beforeunload', warnBeforeUnload);
    return () => window.removeEventListener('beforeunload', warnBeforeUnload);
  }, [isDirty]);

  function setSelectedFolderID(id: number | null, replace = false) {
    if (folderParam === (id === null ? null : String(id))) return;
    setSearchParams(previous => {
      const next = new URLSearchParams(previous);
      if (id === null) next.delete('folderId');
      else next.set('folderId', String(id));
      return next;
    }, { replace });
  }

  function selectFolder(id: number) {
    resetEditor();
    setErrorMessage('');
    setSelectedFolderID(id);
  }

  function focusPane(pane: 'folders' | 'items') {
    const selector = pane === 'folders'
      ? '[data-folder-id][aria-current="page"]'
      : '[data-note-target]:not([aria-disabled="true"])';
    workspace.current?.querySelector<HTMLElement>(selector)?.focus();
  }

  useLayoutEffect(() => {
    if (pendingFocus.current) {
      focusPane(pendingFocus.current);
      pendingFocus.current = null;
    }
  }, [selectedFolderID, isSidebarOpen]);

  useLayoutEffect(() => {
    if (!isSaving && movedFolder.current !== null) {
      workspace.current?.querySelector<HTMLElement>(`[data-folder-id="${movedFolder.current}"]`)?.focus();
      movedFolder.current = null;
    }
  }, [isSaving]);

  function navigateRows(event: KeyboardEvent<HTMLDivElement>) {
    if (event.defaultPrevented || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey ||
        isLoading || isSaving || isEditorOpen || !(event.target instanceof HTMLElement)) return;
    const root = event.currentTarget;
    const target = event.target;
    if (!root.contains(target)) return;
    const folders = target.closest('[data-pane="folders"]');
    if (!folders && !target.closest('[data-pane="items"]')) return;
    const selector = folders ? '[data-folder-id]' : '[data-note-target]:not([aria-disabled="true"])';
    const row = target.closest('li')?.querySelector<HTMLElement>(selector);

    if (event.key === 'ArrowRight' && row?.dataset.folderId) {
      event.preventDefault();
      const id = Number(row.dataset.folderId);
      if (id === selectedFolderID) focusPane('items');
      else {
        pendingFocus.current = 'items';
        selectFolder(id);
      }
    } else if (event.key === 'ArrowLeft' && folders && row) {
      event.preventDefault();
      row.closest('li')?.parentElement?.closest('li')?.querySelector<HTMLElement>('[data-folder-id]')?.focus();
    } else if (event.key === 'ArrowLeft' && !folders && selectedFolderID) {
      event.preventDefault();
      if (isSidebarOpen) focusPane('folders');
      else {
        pendingFocus.current = 'folders';
        setIsSidebarOpen(true);
      }
    } else if (['ArrowUp', 'ArrowDown', 'Home', 'End'].includes(event.key)) {
      const rows = Array.from(root.querySelectorAll<HTMLElement>(selector));
      if (!rows.length || (!row && event.key === 'ArrowUp')) return;
      event.preventDefault();
      const index = row ? rows.indexOf(row) : -1;
      const next = event.key === 'Home' ? 0 : event.key === 'End' ? rows.length - 1
        : index + (event.key === 'ArrowDown' ? 1 : -1);
      rows[next]?.focus();
    }
  }

  async function reloadTree(noteToReselect?: number, forceFolderReset = false) {
    setIsLoading(true);
    setErrorMessage('');
    try {
      const response = await api.listNotesTree();
      const nextTree = Array.isArray(response) ? response : [];
      setTree(nextTree);

      if (forceFolderReset || folderParam === null) {
        setSelectedFolderID(nextTree[0]?.id ?? null, true);
      }
      if (noteToReselect) {
        const selected = findNoteByID(nextTree, noteToReselect);
        if (selected) {
          setPreviousFolderParam(String(selected.folderId));
          setSelectedNoteID(selected.note.id);
          setSelectedFolderID(selected.folderId);
          loadNote(selected.note);
        }
      }
      return nextTree;
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : 'Failed to load notes.');
    } finally {
      setIsLoading(false);
    }
  }

  function startNewNote(type: NoteType) {
    resetEditor(type);
    setEditorFolderID(selectedFolderID);
    setSavedDraft(JSON.stringify([selectedFolderID, type, '', '0', '', '', '', '', false, defaultStyle]));
    setIsEditorOpen(true);
  }

  function requestCloseEditor() {
    if (isSaving) return;
    if (isDirty) {
      setIsDiscardDialogOpen(true);
    } else {
      closeEditor();
    }
  }

  function closeEditor() {
    setIsEditorOpen(false);
    setIsDiscardDialogOpen(false);
  }

  function resetEditor(type: NoteType = 'diary') {
    setIsEditorOpen(false);
    setIsDiscardDialogOpen(false);
    setEditorFolderID(null);
    setSelectedNoteID(null);
    setTitle('');
    setNoteType(type);
    setPosition('0');
    setContent('');
    setURL('');
    setDescription('');
    setEndDate('');
    setCompleted(false);
    setStyle(defaultStyle);
  }

  // Reset drafts before rendering a folder reached through browser history.
  if (previousFolderParam !== folderParam) {
    setPreviousFolderParam(folderParam);
    resetEditor();
    setErrorMessage('');
  }

  function pickNote(note: Note, folderID: number) {
    setIsEditorOpen(true);
    setSelectedFolderID(folderID);
    setSelectedNoteID(note.id);
    loadNote(note);
  }

  function loadNote(note: Note) {
    setEditorFolderID(note.folderId);
    setTitle(note.title);
    setNoteType(note.type);
    setPosition(String(note.position));
    setContent(note.content);
    setURL(note.url ?? '');
    setDescription(note.description ?? '');
    setEndDate(note.endDate ?? '');
    setCompleted(note.completed);
    setStyle(note.style || defaultStyle);
    setSavedDraft(JSON.stringify([
      note.folderId, note.type, note.title, String(note.position), note.content, note.url ?? '',
      note.description ?? '', note.endDate ?? '', note.completed, note.style || defaultStyle,
    ]));
  }

  async function handleSaveNote() {
    if (!canWrite || isSaving) return;
    if (!title.trim()) {
      setErrorMessage('Title is required.');
      return;
    }
    if (!editorFolderID) {
      setErrorMessage('Select a folder first.');
      return;
    }
    const nextPosition = Number(position);
    if (!position.trim() || !Number.isSafeInteger(nextPosition) || nextPosition < 0) {
      setErrorMessage('Position must be a non-negative integer.');
      return;
    }
    if (noteType === 'tasks_list' && endDate && !isMatch(endDate, 'yyyy-MM-dd')) {
      setErrorMessage('End date must be a valid date.');
      return;
    }
    if (noteType === 'links' && !getBookmarkURL(url)) {
      setErrorMessage('Enter a complete HTTP or HTTPS URL without credentials or spaces.');
      return;
    }
    setIsSaving(true);
    setErrorMessage('');
    try {
      const fields = noteType === 'diary' ? { content, style }
        : noteType === 'links' ? { url: url.trim(), description: description === '' ? null : description }
        : noteType === 'tasks_list' ? { description: description === '' ? null : description, endDate, completed }
          : { completed };
      const payload = { folderId: editorFolderID, type: noteType, title: title.trim(), position: nextPosition, ...fields };
      if (selectedNoteID) {
        const updated = await api.updateNote(selectedNoteID, payload);
        await reloadTree(updated?.id);
      } else {
        const created = await api.createNote(payload);
        await reloadTree(created?.id);
      }
      closeEditor();
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : 'Failed to save note.');
    } finally {
      setIsSaving(false);
    }
  }

  async function handleCopyFolderAsText() {
    if (!selectedFolder) return;
    try {
      await navigator.clipboard.writeText(formatFolderAsText(selectedFolder));
      snackbar.success(`Copied ${selectedFolder.notes.length} ${selectedFolder.notes.length === 1 ? 'item' : 'items'} from "${selectedFolder.name}".`);
    } catch {
      snackbar.error('Could not copy to the clipboard.');
    }
  }

  async function handleToggleCompleted(note: Note) {
    if (!canWrite || isSaving) return;
    setIsSaving(true);
    setErrorMessage('');
    try {
      const updated = await api.updateNote(note.id, { completed: !note.completed });
      if (selectedNoteID === note.id) setCompleted(updated.completed);
      await reloadTree();
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : 'Failed to update item.');
    } finally {
      setIsSaving(false);
    }
  }

  async function moveFolder(id: number, targetId: number, placement: FolderPlacement) {
    if (!canWrite || isSaving || isLoading) return;
    setIsSaving(true);
    setErrorMessage('');
    movedFolder.current = id;
    try {
      await api.updateNoteFolder(id, { move: { targetId, placement } });
      await reloadTree();
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : 'Failed to move folder.');
    } finally {
      setIsSaving(false);
    }
  }

  async function moveNote(items: Note[], id: number, offset: number) {
    if (!canWrite || isSaving || isLoading) return;
    setIsSaving(true);
    setErrorMessage('');
    try {
      await reorderItems(items, id, offset, (itemID, position) => api.updateNote(itemID, { position }));
      const nextTree = await reloadTree();
      if (selectedNoteID && nextTree) {
        const selected = findNoteByID(nextTree, selectedNoteID);
        if (selected) setPosition(String(selected.note.position));
      }
    } catch (error) {
      // Earlier writes may have succeeded; reconcile without discarding editor drafts.
      const nextTree = await reloadTree();
      if (selectedNoteID && nextTree) {
        const selected = findNoteByID(nextTree, selectedNoteID);
        if (selected) setPosition(String(selected.note.position));
      }
      setErrorMessage(error instanceof Error ? error.message : 'Failed to reorder items.');
    } finally {
      setIsSaving(false);
    }
  }

  async function handleDeleteNote() {
    if (!selectedNoteID) return;
    setIsSaving(true);
    setErrorMessage('');
    try {
      await api.deleteNote(selectedNoteID);
      closeEditor();
      await reloadTree();
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : 'Failed to delete note.');
    } finally {
      setIsSaving(false);
    }
  }

  async function handleDeleteFolder() {
    if (!selectedFolderID) return;
    setIsSaving(true);
    setErrorMessage('');
    try {
      await api.deleteNoteFolder(selectedFolderID);
      resetEditor();
      await reloadTree(undefined, true);
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : 'Failed to delete folder.');
    } finally {
      setIsSaving(false);
    }
  }

  async function submitFolderDialog() {
    if (!folderNameDraft.trim()) return;
    const nextPosition = Number(folderPositionDraft);
    if (!folderPositionDraft.trim() || !Number.isSafeInteger(nextPosition) || nextPosition < 0) {
      setErrorMessage('Folder position must be a non-negative integer.');
      return;
    }
    setIsSaving(true);
    setErrorMessage('');
    try {
      if (folderDialogMode === 'create') {
        await api.createNoteFolder({
          name: folderNameDraft.trim(),
          position: nextPosition,
          parentId: folderParentID ?? undefined,
        });
      } else if (selectedFolderID) {
        await api.updateNoteFolder(selectedFolderID, { name: folderNameDraft.trim(), position: nextPosition });
      }
      setIsFolderDialogOpen(false);
      setFolderNameDraft('');
      setFolderPositionDraft('0');
      await reloadTree();
    } catch (error) {
      setErrorMessage(error instanceof Error ? error.message : 'Failed to save folder.');
    } finally {
      setIsSaving(false);
    }
  }

  return (
    <Grid ref={workspace} onKeyDown={navigateRows} container spacing={2.5} sx={{ alignItems: 'flex-start' }}>
      {/* Folder List Panel */}
      <Grid component="aside" data-pane="folders" aria-label="Note folders" size={{ xs: 12, md: 3 }} sx={{ display: isSidebarOpen ? 'block' : 'none' }}>
        <Paper sx={{ ...panelSx, overflow: 'hidden', backgroundImage: `linear-gradient(180deg, ${alpha(theme.palette.primary.main, 0.04)}, transparent 220px)` }} variant="outlined">
            <FolderActions
              canWrite={canWrite && !isSaving}
              selectedFolder={selectedFolder}
              isSidebarOpen={isSidebarOpen}
              onToggleSidebar={() => setIsSidebarOpen((s) => !s)}
              onOpenCreateDialog={() => {
                setErrorMessage('');
                setFolderParentID(selectedFolderID);
                setFolderDialogMode('create');
                setFolderNameDraft('');
                setFolderPositionDraft('0');
                setIsFolderDialogOpen(true);
              }}
              onOpenCreateRootDialog={() => {
                setErrorMessage('');
                setFolderParentID(null);
                setFolderDialogMode('create');
                setFolderNameDraft('');
                setFolderPositionDraft('0');
                setIsFolderDialogOpen(true);
              }}
              onOpenRenameDialog={(name) => {
                setErrorMessage('');
                setFolderDialogMode('rename');
                setFolderNameDraft(name);
                setFolderPositionDraft(String(selectedFolder?.position ?? 0));
                setIsFolderDialogOpen(true);
              }}
              onDeleteFolder={handleDeleteFolder}
            />
          <Divider sx={{ mx: 2.5 }} />
          <FolderList
            tree={tree}
            isLoading={isLoading}
            canWrite={canWrite}
            isBusy={isSaving || isLoading}
            onMoveFolder={moveFolder}
            selectedFolderID={selectedFolderID}
            onSelectFolder={selectFolder}
          />
        </Paper>
      </Grid>

      {/* Folder items and editor */}
      <Grid component="section" data-pane="items" aria-label="Folder contents" size={{ xs: 12, md: isSidebarOpen ? 9 : 12 }}>
        <Stack spacing={2}>
          {!isSidebarOpen && (
            <Button
              aria-label="Expand sidebar"
              startIcon={<ChevronRightIcon />}
              onClick={() => setIsSidebarOpen(true)}
              sx={{ alignSelf: 'flex-start', borderRadius: '10px' }}
            >
              Show folders
            </Button>
          )}
          {errorMessage && <Alert severity="error">{errorMessage}</Alert>}
          {!isLoading && folderParam !== null && !selectedFolder && (
            <Alert severity="warning">The folder in this link is invalid or no longer exists. Select another folder.</Alert>
          )}
          {selectedFolder ? (
            <>
              <Paper component="section" aria-label="Folder item list" variant="outlined" sx={{ ...panelSx, p: { xs: 2, sm: 3 } }}>
                <Stack direction={{ xs: 'column', sm: 'row' }} spacing={2} sx={{ justifyContent: 'space-between', alignItems: { sm: 'center' }, mb: 3 }}>
                  <Stack direction="row" spacing={2} sx={{ alignItems: 'center', minWidth: 0 }}>
                    <Box sx={{
                      width: 52, height: 52, flexShrink: 0, borderRadius: '16px', display: 'grid', placeItems: 'center',
                      color: folderAccent, bgcolor: alpha(folderAccent, 0.12),
                    }}>
                      <FolderOutlinedIcon sx={{ fontSize: 28 }} />
                    </Box>
                    <Box sx={{ minWidth: 0 }}>
                      <Typography variant="h6" component="h2" sx={{ fontWeight: 600, overflowWrap: 'anywhere', mb: 0.75 }}>{selectedFolder.name}</Typography>
                      <Stack direction="row" spacing={1} sx={{ alignItems: 'center', flexWrap: 'wrap' }}>
                        <Typography variant="caption" color="text.secondary">
                          {selectedFolder.notes.length} {selectedFolder.notes.length === 1 ? 'item' : 'items'}
                        </Typography>
                      </Stack>
                    </Box>
                  </Stack>
                  <Stack direction="row" spacing={1} sx={{ alignItems: 'center', flexShrink: 0 }}>
                    <Tooltip title="Copy this list as plain text">
                      <span>
                        <IconButton
                          aria-label="Copy list as text"
                          onClick={handleCopyFolderAsText}
                          disabled={isLoading || selectedFolder.notes.length === 0}
                          sx={{ border: 1, borderColor: 'divider', borderRadius: '12px', width: 44, height: 44 }}
                        >
                          <ContentCopyRoundedIcon fontSize="small" />
                        </IconButton>
                      </span>
                    </Tooltip>
                  </Stack>
                </Stack>
                {!isEditorOpen && (
                  <Stack direction="row" role="group" aria-label="Create a folder item" sx={{ gap: 1, flexWrap: 'wrap', mb: 2 }}>
                    {Object.keys(noteTypeLabels).filter(isNoteType).map(type => {
                      const Icon = noteTypeAppearance[type].icon;
                      return (
                        <Button key={type} variant="outlined" startIcon={<Icon />} onClick={() => startNewNote(type)} disabled={!canWrite || isSaving || isLoading}>
                          New {noteTypeLabels[type].toLowerCase()}
                        </Button>
                      );
                    })}
                  </Stack>
                )}
                <NoteList
                  folder={selectedFolder}
                  selectedNoteID={selectedNoteID}
                  canWrite={canWrite}
                  isBusy={isSaving || isLoading}
                  onSelectNote={(note) => pickNote(note, selectedFolder.id)}
                  onToggleCompleted={handleToggleCompleted}
                  onMoveNote={(id, offset) => moveNote(selectedFolder.notes, id, offset)}
                />
              </Paper>
            </>
          ) : (
            <Typography role="status" color="text.secondary" sx={{ p: 2 }}>
              {isLoading ? 'Loading folders...' : 'Select or create a folder to view its items.'}
            </Typography>
          )}
        </Stack>
      </Grid>

      <Drawer
        anchor="right"
        open={isEditorOpen}
        onClose={requestCloseEditor}
        slotProps={{
          transition: { onExited: () => resetEditor() },
          paper: {
            role: 'dialog',
            'aria-modal': true,
            'aria-labelledby': 'note-editor-title',
            sx: {
              width: { xs: '100%', sm: 580, md: 640 }, maxWidth: '100%',
              borderRadius: { xs: 0, sm: '24px 0 0 24px' },
              bgcolor: 'background.default', backgroundImage: 'none',
            },
          },
        }}
      >
        <Stack direction="row" spacing={2} sx={{ px: { xs: 2, sm: 3 }, py: 2, alignItems: 'center', borderBottom: 1, borderColor: 'divider' }}>
          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Typography id="note-editor-title" variant="h5" component="h2" sx={{ fontWeight: 700 }}>
              {canWrite ? (selectedNoteID ? `Edit ${itemLabel}` : `New ${itemLabel}`) : `View ${itemLabel}`}
            </Typography>
            <Typography variant="body2" color="text.secondary" noWrap>{editorFolder?.name}</Typography>
          </Box>
          <IconButton aria-label="Close editor" onClick={requestCloseEditor} disabled={isSaving}>
            <CloseRoundedIcon />
          </IconButton>
        </Stack>
        <Box
          component="form"
          id="note-editor-form"
          onSubmit={(event) => {
            event.preventDefault();
            void handleSaveNote();
          }}
          sx={{ flex: 1, minHeight: 0, overflowY: 'auto', p: { xs: 2, sm: 3 } }}
        >
          <NoteEditor
            title={title}
            content={content}
            url={url}
            onURLChange={setURL}
            style={style}
            canWrite={canWrite && !isSaving}
            noteType={noteType}
            onTypeChange={setNoteType}
            description={description}
            endDate={endDate}
            completed={completed}
            onDescriptionChange={setDescription}
            onEndDateChange={setEndDate}
            onCompletedChange={setCompleted}
            errorMessage={errorMessage}
            tree={tree}
            selectedFolderID={editorFolderID}
            onFolderChange={setEditorFolderID}
            onTitleChange={setTitle}
            onContentChange={setContent}
            onStyleChange={setStyle}
          />
        </Box>
        <Stack spacing={1.5} sx={{ p: { xs: 2, sm: 3 }, borderTop: 1, borderColor: 'divider', bgcolor: 'background.paper', pb: 'max(16px, env(safe-area-inset-bottom))' }}>
          <Typography variant="caption" color="text.secondary" role="status">
            {isSaving ? 'Saving changes...' : isDirty ? 'Unsaved changes' : !canWrite ? 'Read-only' : selectedNoteID ? 'All changes saved' : 'Ready to create'}
          </Typography>
          <NoteActions
            canWrite={canWrite}
            isSaving={isSaving}
            hasTitle={!!title.trim()}
            hasSelectedNote={!!selectedNoteID}
            formID="note-editor-form"
            onDeleteNote={handleDeleteNote}
          />
        </Stack>
      </Drawer>

      <Dialog open={isDiscardDialogOpen} onClose={() => setIsDiscardDialogOpen(false)} aria-labelledby="discard-note-title">
        <DialogTitle id="discard-note-title">Discard unsaved changes?</DialogTitle>
        <DialogContent>
          <DialogContentText>Your changes have not been saved. Keep editing or discard them to close the editor.</DialogContentText>
        </DialogContent>
        <DialogActions>
          <Button autoFocus onClick={() => setIsDiscardDialogOpen(false)}>Keep editing</Button>
          <Button color="error" onClick={closeEditor}>Discard changes</Button>
        </DialogActions>
      </Dialog>

      {/* Folder Dialog */}
      <FolderDialog
        open={isFolderDialogOpen}
        mode={folderDialogMode}
        folderName={folderNameDraft}
        errorMessage={errorMessage}
        isSaving={isSaving}
        onClose={() => setIsFolderDialogOpen(false)}
        onChange={setFolderNameDraft}
        onSubmit={submitFolderDialog}
      />
    </Grid>
  );
}