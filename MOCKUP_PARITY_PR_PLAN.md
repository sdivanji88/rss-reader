# Mockup Parity Sequenced PR Plan

This plan brings the current frontend to mockup parity in safe, incremental PRs while preserving all existing API contracts and flows.

## Objectives

- Match UI structure and copy to the mockup across all pages.
- Preserve existing backend contracts and client API request/response shapes.
- Avoid regressions by shipping in small, verifiable steps.

## Non-Negotiable Guardrails

- Do not change endpoint paths, HTTP methods, payload fields, or response assumptions in `frontend/src/api/client.ts`.
- Keep existing React Query keys and invalidation logic unless a key is duplicated/incorrect.
- Prefer UI-level adapters/computed values over API schema changes.
- Every PR must include a manual regression pass for core flows.

## PR Sequence

## PR 1: Foundation and Routing Safety

**Goal:** Stabilize app shell and route compatibility before visual refactors.

**Scope**
- Resolve provider/router duplication between `frontend/src/main.tsx` and `frontend/src/App.tsx`.
- Add compatibility route so both `/follow` and `/follow-sources` render Follow Sources page.
- Add sidebar footer (`© 2026 RSS Reader`) and align shell spacing to mockup baseline.

**Files**
- `frontend/src/main.tsx`
- `frontend/src/App.tsx`
- `frontend/src/components/Sidebar.tsx`

**Acceptance Criteria**
- App boots cleanly without duplicate router/provider nesting.
- Navigating to `/follow` and `/follow-sources` both works.
- Sidebar includes footer and retains existing nav behavior.

**Regression Checks**
- Load all routes from sidebar.
- Confirm no API call failures introduced by routing changes.

---

## PR 2: Feeds Page Parity (Highest Priority)

**Goal:** Match mockup `/feeds` layout and interaction model while preserving feed operations.

**Scope**
- Add subtitle under `Feeds` title.
- Replace top-right action buttons with mockup-style table/tree layout.
- Add `All Feeds` header row with total unread count.
- Folder rows: chevron, folder name, topic count, right unread count.
- Topic rows: title, optional favorite marker, right unread count.
- Use overflow action menu (`...`) instead of inline hover icon buttons.

**Files**
- `frontend/src/pages/FeedsPage.tsx`
- (optional shared menu UI helper if needed)

**API-Safe Mapping Rules**
- Keep existing mutations (`addFavorite`, `deleteFeed`, `deleteFolder`).
- Compute unread counts from available data; if absent, fallback to `0` (no API changes).

**Acceptance Criteria**
- `/feeds` visually resembles mockup structure and spacing.
- Existing favorite/delete actions are still reachable from overflow menus.
- No changes to backend payloads/endpoints.

**Regression Checks**
- Expand/collapse folders still works.
- Delete feed/folder still updates UI after cache invalidation.

---

## PR 3: Shared Visual System + ArticleCard Parity

**Goal:** Align shared styles and card pattern used across multiple pages.

**Scope**
- Tune theme tokens in `index.css` to mockup neutral palette and blue accents.
- Update `ArticleCard` to mockup-like structure:
  - thumbnail-first layout
  - title/excerpt/meta row
  - bookmark/read actions styled to match mockup intent
- Remove or isolate conflicting legacy styles from `frontend/src/styles.css` if unused.

**Files**
- `frontend/src/index.css`
- `frontend/src/components/ArticleCard.tsx`
- `frontend/src/styles.css` (if cleanup is needed)

**Acceptance Criteria**
- Article cards across pages appear consistent with mockup card hierarchy.
- Existing `onReadLater` and `onRead` callbacks continue working.

**Regression Checks**
- Read later action still triggers correct mutation.
- Opening article still records read when callback is provided.

---

## PR 4: Today + Search + AI Feed Parity

**Goal:** Bring high-traffic discovery pages to mockup parity with minimal behavioral changes.

**Scope**
- `TodayPage`:
  - Rename/align tabs and helper text to mockup.
  - Keep existing data sources (`my-feed` and explore/search).
- `SearchPage`:
  - Add explicit Search CTA button.
  - Add result summary line (`Found N results...`).
  - Align result card metadata placement.
- `AIFeedPage`:
  - Match prompt/copy and result card treatment.
  - Keep `createAIFeed` and history wiring intact.

**Files**
- `frontend/src/pages/TodayPage.tsx`
- `frontend/src/pages/SearchPage.tsx`
- `frontend/src/pages/AIFeedPage.tsx`

**Acceptance Criteria**
- Page copy and layout align with mockup intent.
- Existing API calls and query behavior remain intact.

**Regression Checks**
- Search still executes only when expected.
- AI feed generation still renders results and sources.

---

## PR 5: Follow Sources Parity (Form-Led UX)

**Goal:** Transition Follow Sources to mockup-style guided form UX without breaking existing source APIs.

**Scope**
- Rework page into tabbed input experience (Websites, Reddit; keep Google News accessible).
- Add destination folder selection UI (existing/new folder).
- Add "Recently Added" section.
- Preserve existing modal/mutation behavior where needed, but present mockup-first UX.

**Files**
- `frontend/src/pages/FollowSourcesPage.tsx`

**Acceptance Criteria**
- Page interaction model matches mockup structure.
- `addWebsite`, `addReddit`, and `addGoogleNews` still function.

**Regression Checks**
- Add source for each type still works.
- `feeds` and `feed-tree` views reflect additions after invalidation.

---

## PR 6: Read Later + Recently Read + Favorites Parity

**Goal:** Complete remaining page parity and close consistency gaps.

**Scope**
- `ReadLaterPage`: mockup-style count copy and list presentation.
- `RecentlyReadPage`: mockup-style heading/copy/list presentation.
- `FavoritesPage`: refactor from flat entity list to sectioned/topic-centric display with unread cues and article previews where data permits.

**Files**
- `frontend/src/pages/ReadLaterPage.tsx`
- `frontend/src/pages/RecentlyReadPage.tsx`
- `frontend/src/pages/FavoritesPage.tsx`

**Acceptance Criteria**
- Remaining pages visually and structurally aligned with mockup.
- Favorite/remove actions still call existing APIs and update correctly.

**Regression Checks**
- Read later remove still works.
- Favorites add/remove still works from Feeds and Favorites pages.

---

## PR 7: QA Hardening and Polish

**Goal:** Final parity pass and release confidence.

**Scope**
- Visual pass for spacing, typography, icon sizes, and hover states.
- Accessibility sanity checks (focus states, keyboard navigation, contrast).
- Remove dead styles/components introduced during refactor.
- Lint/typecheck/build cleanup.

**Files**
- Any touched UI files from PRs 1-6

**Acceptance Criteria**
- No new lint/type errors.
- No route-level regressions.
- Core API-backed flows pass manual smoke checks.

**Regression Checks**
- Route smoke: `/`, `/feeds`, `/follow`, `/follow-sources`, `/ai-feed`, `/search`, `/read-later`, `/recently-read`, `/favorites`
- API smoke:
  - add/delete source/feed/folder
  - add/remove favorites
  - read later add/remove
  - record read
  - search and AI feed generation

---

## Suggested PR Size and Review Strategy

- Target 1 PR per logical chunk above; avoid mixing unrelated pages.
- Keep each PR under ~300-500 changed lines where possible.
- Include before/after screenshots for affected pages.
- Note explicit "API contract unchanged" confirmation in each PR description.

## Rollback Strategy

- If a parity PR causes behavior regressions, revert that PR only and continue with unaffected ones.
- Avoid cross-PR dependencies except where noted (PR 1 should land first).
