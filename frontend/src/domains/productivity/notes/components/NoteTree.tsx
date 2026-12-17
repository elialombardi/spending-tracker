import { ReactNode } from 'react';
import Box from '@mui/material/Box';
import ListItemButton from '@mui/material/ListItemButton';
import ListItemText from '@mui/material/ListItemText';
import FolderOutlinedIcon from '@mui/icons-material/FolderOutlined';
import { alpha } from '@mui/material/styles';
import { FolderPlacement, MoveFolder, NoteFolderTree } from '../types';
import { folderDropPlacement, folderKeyMove } from './utils/noteTreeUtils';
import { useReorderDrag } from './useReorderDrag';
import ReorderButtons from '../../../../shared/ui/ReorderButtons';

type NoteTreeProps = {
    tree: NoteFolderTree[];
    selectedFolderID: number | null;
    onSelectFolder: (folderId: number) => void;
    canWrite: boolean;
    isBusy: boolean;
    onMoveFolder: MoveFolder;
};

export function NoteTree({ tree, selectedFolderID, onSelectFolder, canWrite, isBusy, onMoveFolder }: NoteTreeProps) {
    const editable = canWrite && !isBusy;
    const drag = useReorderDrag<NoteFolderTree, FolderPlacement>(
        editable && (tree.length > 1 || Boolean(tree[0]?.children.length)),
        (event, source, target) => {
            const { top, height } = event.currentTarget.getBoundingClientRect();
            return folderDropPlacement(source, target, (event.clientY - top) / height);
        },
        (source, target, placement) => onMoveFolder(source.id, target.id, placement),
    );
    function renderTree(nodes: NoteFolderTree[], parent?: NoteFolderTree): ReactNode {
        return nodes.map((folder, index) => {
            const selected = selectedFolderID === folder.id;
            const placement = drag.drop?.id === folder.id ? drag.drop.position : null;
            function move(key: string) {
                const destination = folderKeyMove(key, nodes, index, parent);
                if (destination) onMoveFolder(folder.id, destination.target.id, destination.placement);
            }
            return (
            <Box component="li" key={folder.id} sx={{ listStyle: 'none' }}>
                <Box
                    {...drag.rowProps(folder)}
                    onKeyDown={event => {
                        if (!editable || !event.shiftKey || event.altKey || event.metaKey || event.ctrlKey ||
                            !['ArrowUp', 'ArrowDown', 'ArrowLeft', 'ArrowRight'].includes(event.key)) return;
                        event.preventDefault();
                        if (!event.repeat) move(event.key);
                    }}
                    sx={{
                        display: 'flex', alignItems: 'center', minWidth: 210, mb: 0.5, borderRadius: '12px',
                        outline: placement === 'inside' ? '2px solid' : undefined,
                        outlineColor: 'primary.main',
                        bgcolor: placement === 'inside' ? 'action.selected' : undefined,
                        position: 'relative',
                        ...(placement && placement !== 'inside' && {
                            '&::after': {
                                content: '""', position: 'absolute', left: 0, right: 0, height: 3,
                                [placement === 'before' ? 'top' : 'bottom']: -2, bgcolor: 'primary.main', pointerEvents: 'none',
                            },
                        }),
                        '&[draggable="true"] > .MuiListItemButton-root': { cursor: 'grab', '&:active': { cursor: 'grabbing' } },
                    }}
                >
                <ListItemButton
                    data-folder-id={folder.id}
                    aria-keyshortcuts={canWrite ? 'Shift+ArrowUp Shift+ArrowDown Shift+ArrowRight Shift+ArrowLeft' : undefined}
                    disabled={isBusy}
                    selected={selected}
                    aria-current={selected ? 'page' : undefined}
                    sx={(theme) => ({
                        gap: 1.25, px: 1.25, py: 1, minHeight: 52, minWidth: 0,
                        borderRadius: '12px', border: '1px solid', borderColor: 'transparent',
                        transition: theme.transitions.create(['background-color', 'border-color']),
                        '&:hover': { bgcolor: alpha(theme.palette.primary.main, 0.05) },
                        '&.Mui-selected': {
                            bgcolor: alpha(theme.palette.primary.main, theme.palette.mode === 'dark' ? 0.15 : 0.07),
                            borderColor: alpha(theme.palette.primary.main, 0.18),
                            '&:hover': { bgcolor: alpha(theme.palette.primary.main, 0.12) },
                        },
                        '&.Mui-focusVisible': { outline: '2px solid', outlineColor: 'primary.main', outlineOffset: 2 },
                    })}
                    onClick={() => onSelectFolder(folder.id)}
                >
                    <Box sx={(theme) => ({
                        width: 36, height: 36, flexShrink: 0, borderRadius: '10px',
                        display: 'grid', placeItems: 'center', color: theme.palette.primary[theme.palette.mode === 'dark' ? 'light' : 'main'],
                        bgcolor: alpha(theme.palette.primary.main, 0.12),
                    })}>
                        <FolderOutlinedIcon sx={{ fontSize: 20 }} />
                    </Box>
                    <ListItemText
                        primary={folder.name}
                        sx={{ minWidth: 0, my: 0 }}
                        slotProps={{
                            primary: { variant: 'body2', noWrap: true, title: folder.name, sx: { fontWeight: selected ? 600 : 400 } },
                        }}
                    />
                    <Box component="span" aria-label={`${folder.notes.length} ${folder.notes.length === 1 ? 'item' : 'items'}`} sx={{
                        typography: 'caption',
                        flexShrink: 0, minWidth: 24, px: 0.75, py: 0.25, textAlign: 'center',
                        borderRadius: '7px', fontWeight: 600,
                        bgcolor: selected ? 'primary.main' : 'action.hover',
                        color: selected ? 'primary.contrastText' : 'text.secondary',
                    }}>
                        {folder.notes.length}
                    </Box>
                </ListItemButton>
                {canWrite && (
                    <ReorderButtons label={folder.name} index={index} count={nodes.length} busy={isBusy}
                        onMove={offset => move(offset < 0 ? 'ArrowUp' : 'ArrowDown')} />
                )}
                </Box>
                {folder.children?.length > 0 && (
                    <Box component="ul" sx={{ m: 0, ml: 2, pl: 1, borderLeft: '1px solid', borderColor: 'divider' }}>
                        {renderTree(folder.children, folder)}
                    </Box>
                )}
            </Box>
            );
        });
    }

    return <>{renderTree(tree)}</>;
}