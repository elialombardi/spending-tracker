export const endpoints = {
  listNotesTree: { method: "GET", path: "/api/note-folders/tree" },
  createNoteFolder: { method: "POST", path: "/api/note-folders" },
  updateNoteFolder: { method: "PUT", path: "/api/note-folders/:id" },
  deleteNoteFolder: { method: "DELETE", path: "/api/note-folders/:id" },
  createNote: { method: "POST", path: "/api/notes" },
  updateNote: { method: "PUT", path: "/api/notes/:id" },
  deleteNote: { method: "DELETE", path: "/api/notes/:id" },
};
