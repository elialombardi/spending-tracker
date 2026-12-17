# Spending Tracker frontend

The web app is one React/Vite build served by the gateway. Domain modules
match the backend service boundaries but do not deploy independently.

## Keyboard navigation

Use Tab and Shift+Tab to move between controls. The first link skips the
navigation. Press Enter to follow links, Enter or Space to activate buttons,
and Escape to close dismissible dialogs. Use the arrow buttons beside notes,
folders, workout sessions and timers to reorder them without dragging.
In Notes, press Down from a toolbar to reach the list. Up/Down browse rows,
Home/End jump to the first/last row, Right enters a folder, and Left returns
to the folder list. Enter opens the focused item. Tab still reaches row actions.
On maps, pan with the arrow keys and zoom with +/-. Press Enter on a marker
to open it or on the location picker map to select its center. In reports,
use the week buttons below the chart and the Other legend button for details.

## Project structure

```text
src/
  main.tsx              browser entry point and providers
  app/                  authenticated shell, route composition, navigation, Redux store
  domains/
    identity/           sign-in/session, users, registered devices
    finance/            Money reports and Fuel Manager
    productivity/       Calendar, Notes, Diary, locations, Tasks, workouts, cognitive training
    integrations/       Boxing, YouTube, marketplace search, Fantacalcio
  shared/               HTTP and RTK Query infrastructure, config, theme, common UI
```

Add routes to the owning domain's `routes.ts`; the shell combines those
routes and enforces the existing admin-only flags. Pages stay lazy-loaded.
Keep feature-specific components, types, and API definitions in their domain.
The [shared RTK Query base](src/shared/api/baseApi.ts) and single store keep
cache invalidation and logout behavior consistent. The Identity session API
is used by the shell, shared HTTP clients, and domains that need role checks.

## Running locally with Docker Compose

From the repository root, create `.env.development` with these five settings.
Replace each placeholder with a different value from `openssl rand -hex 32`.
Keep the file for subsequent runs; the database and app accounts are initialized
with these credentials on first startup.

```dotenv
POSTGRES_PASSWORD=<generated value>
PGADMIN_DEFAULT_PASSWORD=<generated value>
JWT_SIGNING_KEY=<generated value>
SPENDING_TRACKER_ADMIN_PASSWORD=<generated value>
SPENDING_TRACKER_WRITER_PASSWORD=<generated value>
```

With Docker Compose 2.23.1 or later, start PostgreSQL and pgAdmin:

```sh
docker compose --env-file .env.development -f docker-compose.development.yml up --wait
```

[pgAdmin](http://localhost:5050) uses
`admin@example.com` and `PGADMIN_DEFAULT_PASSWORD`. To register PostgreSQL in
pgAdmin, use host `postgres`, port `5432`, database `spendingtracker`, user
`spendingtracker_user`, and `POSTGRES_PASSWORD`.

When debugging the API in VS Code, keep the `full-stack` profile off and set
`PGHOST=127.0.0.1` and `PGPORT=5432` in the debugger. If that port is in use,
set `POSTGRES_PORT` in `.env.development` and use the same value for `PGPORT`
in the debugger. pgAdmin still connects to `postgres:5432`. If the
containerized app is already running, stop it before launching the local API.

To run the app in Docker instead, opt in with the `full-stack` profile:

```sh
docker compose --env-file .env.development -f docker-compose.development.yml --profile full-stack up --build --wait
```

Open [the app](http://localhost:7004) and sign in as `admin` or `user` with
the corresponding password.
Rerun the same `up --build --wait` command after changing Go or frontend code;
this setup does not hot-reload. Set `APP_PORT` or `PGADMIN_PORT` in
`.env.development` if a default port is busy. Use the same Compose options
with `down` to stop the stack. Its named volumes persist and do not use the
deployment's `pg` or `pgadmin_data` directories.

## Managing user accounts

Administrators can open **Account menu → Manage Users** to create, edit,
delete, disable, or re-enable accounts. Disabling an account blocks sign-in
and revokes existing sessions; re-enabling requires a fresh sign-in.
Changing a username or password also revokes existing sessions.
Administrators cannot disable, delete, or demote themselves.
The configured default accounts and passwords are used only to initialize an
empty installation; restarting the server does not overwrite managed accounts.

## Signing in with a passkey

The Docker Compose deployment defaults to `PASSKEY_ORIGIN=https://piccis.gwjz.uk`.
For another deployment, set `PASSKEY_ORIGIN` to the exact public HTTPS frontend
origin, including a non-default port if applicable. Set it to an empty string
to disable passkeys, or to an origin such as `http://localhost:5173` for local
development. Passkeys created for one hostname do not work on another.

Sign in with your password first, then open **Account menu → Passkeys → Add
passkey**. Confirm your password and follow your browser's prompt. On the next
sign-in, select **Sign in with a passkey**. Password login remains available.

## Authenticator MFA

Open **Account menu → Authenticator MFA**, confirm your password, and scan the
QR code with Google Authenticator or Microsoft Authenticator. Enter the app's
six-digit code to finish setup. Save the ten one-time recovery codes somewhere
safe; the app shows them only once.

After setup, password sign-in requires a fresh authenticator code or an unused
recovery code. Passkey sign-in does not require a separate code. Adding a new
passkey or disabling authenticator MFA requires your password and a code when
MFA is enabled.

The backend encrypts authenticator secrets with a key derived from
`MFA_ENCRYPTION_KEY` (at least 32 bytes), falling back to `JWT_SIGNING_KEY` if
it is at least 32 bytes. Keep the chosen key stable across restarts and
replicas. Use a separate `MFA_ENCRYPTION_KEY` before enrollment if you expect
to rotate the JWT signing key.

## Calendar and personal Telegram reminders

Open **More tools → Calendar**. Times use the browser's local time zone.
Events are private unless the owner adds usernames. Participants can edit
details and leave; only the owner can manage sharing or delete for everyone.
The phrase above the calendar rotates at local midnight.

Configure `TELEGRAM_BOT_TOKEN`, a numeric `TELEGRAM_CHAT_ID` for the existing
bot commands, and `TELEGRAM_LISTENER_ENABLED=true` on the integrations service.
Run only one listener for the bot. Each user selects **Link Telegram for
reminders** and sends the single-use command to the bot in a private chat
within ten minutes. Calendar notifications never fall back to the global chat.

Set your own reminder per event, from 0 (at start) to 40320 minutes (28 days)
beforehand, or leave it blank for none. The server checks every 15 seconds
and retries failed sends until one minute after the start. Unlinking clears
your reminders without changing shared events.

### Morning briefing

After linking, set a delivery time under **Calendar → Telegram morning briefing**
and select **Enable briefing**. The schedule uses your browser's time zone at
save time, including daylight saving changes. Update the schedule after moving
time zones. Delivery is opt-in. The worker checks once per minute and retries
within the hour after the scheduled time, never past local midnight.

The private message includes today's owned and shared events (up to 12),
unfinished to-do and shopping counts from shared Notes, and a daily phrase.
Admins also get the current dashboard cycle balance and a daily average
including today. Finishing a workout while subscribed records its latest
completion date. Turning off the briefing clears that timestamp; unlinking
also removes the schedule. Set `TELEGRAM_APP_URL` on the integrations service
to the public HTTPS app URL to include buttons for Calendar, Notes, Workouts
and, for admins, the dashboard. Without it the briefing is text only.

## Testing Telegram notifications

To receive commands, set `TELEGRAM_LISTENER_ENABLED=true` on one backend
instance, configure `TELEGRAM_BOT_TOKEN` and a numeric `TELEGRAM_CHAT_ID`,
and restart the backend. The listener uses long polling; the bot must not
have an active webhook or another poller. Send `/update_dns` (or plain
`update_dns` in a private chat) to run one DNS update and receive a summary.
Set `CLOUDFLARE_ZONE` to the zone name, `CLOUDFLARE_API_TOKEN` to a token
with Zone Read and DNS Edit for that zone, and `CLOUDFLARE_DOMAINS` to a
comma-separated list of fully qualified names (defaults: `sub1.example.com`,
`sub2.example.com`). The command obtains the backend's public IPv4 from
ipify and changes only existing target A records whose address differs.
Changed records use automatic TTL and retain their proxy setting.
Use a private chat if only you should be able to issue commands:
the listener authorizes the chat, not individual group members.

Use `/add_note TYPE Folder/Subfolder | Title` in the same chat to create
one note. Use the existing folder names from the root, with exact spelling;
the bot never guesses between duplicate sibling names or creates folders.
For example:

```text
/add_note buy_list Home/Groceries | Oat milk
```

```text
/add_note tasks_list Work | Book the review
Check everyone's availability first.
```

```text
/add_note diary Personal | Monday walk
Tried the longer route today.
```

```text
/add_note links Personal/Reading | Go documentation
https://go.dev/doc/
Reference for later.
```

Admins can open **More tools → Telegram test** to send a single test message
to the chat configured by `TELEGRAM_BOT_TOKEN` and `TELEGRAM_CHAT_ID` on the
backend. The page shows whether Telegram accepted the message; check the
configured chat to confirm that it arrived.

## Fantacalcio

Open **More tools → Fantacalcio**. Create a tournament, invite other app
accounts, and add any AI teams before starting the auction. The rules page
explains the scoring and the JSON formats for importing players and ratings.
AI moves are copy/paste only and require no AI credentials.

Automatic scoring is optional. Set `FANTACALCIO_API_FOOTBALL_KEY` on the
backend (the `app` service in Docker Compose). The key must cover the selected
Serie A season and fixture player ratings. Import the player catalog with
matching API-Football IDs and turn on API-Football ratings in the tournament.
On startup and every 24 hours the backend checks
unscored rounds past their lineup deadline, waiting for all ten fixtures and
ratings. Missing data, cancelled fixtures, provider errors, and later rating
corrections can be handled by the organizer's manual round import. Without a
key, manual imports publish results immediately after the deadline.

This template provides a minimal setup to get React working in Vite with HMR and some ESLint rules.

Currently, two official plugins are available:

- [@vitejs/plugin-react](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react) uses [Oxc](https://oxc.rs)
- [@vitejs/plugin-react-swc](https://github.com/vitejs/vite-plugin-react/blob/main/packages/plugin-react-swc) uses [SWC](https://swc.rs/)

## React Compiler

The React Compiler is not enabled on this template because of its impact on dev & build performances. To add it, see [this documentation](https://react.dev/learn/react-compiler/installation).

## Dependency updates

Keep TypeScript on 6.0.x while `typescript-eslint` requires TypeScript below 6.1.
Check its peer dependency range before upgrading to TypeScript 7.

## Quality and performance checks

After signing in at the application root (`/`), admins are redirected to Tasks
(`/tasks`); other users go to Map (`/map`). Tasks remains admin-only. Map is
available from navigation for both roles. Direct links to other pages are
preserved when signing in.

Navigation uses a persistent left sidebar on desktop and a hamburger-triggered
drawer on smaller screens. Notes, Fuel Manager, Money, and Tasks are shown first
for admins; less-used pages are grouped under **More tools**. Existing role
restrictions are unchanged. The drawer closes after selecting a page, with the
close button, by tapping the backdrop, or with Escape. Links highlight the
current page, and **More tools** expands automatically for its active page.
Account, theme, device, and user-management actions live in the account menu at
the bottom of the sidebar; there is no separate top bar. On desktop, **Collapse
navigation** hides the sidebar and gives its space back to the page. Use the
**Open navigation** button shown above the page content to restore it. This
preference is saved in browser local storage and restored after reloading or
reopening the app. The mobile drawer continues to open and close independently.

```sh
npm run typecheck
npm run lint
npm test
npm run build
npm run benchmark:bundles
```

Tests use Node's test runner and the installed Vite module loader; no additional
test framework is required. They cover location/tag cache invalidation,
account transitions, sync-completion refresh, and dashboard request reuse.
Changing client-side dashboard page sizes no longer reloads the request graph.
Changing cycles or leaving the page aborts the previous load.

The bundle benchmark builds isolated eager/lazy variants in temporary directories
and cleans them up. It sums the HTML entry script and module-preloaded JavaScript,
including gzip sizes, rather than comparing only a single chunk. A representative
run reduced startup JavaScript from 867.6 KB / 271.0 KB gzip to 682.4 KB /
216.4 KB gzip by lazy-loading Diary and YouTube. These numbers exclude CSS and
the protected route loaded after login. The shared localization provider remains
at the root.

Locations and location tags now come directly from RTK Query, not dummy data,
localStorage, or duplicate component copies. Mutations invalidate the relevant
lists and details; account changes and logout reset user-specific query caches.
Location tag endpoint names are distinct from YouTube tag endpoint names.

YouTube status polls every two seconds only while a job is pending/running.
Sync mutations refresh status, and job completion refreshes channels and videos;
starting a job no longer needlessly reloads data before the worker finishes.

## Expanding the ESLint configuration

If you are developing a production application, we recommend using TypeScript with type-aware lint rules enabled. Check out the [TS template](https://github.com/vitejs/vite/tree/main/packages/create-vite/template-react-ts) for information on how to integrate TypeScript and [`typescript-eslint`](https://typescript-eslint.io) in your project.

## Category selection

Category pickers support selecting existing categories by mouse, touch, or
keyboard, as well as typing a new category. Custom option rendering must preserve
MUI's option props, including `data-option-index`, accessibility attributes, and
event handlers, so the selected category matches the clicked or highlighted item.

The review queue passes the `transactionId` returned by `GET /api/transactions`
unchanged to `POST /api/transactions/:transactionId/categorize`. The API prefers
an exact ID match. If a UUID differs only in casing, categorization accepts a
unique match and returns HTTP 409 if the match is ambiguous. A missing
transaction returns HTTP 404 with code `TRANSACTION_NOT_FOUND`, the requested
`transactionId`, and a message displayed by the shared API client. The API also
logs the failed lookup. A plain `Not Found` response instead requires checking
routing or whether the deployed backend includes this diagnostic response.
Categorization reads back the updated transaction before committing. If that
read fails, the transaction changes and any merchant rule changes are rolled back.

## Location editing

The update mutation takes `{ id, location: payload }` and sends the location
fields directly as the JSON body of `PUT /api/locations/:id`.

The places page shows saved locations and a map together, without opening a
drawer. Search matches all entered words across names, descriptions, and tags;
tag chips narrow both the list and map. **All places** clears the tag selection
while keeping the search; **Reset filters** clears both. Select a place to focus
its pin, or select a pin to highlight its place. **Show all** fits the map to the
current results. Locations with invalid coordinates remain in the list with a
warning so writable accounts can correct them. On small screens the map appears
above the scrollable list. Reader accounts can explore but cannot add or edit.

Choose **Add location** or the pencil beside a saved place to edit its **Tags**.
Select existing tags, or type a new name and press Enter; use a tag's X to remove
it, then save the location. On mobile, **Location details and tags** starts
expanded. Admins can use **Manage tags** beside **Add location** to create,
rename, or delete tags globally; renaming updates all linked locations.

To check the browser flow, sign in with a writable account and choose the edit
button beside a place. Change the title, description, URL,
coordinates, and tags, then save. Verify that the request has a nonempty JSON
body, the saved values appear in the list and map, and the changes survive a reload.
If saving fails, the dialog should remain open and show the error.

## Notes folders and item types

For mobile implementation, see the [Notes & Lists mobile handoff](../MOBILE_NOTES_HANDOFF.md) for API contracts, item types, and editor behavior.

Folders have no type. A folder can hold diary notes, bookmarks, todos, and buy
list items at the same time. Choose the type in the item editor, not in the
folder dialog. Folder and item ordering use the list's drag controls.

Drag folders to the top or bottom quarter of a row to insert before or after
that folder, including across levels. Drop in the middle to nest as its last
child. The line or outline previews the destination. Moving a folder keeps
its items and subfolders together; dropping into its own subtree is blocked.
With a folder focused, Shift+Up/Down reorders siblings, Shift+Right nests
under the preceding sibling, and Shift+Left promotes it after its parent.
Left alone jumps to the parent. Press `?` in the workspace or choose
**Keyboard shortcuts** for the full list.

Buy list items have a title and Purchased checkbox. Todos have a title,
optional nullable description, optional clearable end date, and Done checkbox.
The editor displays a null description as blank and sends `description: null`
when the field is cleared. Other item types leave the hidden description
untouched. Toggle checkboxes
in the main item list to save immediately, or edit the checkbox in the editor and
choose **Save item**. Reader accounts cannot edit or toggle items. Diary retains
the content editor, styling, and preview. Moving an item preserves its type.
Press Enter in a single-line field to save any item type; Enter in
Description or diary Content inserts a newline instead. Successful saves close
the editor; failed saves keep the draft open with an error.

The sidebar contains only folders, including nested folders. Selecting one shows
only that folder's items in the main section. Select an item to open its editor,
or choose **New item** to create one. **Close editor** returns to
the list; selecting another folder closes the editor. Empty folders show an
empty-state message and still allow adding items.
Selecting a folder updates the URL (for example, `/notes?folderId=12`).
Refreshing or sharing that URL restores the same folder, including nested
folders. Browser Back/Forward also follows folder selections and closes the
previous editor. Invalid or deleted folder links show a warning rather than
silently selecting a different folder.

For bookmarks, clicking the row opens its URL in a new tab. Use the pencil button
to open the bookmark form (read-only for readers). Bookmarks with a missing or
invalid URL cannot be opened, but their form remains accessible via the pencil.

**Copy list as text** in the folder header copies the selected folder's direct
items to the clipboard as plain text, headed by the folder name. Buy and task
lists use `[x]`/`[ ]` checkboxes (tasks also include description and due date),
bookmarks list title, URL, and description, and diary entries include their
content. The button is disabled for empty folders and available to readers.

The Notes workspace uses theme-aware cards, type-specific folder icons, item-count
badges, and highlighted selection states.
Sidebar rows show the folder icon, name, and count without repeating the type
label; the selected folder's type remains in the main header. Notes use the
theme's compact heading, body, and caption sizes for consistent typography.
**New folder** creates a root folder; **Subfolder**, edit, and delete apply to the
selected folder. Collapse the sidebar
for more room and use **Show folders** to restore it. All icon-only actions have
accessible labels, and the layout stacks on small screens.

Drag an item row onto another item to move it directly to that position.
The destination item is highlighted while dragging. Click a bookmark to open its
link, or drag its row to reorder it without opening the link.
Numeric position fields are not shown in the item editor or folder dialog.
Folders can change parents or return to the root; items move within their
current folder. Order is saved to the server
and survives reloads, including when existing positions are tied. Reordering
keeps the selection and open editor drafts. Controls are hidden for readers and
disabled while loading or saving. An only child can still change parents.
Folder moves save atomically. If an item reorder fails, the list reloads the
server's actual order and shows the error.

Changing a folder's type or moving an item never clears its hidden fields.
Switch back to recover diary content/style, task descriptions/end dates, and
completion state. End dates do not send reminders.

## Exercise guides

In **Current Workout**, select an exercise to see its illustrated guide or review
an unfamiliar title. In the player, **Guide** pauses the timer until you press
Play. Use **Session Library → Edit → Edit timer** to add notes and an optional
HTTPS image link. Custom images load only on request. Custom and imported content is
not verified; check unfamiliar movements with a qualified trainer before trying them.

**Browse wger library** in Edit Timer lets you search in English or Italian,
inspect a community reference and use its title. Review existing notes and images
before saving a changed title. Opening **Review** for a timer without a built-in
guide looks up the title locally in wger's public catalog. A unique exact match
loads the reference and any available eligible images. Otherwise choose the
correct variation yourself. Built-in guides offer wger as an optional lookup.
Search terms and notes are not sent to wger. Requests for details and images
identify the public exercise to wger. This requires internet access, not an API key.

## Workout import

In **Workout Builder → Import workout**, enter your workout specifics and choose
**Copy AI prompt**. Paste the prompt into your AI assistant, then paste its JSON
response back and choose **Create workout**. This creates a new saved workout
and new library sessions, leaving existing saved workouts unchanged.

```json
{"name":"Intervals","sessions":[{"name":"Circuit","rounds":3,"cycles":2,"roundPrepareDuration":10,"CycleRestDuration":60,"timers":[{"name":"March in place","duration":30,"color":"#ef4444"},{"name":"Rest","duration":15,"color":"#10b981"}]}]}
```

Sessions and timers run in array order. Durations are whole seconds. Preparation
runs once per session. Each cycle repeats the timers for the given number of
rounds, with a rest between cycles. Use zero for no preparation or cycle rest.
Timer durations, rounds and cycles must be positive. Color is optional.
Each session can have a `description` summary (up to 1,000 characters),
separate from exercise instructions. The workout root only accepts `name` and `sessions`.
Timers also accept optional `description` (plain text, up to 1,000 characters)
and `imageUrl` (HTTPS, up to 2,048 characters). Deploy the API with the timer
model migration before using these fields.
The import accepts up to 10,000 timer intervals including repetitions.

## Date pickers

The app root provides a shared MUI X `LocalizationProvider` with `AdapterDateFns`
for all routes, including lazy-loaded pages and picker dialogs. Render standalone
picker components under the same provider in tests or previews.

The diary calendar derives its selected day from navigation state. Its URL
updater is stable and skips unchanged dates, preserving other query parameters
without repeated history updates. To check the lazy route, open the diary
calendar, select a day, then use Alt+Left/Right; the heading, calendar, URL, and
entry must all follow the selected day.

After changing frontend code or dependencies, rebuild and redeploy the Docker
image; restarting an existing container does not update its bundled JavaScript.

For Vite development, the picker entry points are prebundled together to share
one localization context. If the context error persists after dependency changes,
stop the development server and restart it with `npm run dev -- --force`, then
reload the page. Avoid running multiple Vite servers with different configurations
against the same dependency cache.

## Mobile navigation

Tap a section heading in the mobile navigation drawer to expand or collapse its
links without closing the drawer. Selecting a link closes the drawer and navigates
to that page. Tapping the backdrop or pressing Escape also dismisses the drawer;
Tab moves focus without dismissing it.

## Search configuration

Place search supports these providers through environment configuration:

- `VITE_PLACE_SEARCH_PROVIDER=nominatim`
- `VITE_PLACE_SEARCH_PROVIDER=geoapify`
- `VITE_GEOAPIFY_API_KEY=your-geoapify-key`

When `VITE_PLACE_SEARCH_PROVIDER` is set to `geoapify`, the frontend calls Geoapify's forward geocoding API and requires `VITE_GEOAPIFY_API_KEY` to be present.
