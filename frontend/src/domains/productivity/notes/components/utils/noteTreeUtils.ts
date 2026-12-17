import type { FolderPlacement, NoteFolderTree, Note } from "../../types";

export function folderDropPlacement(source: NoteFolderTree, target: NoteFolderTree, fraction: number): FolderPlacement | null {
    if (source.id === target.id || findFolderByID(source.children, target.id)) return null;
    return fraction < 0.25 ? 'before' : fraction > 0.75 ? 'after' : 'inside';
}

export function folderKeyMove(key: string, siblings: NoteFolderTree[], index: number, parent?: NoteFolderTree) {
    const previous = siblings[index - 1];
    const next = siblings[index + 1];
    if (key === 'ArrowUp' && previous) return { target: previous, placement: 'before' } as const;
    if (key === 'ArrowDown' && next) return { target: next, placement: 'after' } as const;
    if (key === 'ArrowRight' && previous) return { target: previous, placement: 'inside' } as const;
    if (key === 'ArrowLeft' && parent) return { target: parent, placement: 'after' } as const;
    return null;
}

type PositionedItem = { id: number; position: number };

export async function reorderItems(
    items: readonly PositionedItem[],
    id: number,
    offset: number,
    savePosition: (id: number, position: number) => Promise<unknown>,
): Promise<PositionedItem[]> {
    const index = items.findIndex((item) => item.id === id);
    const target = index + offset;
    if (!Number.isInteger(offset) || offset === 0 || index < 0 || target < 0 || target >= items.length) return [];

    const reordered = [...items];
    const [moved] = reordered.splice(index, 1);
    reordered.splice(target, 0, moved);
    const updates = reordered.flatMap((item, position) => (
        item.position === position ? [] : [{ id: item.id, position }]
    ));
    // Unique positions also make moves deterministic when existing positions are tied.
    for (const update of updates) {
        await savePosition(update.id, update.position);
    }
    return updates;
}

export function findFolderByID(nodes: NoteFolderTree[], folderID: number): NoteFolderTree | null {
    for (const node of nodes) {
        if (node.id === folderID) return node;
        const nested = findFolderByID(node.children || [], folderID);
        if (nested) return nested;
    }
    return null;
}

export function findFolderFromParam(nodes: NoteFolderTree[], folderParam: string | null): NoteFolderTree | null {
    if (folderParam === null) return nodes[0] ?? null;
    if (!/^[1-9]\d*$/.test(folderParam)) return null;
    const folderID = Number(folderParam);
    return Number.isSafeInteger(folderID) ? findFolderByID(nodes, folderID) : null;
}

export function findNoteByID(nodes: NoteFolderTree[], noteID: number): { note: Note; folderId: number } | null {
    for (const node of nodes) {
        const found = (node.notes || []).find((note) => note.id === noteID);
        if (found) return { note: found, folderId: node.id };
        const nested = findNoteByID(node.children || [], noteID);
        if (nested) return nested;
    }
    return null;
}