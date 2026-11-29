# Mobile developer handoff: mixed Notes folders

## What changed

Folders organize items and have **no `type`**. Every item has its own `type`, so
bookmarks, todos, diary notes, and buy list items can appear side by side in the
same folder. Use `note.type`, never a folder property, to choose a row or editor.
Moving an item doesn't change its type. Users can change an individual item's
type explicitly without erasing inactive fields.

The database migration copies each legacy note's direct folder type onto the
note and removes the old folder column. IDs, hierarchy, ordering, timestamps,
and item content are retained. Update older mobile builds that require
`folder.type` before pointing them at the new API. For a staged rollout, legacy
servers can still identify themselves by `folder.type`; only enable mixed-item
creation and editing against the new contract. Refresh cached trees on upgrade.

## Endpoints

Use the existing API origin and `Authorization: Bearer <token>` on every
request. Send `Content-Type: application/json` for writes.

| Method | Path | Success |
| --- | --- | --- |
| GET | `/api/note-folders/tree` | `200`, top-level folder array (`[]` when empty) |
| POST | `/api/note-folders` | `201`, created folder |
| PUT | `/api/note-folders/{id}` | `200`, updated folder |
| DELETE | `/api/note-folders/{id}` | `204`, no body |
| POST | `/api/notes` | `201`, created item |
| PUT | `/api/notes/{id}` | `200`, updated item |
| DELETE | `/api/notes/{id}` | `204`, no body |

`GET /api/note-folders/tree` is the read endpoint; there is no `GET /api/notes`
or per-item read. Folder write responses have empty `children` and `notes`
arrays. Reload the tree after a write rather than replacing an entire cached
folder with the mutation response.

## Response models

IDs and positions are JSON integers. Field names are lower camel case.

- **Folder:** `id`, `name`, `position`, `parentId` (null at root),
  `children` (nested folders), `notes` (direct items only). Both arrays are
  present even when empty. There is no `type`.
- **Item:** `id`, `folderId`, `type`, `title`, `position`, `content` (string),
  `url` (string, `""` when unset), `description` (string or null), `endDate`
  (`YYYY-MM-DD` or null), `completed` (boolean), `style` (object), `createdAt`,
  and `updatedAt` (timestamps).
- **Style:** `bold`, `italic`, `textColor`, `backgroundColor`, `fontSize`.
  Defaults are `false`, `false`, `#1f2937`, `#ffffff`, and `16`. Style applies
  to the whole diary note, not individual ranges.

| Item `type` | Display label | Editor fields beyond title and destination |
| --- | --- | --- |
| `diary` | Diary note | Multiline content, formatting, preview |
| `tasks_list` | Todo | Done checkbox, optional description and end date |
| `links` | Bookmark | HTTP(S) URL and optional description |
| `buy_list` | Buy list item | Purchased checkbox |

These are Notes items, not the separate [Tasks feature](MOBILE_TASKS_HANDOFF.md)
or the `/api/diary` feature. Todo due dates do not schedule reminders.

## Writing items

Create a root folder with `{"name":"Travel"}`. For a subfolder, add
`"parentId":12`. Folder writes accept `name`, `parentId`, and `position`, but
not an item type. Renaming a folder does not affect its contents.

The following are separate `POST /api/notes` bodies for one folder:

```json
{"folderId":12,"type":"links","title":"Hotel","url":"https://example.com/hotel"}
```

```json
{"folderId":12,"type":"tasks_list","title":"Pack chargers","endDate":"2026-12-01","completed":false}
```

```json
{"folderId":12,"type":"diary","title":"Day one","content":"Arrived in the afternoon."}
```

```json
{"folderId":12,"type":"buy_list","title":"Travel adapter","completed":false}
```

Always send an explicit type on create. Omitted or empty create type defaults
to `diary` on the server. `PUT /api/notes/{id}` is a partial update:

| Action | Body |
| --- | --- |
| Move an item without changing its type | `{"folderId":42}` |
| Convert an item to a todo | `{"type":"tasks_list"}` |
| Reopen a todo or uncheck a buy list item | `{"completed":false}` |
| Clear a description | `{"description":null}` |
| Clear a due date | `{"endDate":""}` |
| Change ordering | `{"position":0}` |

Omitting a field preserves it. Keep hidden fields out of updates; do not
send blank defaults for them. `endDate: null` does not clear an existing date.
Preserve due dates as calendar dates without UTC conversion. Folder names and
item titles are trimmed and required (100 and 200 characters max, respectively).
Positions are nonnegative integers. Unknown types and empty update types are
rejected. Require an absolute HTTP(S) URL for a bookmark in the mobile editor,
without credentials, whitespace, or backslashes. The API accepts `url: ""`
for compatibility; don't offer an Open action for such legacy records.

## Mobile UI and QA

- Keep the navigator folder-only. Display just the selected folder's direct
  items in server order; do not group them by type or include descendants.
  Preserve folder selection by ID when deep-linking or returning from editing.
- **New item** lets users pick a type (initially Diary note). Display type
  labels and the corresponding controls on each row. Show Done only on
  todos, Purchased only on buy list items, and neither on bookmarks or diaries.
  Open valid bookmark links separately from the Edit/View action.
- Keep type and destination as independent editor fields. Changing the
  destination must not switch editors or alter the item type. Keep drafts on
  save failures and prompt before dismissing unsaved edits.
- Preserve server order across all types. Folders sort by position, name,
  then ID; items sort by position, newest update, then ID. Reorder within the
  mixed list, not within type groups. Refresh after writes; if a write
  succeeds but refresh fails, retry the read, not the write.
- Match existing UI permissions: `Writer` and `Admin` can edit; other roles
  can browse. Notes endpoints currently require authentication only and data
  is shared; client-side gating is not server-side access control.
- Handle `401` by reauthenticating. `400` covers malformed JSON and invalid
  values such as dates; `422` covers request validation such as unsupported
  types or negative positions. Delete failures can be `404`; tree failures
  can be `500`. Check status and content type before decoding; auth or gateway
  errors need not be JSON. Never display an empty folder on a failed read.
- Folder moves cannot target a descendant. Sending `parentId: null` on an
  update does not move a folder to root. Folder deletion is not an atomic
  recursive deletion of notes; do not promise that behavior in the UI.

On iOS and Android, verify all four types coexist in one folder, and that
moving, toggling, reordering, and converting one item do not modify other
items or reset hidden fields. Also test nested folders, empty/expired/error
states, read-only access, invalid URLs, and date handling across time zones.
