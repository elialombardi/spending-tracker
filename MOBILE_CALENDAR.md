# Calendar — mobile implementation handoff

**Scope:** Add Calendar to authenticated navigation for every user, including readers. The web app places it under **More tools → Calendar**. Events are private by default. Sharing gives participants editing rights, not control of the owner's guest list or access to anyone else's reminder settings.

**Release dependency:** Confirm the target server has the calendar migrations, productivity API, integrations service and gateway routes below. The backend sends Telegram reminders even when the phone is offline. Do not schedule duplicate device notifications or embed bot credentials. Live delivery still needs a test with a configured bot.

## 1. Screens and interactions

Suggested phone layout, matching the web feature:

```text
Wednesday, December 16
<Today's motivational phrase>
Calendar                              [+ New event]
[Previous]       December 2026       [Next] [Today]
Mon   Tue   Wed   Thu   Fri   Sat   Sun
             16•
             ...
Wednesday, December 16                 Europe/Rome
10:00–11:00  Design review
Shared by alice · Telegram: 15 min before
[Link Telegram for reminders / Unlink Telegram]
```

- Start on the device's current local day. Show a Monday-first month grid with complete weeks, including adjacent-month days. Distinguish today, the selected day and days with events. Include the date and event count in accessibility labels.
- Tap a date to show its agenda ordered by start time. Show both dates for overnight events. Include the title, description preview, privacy/sharing information and **my** reminder. Distinguish an empty agenda from loading or a failed request.
- **New event** defaults to 09:00–10:00 on the selected date. Tap an event to edit. Use local date/time pickers, title, multiline details, owner-only usernames and a personal reminder field. After saving, select the event's start day and refresh.
- Confirm destructive actions explicitly: **Delete for everyone** for owners, **Leave event** for others, **Unlink and clear my reminders** for Telegram.

| Action | Owner | Shared participant | Everyone else |
|---|---|---|---|
| View and edit title, details, start and end | Yes | Yes | No |
| Set own reminder | Yes | Yes | No |
| Change sharing or delete for everyone | Yes | No | No |
| Leave without deleting the event | No | Yes | Not applicable |

### Daily phrase

Use **today**, not the selected agenda date. No API call is needed. For web parity, take the number of local calendar days since 1970-01-01 modulo 17 and use it as a zero-based index into the ordered list below. Count civil dates, not elapsed 24-hour periods. Refresh at local midnight and on app resume or time-zone change. The list repeats after 17 days.

```text
Start with one thing you can finish.
Make room for the work that matters to you.
A little practice today makes tomorrow easier.
Give your next small step your full attention.
Leave space for something that brings you joy.
Ten quiet minutes can move a big idea forward.
Count the progress you usually overlook.
Choose a pace you can come back to tomorrow.
Start before you have the perfect plan.
Make a promise to yourself you can keep today.
A moment of rest can give you a fresh start.
Ask for help with one thing you have been carrying alone.
Put your best energy into what you can change.
Let curiosity guide your first step.
Celebrate something you can do now that once felt hard.
Give a good idea a place on your calendar.
Today is another chance to try a different way.
```

## 2. API contract

Use the app's existing authenticated client with `Authorization: Bearer <access_token>` and `Content-Type: application/json` for JSON bodies. Paths below include `/api`. The server derives identity from the session. Never pass a user ID or chat ID to select a calendar.

| Method and path | Success | Meaning |
|---|---|---|
| `GET /api/calendar/events?from=...&to=...` | 200 JSON array | Visible events overlapping a range |
| `POST /api/calendar/events` | 204 empty | Create |
| `PUT /api/calendar/events/{id}` | 204 empty | Update details and caller's reminder |
| `DELETE /api/calendar/events/{id}` | 204 empty | Delete or leave, according to caller |
| `GET /api/calendar-telegram/link` | 200 JSON object | Check bot and account status |
| `POST /api/calendar-telegram/link` | 200 JSON object | Request a single-use code, no body |
| `DELETE /api/calendar-telegram/link` | 204 empty | Unlink or invalidate pending code, no body |

**Do not decode 204 responses as JSON.** Refetch after writes for the assigned ID, latest version and current membership. There is no single-event GET, PATCH, separate reminder endpoint, recurrence, all-day flag or invitation acceptance step.

### Read the visible calendar

Send RFC 3339 instants, preferably UTC with `Z`. Compute local midnight on the first visible Monday and local midnight **after** the final visible Sunday, then convert each boundary to UTC. Use calendar arithmetic across daylight-saving changes. The range must be positive and at most 45 × 24 hours.

Example for December 2026 in Europe/Rome:

```http
GET /api/calendar/events?from=2026-11-29T23:00:00Z&to=2027-01-03T23:00:00Z
```

Example response for `bob`:

```json
[
  {
    "id": 42,
    "owner": "alice",
    "is_owner": false,
    "shared_with": ["bob", "carol"],
    "title": "Design review",
    "description": "Bring the latest mockups",
    "starts_at": "2026-12-16T09:00:00Z",
    "ends_at": "2026-12-16T10:00:00Z",
    "version": 3,
    "minutes": 15
  }
]
```

The response is a bare array, possibly `[]`, ordered by start then ID. `shared_with` excludes the owner. `minutes` belongs only to the caller. Use `is_owner` for controls. For each local day, include an event when `starts_at < nextMidnight && ends_at > midnight`. An event ending exactly at midnight does not appear on the next day.

### Create and edit

Example owner create (`POST /api/calendar/events`):

```json
{
  "title": "Design review",
  "description": "Bring the latest mockups",
  "starts_at": "2026-12-16T09:00:00Z",
  "ends_at": "2026-12-16T10:00:00Z",
  "shared_with": ["bob", "carol"],
  "minutes": null
}
```

Example participant edit (`PUT /api/calendar/events/42`), using the version returned by GET:

```json
{
  "version": 3,
  "title": "Design review",
  "description": "Bring the latest mockups and notes",
  "starts_at": "2026-12-16T09:00:00Z",
  "ends_at": "2026-12-16T10:00:00Z",
  "minutes": 15
}
```

- Title: required after trimming, maximum 500 UTF-8 bytes. Description: maximum 10,000 UTF-8 bytes. End must be strictly after start. Send both timestamps with offsets; display in device time.
- Owner: supply unique, active, exact usernames, excluding yourself. Trim comma-separated entries. `[]` removes all guests; omitting `shared_with` on update preserves membership. New events without guests are private.
- **Participants must omit `shared_with` entirely**, even for an unchanged list. Do not serialize the whole GET object back to the server.
- PUT requires the latest `version` and full event details, even for a reminder-only change. **Omitting `minutes` clears the caller's reminder.** Preserve the current value unless intentionally changing it. Do not treat `0` as missing.
- Changing the start recalculates due times for all participants using their individual preferences. Removing a participant removes their reminder.

## 3. Telegram setup and delivery

1. Fetch link status. Example: `{"enabled":true,"can_link":true,"linked":false}`. `enabled` indicates a configured sender, `can_link` an enabled listener, and `linked` a private chat associated with this account. Show a clear unavailable state if delivery is disabled. Existing links can still receive messages when only linking is disabled.
2. When unlinked and linking is available, POST to the link endpoint. The response is `{"code":"<single-use-code>"}`. Display the exact command `/calendar <single-use-code>` for the user to send privately to the app's configured bot. The API does not return a bot username; obtain it from deployment configuration if providing a shortcut.
3. The code expires after 10 minutes. Requesting a new one replaces the previous code. Keep it in memory only; exclude it from logs, analytics and persistent caches. A private chat can be linked to only one account. Group messages cannot link accounts.
4. Poll GET status every 5 seconds while awaiting confirmation in the foreground. Stop on success, cancellation or expiry. Do not treat issuing a code as success. Hide the code once linked.
5. Allow one personal reminder per event: `null` = off, `0` = at start, `1`–`40320` = whole minutes before start (up to 28 days). Suggested options: Off, At start, 5 min, 15 min, 1 hour, 1 day, Custom. A new reminder requires a linked chat.
6. Unlinking clears **all** of this account's calendar reminders, not the events. Refresh both status and event data.

The server checks due reminders every 15 seconds. A reminder already due for an upcoming event is eligible on the next check. Failed sends are retried after 30 seconds; delivery stops one minute after event start. Messages contain the title and UTC start time. Delivery is not guaranteed to the exact second.

**Deployment:** Configure `TELEGRAM_BOT_TOKEN`, numeric `TELEGRAM_CHAT_ID` and `TELEGRAM_LISTENER_ENABLED=true` on the server. Run one listener per bot. The global chat is for existing bot commands, not a fallback for calendar messages.

## 4. Refresh and error handling

Refresh the visible range on entry, foreground resume, month change, manual refresh and after mutations. Web polls every 60 seconds for shared edits. On mobile, pause polling in the background and clear account-specific caches on logout. Do not silently retry an ambiguous create: refresh first to avoid duplicates.

Calendar errors usually contain `{"message":"..."}`. Authentication or gateway errors may be plain text.

| Status | Mobile response |
|---|---|
| 400 | Keep the draft. Show validation feedback for dates, usernames, reminder or missing link. |
| 401 | Use the existing session recovery flow. |
| 403 | Check that a participant did not submit sharing changes. Refresh permissions. |
| 404 | Event missing or no longer visible. Close the editor and refresh. |
| 409 | Stale event: retain the draft, reload and let the user reconcile. For linking, refresh status because the account may already be linked. |
| 500 / 503 / network failure | Show a retry option. A disabled listener prevents new links, not ordinary calendar use. |

## 5. Acceptance checklist

- [ ] With three accounts, Alice's private event is invisible to Bob and Carol. Share with Bob; Carol still cannot read or mutate it.
- [ ] Bob edits details and Alice sees the change. Bob cannot change sharing. Bob leaving preserves Alice's event; Alice deleting removes it for everyone.
- [ ] Concurrent edits produce a recoverable 409 without overwriting another user's changes.
- [ ] Overnight, exact-midnight, month-boundary and daylight-saving events appear on the correct local days. Browsing another month does not change today's phrase.
- [ ] The phrase changes across local midnight, including after backgrounding the app. It matches web for the same local date.
- [ ] Link two private chats. Test expired/reused codes, group-chat rejection, disabled linking and unlinking.
- [ ] With the app closed, confirm different reminder offsets reach only their intended chats. Test `0`, `null`, rescheduling, guest removal and unlinking. Verify no notification reaches the global chat.

**Reference implementation:** [Web calendar](frontend/src/domains/productivity/calendar/), [Go event API](api-go/services/productivity/calendar/calendar.go), [linking and delivery](api-go/services/productivity/calendar/reminders.go), [Telegram listener](api-go/services/integrations/telegram/listener.go), [backend test](api-go/services/productivity/calendar/calendar_test.go).
