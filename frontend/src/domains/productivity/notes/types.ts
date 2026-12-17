export interface NoteStyle {
  bold: boolean;
  italic: boolean;
  textColor: string;
  backgroundColor: string;
  fontSize: number;
}

export interface Note {
  id: number;
  folderId: number;
  type: NoteType;
  position: number;
  title: string;
  content: string;
  url: string;
  description: string | null;
  endDate: string | null;
  completed: boolean;
  style: NoteStyle;
  createdAt: string;
  updatedAt: string;
}

export type FolderPlacement = 'before' | 'inside' | 'after';
export type MoveFolder = (id: number, targetId: number, placement: FolderPlacement) => void;

export interface NoteFolderTree {
  id: number;
  name: string;
  position: number;
  parentId?: number | null;
  children: NoteFolderTree[];
  notes: Note[];
}
export type NoteType = 'buy_list' | 'tasks_list' | 'diary' | 'links';

export const noteTypeLabels: Record<NoteType, string> = {
  diary: 'Diary note',
  tasks_list: 'Todo',
  links: 'Bookmark',
  buy_list: 'Buy list item',
};

export function isNoteType(value: string): value is NoteType {
  return value === 'buy_list' || value === 'tasks_list' || value === 'diary' || value === 'links';
}

export function getBookmarkURL(value: string): string | null {
  const trimmed = value.trim();
  if (!/^https?:\/\//i.test(trimmed) || /[\s\\]/u.test(trimmed)) return null;
  try {
    const url = new URL(trimmed);
    return url.hostname && !url.username && !url.password ? trimmed : null;
  } catch {
    // URL parsing throws for incomplete or malformed addresses.
    return null;
  }
}
