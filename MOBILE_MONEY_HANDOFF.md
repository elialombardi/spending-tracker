# Mobile Money: developer handoff

Prepared: 25 November 2026  
Application: Spending Tracker  
Audience: mobile development and QA

## 1. Scope and access

Deliver the existing **Money** dashboard (web route `/dashboard`) on mobile
using the same API and data. Reuse the mobile app's navigation, authenticated
HTTP client, secure token storage, design system, and localization. This handoff
describes the current repository contract and recommended mobile UX; it does
not implement mobile code or verify a deployed server.

Full parity covers **Overview**, **Review**, **Import**, and **Insights**,
including the income-cycle selector, transaction corrections, merchant
mappings, income-cycle settings, and CSV/XLSX export. There is no new storage,
data migration, or backend feature required for this scope. Manual transaction
creation/deletion, bank sync, account balances, a per-account selector,
arbitrary budgets, other bank formats, and offline queued writes are not
supported by this dashboard contract.

**Admin only for both reads and writes.** Hide Money for non-Admins and guard
direct navigation and deep links. The API returns `401` for missing/invalid
authentication and `403` for a signed-in role other than `Admin` (including
`Writer`). Generic Writer/Reader wording found in some web components is not
the authorization contract. The Money tables and queries are shared within
the deployment: transactions, rules, and cycle settings are not scoped by user
ID. Do not add a user ID to requests or present the workspace as private to the
current Admin. Do isolate any client cache by API origin and signed-in session.

## 2. Mobile screens and interactions

Use a Money navigation entry and one shared cycle selector for Overview, Review's
cycle-scoped lists, Insights, and export. Show the inclusive date range, with
older/newer actions and a picker. Disable unavailable navigation. Default to
Overview; preserve in-session selection when switching tabs. Use list/detail
navigation or sheets rather than recreating desktop tables.

| Screen | Content and actions |
| --- | --- |
| **Overview** | Cycle totals, budget remaining, weekly budget versus spend, uncategorized and recurring spend, category breakdown, cycle transactions, cycle comparisons, and day/week/month spending pace. Tap a week for its transactions and category breakdown. Cycle incomes can be inspected; a categorized income can be excluded from calculations via a one-off categorization. Income management under Review must also allow re-including an excluded row. Export the selected cycle from the header/overflow. |
| **Review** | Selected-cycle queue (`needsReview=true`), with badge count from server pagination metadata, if used. Show booking date, description, merchant, signed amount, flags, and any category suggestion. On detail, pick or type a category, choose one-off/auto-apply/always-review, set exclusion and recurring flags, or edit the amount separately. Include sections for correcting already categorized, non-excluded expenses in the selected cycle; managing positive income across all cycles (including excluded income); editing/deleting merchant mappings; and setting which income categories start cycles. |
| **Import** | Pick a Poste Italiane `.xlsx` workbook, show the name, upload on confirmation, and show imported/duplicate/auto-categorized/review counts. Offer “Review imported transactions” by routing to Review and keeping the current cycle or letting the user pick an affected cycle; the response queue can span cycles and is not the authoritative selected-cycle queue. |
| **Insights** | Selected-cycle top merchants and largest expenses; a list of currently known categories with rule and transaction counts. Use the report's condensed arrays; fetch full transaction data if a detail view needs flags absent from the report. |

**When no cycles exist:** Show why an income cycle may be missing, with actions
to import a workbook, categorize income, or inspect cycle settings. Disable
cycle export and don't request a report with a blank start. Keep Import,
Income, and settings reachable. If offering an all-dates review fallback for
expenses imported before any qualifying income, label it explicitly and query
`needsReview=true` without date bounds; this is a mobile enhancement, not the
web's selected-cycle queue.

For accessibility, provide text alongside chart colors, an accessible list
alternative to chart interactions, screen-reader labels for amounts and status,
and support for dynamic text, long merchant names, and native keyboard controls.

## 3. Business rules and calculations

### Dates, money, and transaction inclusion

- Dates are `YYYY-MM-DD` day values. Use date-only arithmetic and preserve the
  same day across device time zones and daylight-saving changes. Cycle and
  transaction ranges use **inclusive booking dates**, not value dates.
- Amounts are JSON numbers in major currency units, not cents. Web uses EUR
  (`it-IT`); the API has no currency field. Keep expense amounts negative and
  income positive in transaction data. Use absolute expense amounts for
  spending/breakdown charts. Use decimal or integer-cent arithmetic for mobile
  aggregates; use server totals when displaying reports. `shareOfSpent` and
  suggestion confidence are fractions, e.g. `0.25` displays as 25%.
- Reports and summary exclude `excludeFromCalculations=true`. The transaction
  list still includes these rows. Show the exclusion flag and allow correction;
  do not silently remove them from the review queue. Recurring expenses are
  included in report totals unless excluded.
- The transaction DTO labels zero `income`, but neither direction filter nor
  report income/spend totals include zero. Use signed amount tests when
  deriving analytics. `totalTransactions` counts all non-excluded rows in the
  period, including zero.

### How cycles are defined

1. A cycle starts on each **distinct** booking date with qualifying positive,
   non-excluded income. When income categories are configured, only rows whose
   category matches the stored name can start cycles; otherwise all qualifying
   income can start one. These settings affect anchors, not which non-excluded
   income is counted inside a cycle.
2. A cycle ends the day before the next anchor. The latest cycle falls back to
   the server's calendar calculation (`start.AddDate(0, 1, -1)` in Go, including
   month-end normalization). Use server `from` and `to`; don't infer a fixed
   duration or clamp a cycle to the start month.
3. `/reports/cycles` is newest-first by `from`. Default to its first item as the
   web does; retain an explicit selection only while it still exists. If a
   report returns `404` after a mutation or concurrent edit, reload cycles and
   select the newest remaining one or show the no-cycle state.
4. Example: qualifying income on `2026-10-27` and `2026-11-27` means the first
   cycle covers `2026-10-27` through `2026-11-26`. An included refund on
   `2026-11-02` whose category is not configured as an anchor still counts
   toward the first cycle's income.

### Overview calculations for parity

- Use the selected cycle's canonical report bounds everywhere. On the web,
  `OverviewTab` feeds the selected report into its weekly trends. A separate
  fetch in the web hook uses the 27th of the following month for an auxiliary
  data set; that is not the backend rule or the visible Overview's input.
- Cycle budget = `totalIncome`; cycle spend = included outgoing amount
  magnitudes; remaining = budget minus spend. Recurring spend = sum of
  included negative `isMonthlyRecurring` rows by magnitude.
- For weekly budget, split the selected cycle into Monday-Sunday calendar
  weeks, clipping the first and last to the cycle bounds. Weekly allowance =
  `(totalIncome - recurring spend) / number of intersecting weeks`; partial
  weeks receive the same allowance. Each weekly bar sums included
  **non-recurring** expenses in that week. Weekly remaining (shown when today
  is inside the selected cycle) subtracts non-recurring spend through today,
  inclusive, from the allowance. Negative remaining values are valid.
- Compare the selected cycle with up to two immediately older cycles. Use the
  reports for totals, category pies and per-category trends (missing category
  counts as zero). Spending pace buckets **included expenses** by days since
  cycle start, seven-day intervals since start, or calendar-month offsets
  since start; default to weekly. The web shows historical comparison series
  through cycle end and the selected series through the bucket containing
  today clamped to its range. Seven-day pace buckets are not the same as the
  Monday-Sunday budget weeks.
- For the prior-cycle category comparison, use the same elapsed days since
  each cycle start: clamp today to the selected bounds, add that day offset
  to the previous start, and cap at the previous end. Sum that previous
  cycle's included expense magnitudes through the resulting date.
- Never derive chart totals, category totals, or negative-expense counts from
  only the first page of a transaction list. Load all pages for client-derived
  charts, independently of paged UI lists.

## 4. API reference

Use the configured **full application API** origin and paths below, with
`Authorization: Bearer <access_token>` over HTTPS. Reuse the existing login
and reauthentication flow; no Money-specific login exists. Send
`Accept: application/json` for JSON endpoints and `Content-Type:
application/json` for JSON writes. URL-encode query values and path IDs.
Successful responses are `200` JSON unless marked otherwise.

| Method and path | Input | Success body |
| --- | --- | --- |
| `GET /api/reports/cycles` | None | `CycleOption[]` |
| `GET /api/reports/cycle` | `cycleStart=YYYY-MM-DD` | `CycleReport`; `404` if anchor no longer exists |
| `GET /api/reports/cycle/export` | `cycleStart`, optional `format=csv\|xlsx` (default `csv`) | File bytes; `404` if anchor no longer exists |
| `GET /api/transactions` | See list filters below | `Transaction[]` or `TransactionPage` |
| `POST /api/transactions/imports/poste-italiane` | Multipart field `file` | `ImportResult` |
| `POST /api/transactions/{transactionId}/categorize` | JSON categorization request | Updated `Transaction`; `404` if missing |
| `PUT /api/transactions/{transactionId}/amount` | `{"amount":-42.5}` | Updated `Transaction`; `404` if missing |
| `GET /api/categories` | None | `Category[]`; names from non-excluded categorized transactions, not a fixed catalog |
| `GET /api/categories/mappings` | None | `Mapping[]` |
| `PUT /api/categories/mappings/{mappingId}` | `{"behavior":"AutoApply","category":"Groceries"}` or `{"behavior":"AlwaysReview","category":null}` | Updated mapping as described below; `404` if missing |
| `DELETE /api/categories/mappings/{mappingId}` | None | `204` with no body; `404` if missing |
| `GET /api/categories/cycle-income` | None | `CycleIncomeSettings` |
| `PUT /api/categories/cycle-income` | `{"categories":["Salary"]}` or `{"categories":[]}` | Updated `CycleIncomeSettings` |

Other registered Admin routes are not needed for the mobile parity flow:

- `GET /api/transactions/summary?from=...&to=...`: expense-only totals for
  optional inclusive bounds. Returns `{from,to,totalSpent,uncategorizedSpent,
  categories}` where absent bounds are `null` and `categories` is
  `CategorySpend[]`.
- `GET /api/reports/monthly?year=2026&month=11` and the matching
  `/api/reports/monthly/export` (optional `format`): year `2000–2100`, month
  `1–12`. It uses the latest anchor on or before that month's end, falling
  back to the calendar month if none exists. Do **not** use it as a substitute
  for a specific selected cycle or advertise it as always calendar-month data.
- `POST /api/transactions/send` accepts JSON
  `{"transactionIds":["<id>"],"isSending":true}` and returns `{message}`.
  It updates a stored flag, not a transfer/payment; the list DTO does not
  expose that flag. No corresponding Money UI is needed.

### Transaction list filters and pagination

| Query | Contract |
| --- | --- |
| `from`, `to` | Optional inclusive booking-date bounds in `YYYY-MM-DD`; validate `from <= to` in the app. |
| `direction` | Optional `income` (`amount > 0`) or `expense` (`amount < 0`); case insensitive. |
| `needsReview` | Optional `true`/`false`; omit for both. The web review queue uses this flag regardless of direction or exclusion. |
| `category` | Optional exact stored name; `Uncategorized` (case insensitive) is special and matches null/blank category only. |
| `page`, `limit` | If either is present, returns `{data,meta}`. Page is 1-based; defaults are page `1`, limit `50`; limit `1–200`. If both are omitted, returns a bare array with no pagination metadata. |

Sort order is booking date descending, import timestamp descending, ID
descending. There is no server sort by amount or exclusion filter. For exact
web parity on Review and Corrections, obtain the complete filtered result then
sort by descending absolute amount before slicing/displaying. If showing a
server-paged list instead, keep server order and label it accordingly rather
than sorting each page as if it were a global sort. On edits/import, reset
affected page sequences; deduplicate appended rows by `transactionId`.
For a paged review count, use `meta.total`, not `data.length`; a zero count
returns `totalPages: 0`.

### Wire models

Illustrative TypeScript notation; use equivalent models on the mobile stack.
`DateOnly` is a string. IDs are opaque strings, not numeric IDs.

```ts
type DateOnly = string
type Direction = 'income' | 'expense'
type Behavior = 'AutoApply' | 'AlwaysReview'
type CycleOption = { from: DateOnly; to: DateOnly }
type ReportItem = {
  transactionId: string; bookingDate: DateOnly; valueDate: DateOnly
  amount: number; direction: Direction; description: string; merchantKey: string
  category: string | null; needsReview: boolean
}
type Transaction = ReportItem & {
  category: string; accountNumber: string; merchantRuleBehavior: Behavior
  suggestedCategory: string; suggestionConfidence: number
  isMonthlyRecurring: boolean; excludeFromCalculations: boolean
}
type TransactionPage = {
  data: Transaction[]
  meta: { page: number; limit: number; total: number; totalPages: number }
}
type CategorySpend = {
  category: string; totalSpent: number; transactions: number; shareOfSpent: number
}
type MerchantSpend = {
  merchantKey: string; category: string | null; totalSpent: number; transactions: number
}
type CycleReport = CycleOption & {
  year: number; month: number; totalTransactions: number; totalSpent: number
  totalIncome: number; uncategorizedSpent: number; categories: CategorySpend[]
  topMerchants: MerchantSpend[]; largestExpenses: ReportItem[]
}
type Category = { name: string; rules: number; transactions: number }
type Mapping = {
  mappingId: string; merchantKey: string; category: string | null
  behavior: Behavior; appliedCount: number; matchingTransactions: number
}
type CycleIncomeSettings = {
  usesAllIncomeTransactions: boolean
  categories: { name: string; incomeTransactions: number; definesCycle: boolean }[]
}
type ImportReviewItem = {
  transactionId: string; bookingDate: DateOnly; amount: number; description: string
  merchantKey: string; merchantRuleBehavior: Behavior
  suggestedCategory: string | null; suggestionConfidence: number | null
}
type ImportResult = {
  accountNumber: string; fileName: string; importedTransactions: number
  skippedDuplicates: number; autoCategorizedTransactions: number
  reviewTransactions: number; reviewQueue: ImportReviewItem[]
}
```

List transactions represent absent category/suggestion as empty strings and
absent confidence as zero. Import review items can have `null` suggestions
and return **unsigned** amounts; use full transaction data for edits. Report
largest expenses are signed and omit recurring/exclusion flags. The report
returns up to 8 merchants and 12 largest expenses. For a cycle report, `year`
and `month` are derived from the anchor date, not the end date.

### Categorization, corrections, and cycle settings

Example wire body for a one-off categorization:

```json
{
  "category": "Groceries",
  "saveRule": false,
  "ruleBehavior": "AutoApply",
  "excludeFromCalculations": false,
  "isMonthlyRecurring": false
}
```

- Require a nonblank category after trimming/collapsing whitespace. Use a
  picker with free text; treat suggestions as editable. `merchantKey` is
  optional and normalized server-side when supplied; omit it in the normal
  mobile flow to retain the existing key. Categorizing clears review and
  suggestion fields for the chosen row. Send **both current boolean flags**
  unless the user changed them; omitting either resets it to `false`.
- **One-off:** `saveRule:false`, only the selected row changes; an existing
  mapping is not overwritten. **Auto-apply:** `saveRule:true`,
  `ruleBehavior:"AutoApply"` creates/updates the mapping and also recategorizes
  all stored rows with that merchant key, regardless of cycle/direction or
  exclusion. **Always review:** `saveRule:true`, `ruleBehavior:"AlwaysReview"`
  categorizes the current row but sets the merchant to review on future
  qualifying imports; it does not reopen previously categorized rows. Explain
  bulk impact before saving Auto-apply. Review defaults to auto-apply unless
  the row's behavior is AlwaysReview; corrections default to one-off unless
  AlwaysReview. Show the selected mode explicitly before save.
- **Mapping management:** A mapping PUT in AutoApply mode requires a category
  and applies it to existing matching **expenses** (different scope from
  saving a rule via categorization). AlwaysReview clears the mapping's category
  and doesn't recategorize existing rows. The PUT response is the stored
  model with capitalized fields (`ID`, `MerchantKey`, `Category`, `Behavior`,
  `AppliedCount`, `CreatedAtUtc`, `UpdatedAtUtc`), not the list `Mapping` DTO.
  After success, re-fetch mappings for canonical shape and counts.
  `matchingTransactions` counts currently non-excluded matching expenses,
  not all records a categorization rule may touch. Confirm deletion; it removes
  the rule, not categories already assigned to transactions. Built-in merchant
  defaults (e.g., Amazon) can still apply without a saved rule.
- **Amount corrections:** Keep the sign of the original transaction in the
  standard UI and submit a finite, nonzero decimal amount. The API sets
  amount/debit/credit and does not automatically re-categorize. Don't send a
  localized decimal string, mismatched sign, or omitted amount. Cycle anchors
  and totals can change if a mutation affects qualifying income.
- **Cycle income settings:** PUT replaces the **entire shared selection**.
  Send `[]` explicitly to use all qualifying income. The server normalizes
  whitespace and deduplicates names case-insensitively; matching stored
  transaction categories is exact. GET lists configured entries, not every
  selectable category. Use known categories and/or a typed name in the picker.
  Treat all returned names as configured, including those with zero income
  rows or `definesCycle:false`; don't drop them on edit. Explain that changing
  this selection can move, remove, or create cycles for all Admins.

## 5. Files: import and export

**Import flow.** Use the OS document picker and accept a single `.xlsx` file
(case-insensitive extension). Send the original filename under multipart
field `file`; let the HTTP client write the multipart boundary. Use a readable
local copy or stream the picker URI as required on the target platform. Don't
parse or transform the workbook on-device. Show upload/processing progress or
an indeterminate state, and prevent repeat taps.

The server reads the first sheet of a Poste Italiane BancoPosta export. It
finds the `DATA CONTABILE` / `DESCRIZIONE OPERAZIONI` header in columns A/E,
uses columns A–E for booking date, value date, debit, credit and description,
and looks for `Conto BancoPosta n.:` in the first 20 rows (`UNKNOWN` if absent).
Use a real-format, anonymized test workbook rather than renaming a CSV.
The server skips already known row fingerprints and duplicates in the same
workbook, based on account, dates, amount, and description. This is not a
request-level idempotency guarantee; don't automatically retry an upload with
an uncertain outcome. New expenses may be categorized by existing rules or
sent for review; positive income is not auto-categorized by expense rules.
`autoCategorizedTransactions` and `reviewTransactions` are subsets of
`importedTransactions`, not additional imports. An all-duplicate response is a
successful import with zero new rows. Preserve the result if the follow-up
refresh fails. Handle wrong format, malformed workbooks, permission/URI
failure, and deployment upload limits (e.g. `413`) with actionable messages.

**Export flow.** Request the authenticated cycle export with the chosen format.
Use `Content-Disposition` for the filename (fallback:
`spending-report-{from}_to_{to}.{format}`) and `Content-Type` for sharing.
CSV is `text/csv` with a UTF-8 BOM; XLSX uses
`application/vnd.openxmlformats-officedocument.spreadsheetml.sheet`.
Write bytes to protected app storage and use the native Save/Share flow; don't
open the URL in an unauthenticated browser or include tokens in links. CSV has
report summary, categories and transactions sections; XLSX has Overview,
Categories and Transactions sheets. Excluded rows are omitted. Distinguish
download failure from user-cancelled sharing and delete temporary files when safe.

## 6. Networking, state, and rollout order

1. **Read path:** Gate navigation by Admin role. Load cycles first, resolve
   selection, and fetch the selected report plus the active screen's needed
   data. Load categories/mappings/settings/insights and comparison-cycle details
   on demand; do not block every screen on a full dashboard fan-out. Coalesce
   duplicate requests and reuse full selected-cycle data for charts.
2. **Writes:** Build detail forms and confirm bulk/destructive settings
   changes. Disable duplicate submits. After a successful rule change, import,
   settings update, categorization or amount edit, invalidate affected
   transactions, review counts, reports, categories, mappings and cycle options;
   reload the current view. A write that succeeds but whose refresh fails is
   **saved with stale data**, not a failed write. Refresh before retrying an
   uncertain mutation. Do not enqueue or replay writes offline.
3. **File flows and parity:** Add import/export; finish dashboard comparisons,
   drill-downs, and accessibility. Validate using the same test deployment in
   web and mobile before release.

Treat first load, refreshing, no data, no cycle, no review items, loading
additional pages, and stale data as distinct states. Support pull-to-refresh
and refresh when returning to Money. Cancel or ignore obsolete responses after
cycle/filter/account changes; partition keys by origin, session, cycle and
filters. On `401`, invoke shared reauthentication without a retry loop. On
`403`, clear Money data and exit the restricted view. On `400`, show
actionable validation feedback; on stale-record `404`, reload the data. On
transport/5xx errors, allow refresh/retry as appropriate. Decode errors as
text or JSON; do not assume a uniform JSON error wrapper. Never log tokens,
account numbers, raw transaction descriptions, workbook contents, or exports.
Mask account numbers in any UI that shows them; clear sensitive caches on
sign-out or account switch.

## 7. Acceptance checklist

Use a disposable test deployment and anonymized data, including two consecutive
cycles, recurring and excluded expenses, multiple income categories, an
uncategorized expense, and a merchant with several historical transactions.

| Scenario | Expected result |
| --- | --- |
| Admin, Writer, unauthenticated, and expired session | Admin has Money; non-Admin entry and deep links are blocked; API `403` is not a login loop; `401` invokes shared auth. |
| Booking range crosses a month or DST boundary | Mobile and web display the same dates, including both boundaries; value dates do not filter rows. |
| Empty database or no qualifying income | No blank cycle request, comparison, or export; Import, Income and settings stay accessible. |
| Change income category, amount or exclusion | Re-fetch anchors; a removed selection falls back correctly; cycle membership and totals match the server. |
| More than one page; switch filters and refresh mid-load | Correct array/envelope decoding, total badge and stable list; no duplicate IDs or obsolete results. Charts and globally sorted review do not use partial pages. |
| Weekly and comparison analytics | Check a truncated Monday-Sunday week, a recurring expense, and a previous-cycle elapsed-day comparison against the web; verify rounding and negative remaining. |
| Categorize one-off / AutoApply / AlwaysReview | One-off leaves other rows and mapping unchanged; AutoApply updates matching historical rows; future AlwaysReview expenses return to review. Retained flags survive each save. |
| Edit/delete a mapping; save settings with a zero-count category | PUT response and list shape handled separately; removing a rule preserves existing categories; zero-count configured category is retained. |
| Edit an expense amount | Decimal entry becomes a signed number; review/status flags remain; invalid or zero values are blocked before submit. |
| Import valid, duplicate-only, malformed, and oversized files | Correct count semantics and refresh; no duplicate upload on repeat tap; user sees useful failure messages. |
| Export CSV and XLSX on supported devices | Both open correctly with the selected date range and correct totals; files do not include excluded rows; success does not require a second login. |
| Lose connection during a write or switch account during loading | Unknown or stale state is distinguished from a failed write; no automatic replay or data exposure to the next session. |

Add client contract tests for DTO nullability and both transaction-list
response shapes, unit tests for dates/signed amounts/budget analytics, and
integration/device checks for document picking, native sharing, authorization
and post-write invalidation. Backend reference suite: `cd api-go && go test
./reports` (run on the implementation branch).

## 8. Source of truth

- [Money navigation](frontend/src/components/NavBar/navigationConfig.ts) and
  [web route gating](frontend/src/App.tsx).
- [Web dashboard](frontend/src/dashboard/legacy/App.tsx),
  [load and mutation flows](frontend/src/dashboard/legacy/hooks/useDashboard.ts),
  and [chart calculations](frontend/src/dashboard/legacy/components/overview/data.ts).
- [Money routes and handlers](api-go/reports/transaction_handler.go),
  [wire DTOs](api-go/reports/dto.go),
  [transaction/rule persistence](api-go/reports/transaction_service.go),
  and [workbook and report logic](api-go/reports/reports_imports.go).
- [Query contract tests](api-go/reports/transaction_queries_test.go),
  [report and import tests](api-go/reports/reports_imports_test.go),
  and [web dashboard fixtures](frontend/tests/dashboard-data.test.mjs).
