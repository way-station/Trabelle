# ADR-0017: Server data lives in feature hooks; only the current user is global; no optimistic updates

- Status: Accepted
- Type: technical
- Date: 2026-06-08
- Issue: #92

## Context

The screens show data owned by the API (plans, pins, notes, members, guides) and a little UI state (an open panel, a draft note). We need to decide where each kind of state lives and how it changes after a write, without adding more machinery than a small app needs.

## Decision

We will keep state in these places:

| State | Where |
| --- | --- |
| Server data for a screen | In the feature hook (`usePins`, `usePlan`, …) with `useState`, exposed through that screen's container (ADR-0016). |
| The logged-in user | `UserProvider` (React context) at the root, wrapping `useUser`; read with `useUserContext()`. |
| UI state (open panels, form inputs, edit mode) | Local `useState` in the component that owns it. |
| Route data (which plan) | The URL (`/plans/[shareToken]`). |

How writes work:

- **No optimistic updates.** After a create, update or delete succeeds, the hook updates its state with the **server's response** (or removes the item). If the request fails, state is unchanged and `error` is set.
- Every hook exposes `loading` and `error`. Fallback error messages come from `src/lib/messages.ts`; the backend's `message` is shown when available.
- A screen shows its full-page loading state only on the **first** load (`loading && !data`), so later writes do not unmount the map (#215).

We will not add a state-management or data-fetching library (Redux, Zustand, TanStack Query, SWR) for now.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| TanStack Query / SWR | Caching, deduplication and background refetching are not needed yet: each screen loads its own data once. A candidate when several screens share the same data or real-time updates arrive (v3). |
| A global store (Redux, Zustand) | Most state belongs to one screen; a global store would add boilerplate without sharing anything. |
| Optimistic updates | Rolling back on failure adds complexity; API writes are fast, and showing exactly what the server stored avoids drift. |

## Consequences

- State is easy to follow: one hook owns one kind of data, and the UI only shows what the server confirmed.
- There is no cache: two screens that need the same data each fetch it, and navigating back refetches.
- After a write, the UI waits for the round trip before it changes.
- Data changed by another member is not seen until the page reloads; this is the gap v3 (real-time) is meant to close.

---

<details>
<summary>日本語</summary>

# ADR-0017: サーバーのデータは機能ごとの hook に置き、全体で持つのは今のユーザーだけにする。楽観的更新はしない

- Status: Accepted
- Type: technical
- Date: 2026-06-08
- Issue: #92

## Context（背景）

画面には、API が持つデータ（プラン、ピン、メモ、メンバー、ガイド）と、少しの UI の状態（開いているパネル、書きかけのメモ）が出る。それぞれの状態をどこに置き、書き込んだ後にどう変えるかを、小さなアプリに要る以上の仕組みを足さずに決める必要がある。

## Decision（決定）

状態は次の場所に置く。

| 状態 | 置き場所 |
| --- | --- |
| 画面のためのサーバーのデータ | 機能の hook（`usePins`、`usePlan` など）の中の `useState`。その画面の container を通して渡す（ADR-0016）。 |
| ログインしているユーザー | ルートの `UserProvider`（React のコンテキスト）。`useUser` を包み、`useUserContext()` で読む。 |
| UI の状態（開いているパネル、フォームの入力、編集中か） | それを持つコンポーネントの中の `useState`。 |
| ルートのデータ（どのプランか） | URL（`/plans/[shareToken]`）。 |

書き込みの扱い：

- **楽観的更新はしない。** 作成、更新、削除が成功したら、hook は**サーバーのレスポンス**で状態を更新する（または項目を取り除く）。失敗したら状態は変えず、`error` を入れる。
- どの hook も `loading` と `error` を出す。代わりのエラーメッセージは `src/lib/messages.ts` から取り、backend の `message` があればそれを見せる。
- 画面全体の読み込み中の表示は、**最初**の読み込み（`loading && !data`）のときだけ出す。そうすれば、後の書き込みで地図が消えることはない（#215）。

状態管理やデータ取得のライブラリ（Redux、Zustand、TanStack Query、SWR）は、今は入れない。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| TanStack Query / SWR | キャッシュ、重複の除去、裏での再取得は、まだ要らない。どの画面も自分のデータを 1 回読むだけである。いくつもの画面が同じデータを使うようになったり、リアルタイムの更新（v3）が入ったりしたら候補になる。 |
| 全体のストア（Redux、Zustand） | ほとんどの状態は 1 つの画面のものである。全体のストアにしても、共有するものがないまま決まりきったコードが増える。 |
| 楽観的更新 | 失敗したときに巻き戻すのが複雑になる。API への書き込みは速く、サーバーが保存したものをそのまま見せればずれも起きない。 |

## Consequences（影響）

- 状態を追いやすい。1 つの hook が 1 種類のデータを持ち、UI はサーバーが確かめたものだけを見せる。
- キャッシュはない。同じデータを使う 2 つの画面はそれぞれ取りに行き、戻るとまた取りに行く。
- 書き込んだ後、UI は往復が終わるまで変わらない。
- ほかのメンバーが変えたデータは、ページを読み込み直すまで見えない。v3（リアルタイム）で埋めるのは、この隙間である。

</details>
