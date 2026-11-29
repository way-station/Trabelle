# ADR-0015: Next.js App Router with React and TypeScript; screens render on the client

- Status: Accepted
- Type: technical
- Date: 2026-06-08
- Issue: #81

## Context

The UI is map-centric (ADR-0002): custom spot cards, colour-coded pins and note panels that change as the user works. Building that by manipulating the DOM directly would be complex. Most screens are behind login and show per-user data from the Go API (ADR-0007), so search-engine rendering matters little, while interactivity matters a lot.

## Decision

We will build the frontend with **Next.js (App Router)**, **React** and **TypeScript** in strict mode, with the `@/*` path alias pointing at `src/`.

- **Routes are thin.** Each `app/**/page.tsx` only reads route params and renders one View component, e.g. `app/plans/[shareToken]/page.tsx` renders `<PlanView shareToken=… />`.
- **Screens render on the client.** View components and everything below them are `"use client"`. Data is fetched from the browser through the API client (ADR-0018), which sends the session cookie. We do not fetch data in Server Components or use Server Actions.
- The root layout provides the MUI theme (ADR-0019), the current-user context (ADR-0017) and the header.
- Current routes: `/`, `/register`, `/login`, `/profile`, `/plans`, `/plans/new`, `/plans/[shareToken]`.

We chose React because:

- **Component-based and reusable:** spot cards, pins and note panels are isolated components reused across views.
- **Declarative UI:** we describe the state and React updates only what changed, instead of imperatively editing the DOM around a map.
- **Predictable one-way data flow:** data flows down through props, which makes it easy to trace how spot data moves from the map to the detail panels.
- **A rich ecosystem:** mature libraries for maps, UI components and testing.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Server-side data fetching (Server Components, as first planned for the shared plan view in #100) | The session lives in a cookie for the Go API's origin; fetching on the Next.js server would need the cookie forwarded and a second network hop. The screens gain little from SSR. |
| A plain React SPA (Vite) | Next.js gives file-based routing, fonts and production builds with no extra setup, and leaves the door open to SSR later. |
| Vue / Svelte | The team knows React, and the map and UI libraries we use target React first. |

## Consequences

- Every screen follows the same shape: page → View → container → hooks (ADR-0016).
- First paint shows a loading state until the API answers; pages are not indexable by search engines with their data.
- The Next.js server does almost nothing at runtime; the app could be served as a static export if that ever helps deployment.
- `NEXT_PUBLIC_*` settings are inlined at build time, so the production image must be built per environment (ADR-0018).

---

<details>
<summary>日本語</summary>

# ADR-0015: Next.js App Router と React、TypeScript を使い、画面はクライアントで描く

- Status: Accepted
- Type: technical
- Date: 2026-06-08
- Issue: #81

## Context（背景）

UI は地図が中心である（ADR-0002）。スポットのカード、色分けしたピン、メモのパネルがあり、ユーザーの操作に合わせて変わる。DOM を直接いじってこれを作るのは複雑になる。ほとんどの画面はログインの後ろにあり、Go の API（ADR-0007）からユーザーごとのデータを出す。そのため、検索エンジン向けの描画はあまり重要ではなく、操作のしやすさがとても重要である。

## Decision（決定）

frontend は **Next.js（App Router）**、**React**、strict モードの **TypeScript** で作る。`@/*` のパスの別名は `src/` を指す。

- **ルートは薄くする。** `app/**/page.tsx` はルートのパラメーターを読んで、View のコンポーネントを 1 つ描くだけにする。たとえば `app/plans/[shareToken]/page.tsx` は `<PlanView shareToken=… />` を描く。
- **画面はクライアントで描く。** View のコンポーネントとその下はすべて `"use client"` にする。データはブラウザから API クライアント（ADR-0018）で取り、セッションの cookie も送る。Server Components でデータを取ったり、Server Actions を使ったりはしない。
- ルートのレイアウトで、MUI のテーマ（ADR-0019）、今のユーザーのコンテキスト（ADR-0017）、ヘッダーを渡す。
- 今のルート：`/`、`/register`、`/login`、`/profile`、`/plans`、`/plans/new`、`/plans/[shareToken]`。

React を選んだ理由：

- **コンポーネントに分けて使い回せる：** スポットのカード、ピン、メモのパネルを独立したコンポーネントにし、いくつもの画面で使い回す。
- **宣言的な UI：** 状態を書けば、React が変わったところだけを更新する。地図のまわりの DOM を命令的に書き換えなくてよい。
- **データが一方向に流れ、予想しやすい：** データは props で上から下へ流れる。スポットのデータが地図から詳しいパネルへどう渡るかを追いやすい。
- **豊かな周辺のライブラリ：** 地図、UI のコンポーネント、テストのための成熟したライブラリがある。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| サーバー側でデータを取る（最初は #100 で共有プランの画面をそうする予定だった、Server Components） | セッションは Go の API のオリジン向けの cookie にある。Next.js のサーバーでデータを取るには、cookie を中継し、通信を 1 回増やす必要がある。SSR にしても、画面が得るものは少ない。 |
| 素の React の SPA（Vite） | Next.js なら、ファイルによるルーティング、フォント、本番のビルドが追加の設定なしで手に入る。後で SSR を使う道も残る。 |
| Vue / Svelte | チームは React を知っている。使っている地図や UI のライブラリも、まず React を対象にしている。 |

## Consequences（影響）

- どの画面も同じ形になる。page → View → container → hooks（ADR-0016）。
- API が答えるまで、最初の描画は読み込み中の表示になる。データの入ったページを検索エンジンに載せることはできない。
- Next.js のサーバーは、実行時にほとんど何もしない。デプロイの助けになるなら、静的に書き出して出すこともできる。
- `NEXT_PUBLIC_*` の設定はビルドのときに埋め込まれるので、本番のイメージは環境ごとにビルドする必要がある（ADR-0018）。

</details>
