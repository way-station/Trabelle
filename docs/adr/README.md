# Architecture Decision Records

Decisions that shape Trabelle, one per file. How we write and change them is described in [ADR-0001](0001-record-decisions-as-adrs.md); new ADRs start from [`template.md`](template.md).

## Process and repository

| ADR | Decision |
| --- | --- |
| [0001](0001-record-decisions-as-adrs.md) | Decisions are recorded as ADRs in `docs/adr/`, in English with a Japanese translation. Accepted ADRs are not rewritten; a new ADR supersedes them. |
| [0005](0005-monorepo-layout.md) | One repository holds `backend/`, `frontend/`, `infra/` and `docs/`. Each app owns its toolchain versions; local development runs on docker-compose. |
| [0006](0006-issue-driven-workflow.md) | Parent issue → sub-issues → one branch per layer, merged into a per-feature parent branch, then one PR to `main`. Conventional Commits, lefthook, CI and Codecov guard quality. |

## Product (business)

| ADR | Decision |
| --- | --- |
| [0002](0002-one-stop-travel-planning.md) | Trabelle keeps a trip's spots, notes and pre-travel information on one map. MVP and v2 are done; real-time is v3. Photos and social posting are out of scope. |
| [0003](0003-plan-membership-and-access.md) | Plans are edited only by their members; the creator is the first member. Reading via share link needs login. Users act only on themselves. |
| [0004](0004-reuse-spots-from-other-users.md) | Spots pinned from search results are saved and searched first; the external API is called only when nothing matches locally. |

## Backend

| ADR | Decision |
| --- | --- |
| [0007](0007-go-single-service-with-chi.md) | One Go service. Routing with chi; everything else from the standard library plus uuid, lib/pq and bcrypt. |
| [0008](0008-clean-architecture-layers.md) | Domain, Application, Infrastructure and Presentation layers. Business rules in Domain/Application; use cases always return DTOs; wiring by hand in `router.New`. |
| [0009](0009-postgresql-database-sql-and-migrations.md) | PostgreSQL 16 through `database/sql` and hand-written SQL. SQL migrations with up/down files, applied at startup under an advisory lock. |
| [0010](0010-rest-api-conventions-and-openapi.md) | REST/JSON under `/api/v1`, `snake_case`, RFC 3339 UTC, `{"message"}` errors. A hand-written OpenAPI 3.0 file documents every endpoint. |
| [0011](0011-password-otp-login-with-cookie-sessions.md) | Login with password, then a 6-digit emailed code. Sessions live in PostgreSQL; the browser holds only an HttpOnly, SameSite=Lax cookie, Secure outside development. |
| [0012](0012-authorization-middleware.md) | `Authenticate`, `RequireSelf` and `RequirePlanMember` middleware enforce access per route group; relationship checks (pin ↔ plan) stay in use cases. |
| [0013](0013-tomtom-search-api.md) | Spot auto-complete uses the TomTom Search API behind the domain `spot.Searcher` interface. |
| [0014](0014-backend-testing-strategy.md) | Domain unit tests; repositories and HTTP tested against a real PostgreSQL; Presentation has integration tests only; use-case tests are optional. |

## Frontend

| ADR | Decision |
| --- | --- |
| [0015](0015-nextjs-app-router-client-rendered.md) | Next.js App Router, React and strict TypeScript. Pages are thin; screens render and fetch on the client. |
| [0016](0016-frontend-five-layers.md) | Each feature is split into Types, Hooks, Mapper, Container and UI; imports point one way; containers and UI are per screen. |
| [0017](0017-server-state-in-hooks.md) | Server data lives in feature hooks, only the current user is in context, and there are no optimistic updates or state libraries. |
| [0018](0018-api-client-with-zod-validation.md) | One fetch-based API client validates every response with zod, sends cookies, and reads its base URL only from `NEXT_PUBLIC_API_BASE_URL`. |
| [0019](0019-tailwind-first-mui-for-components.md) | Tailwind by default; MUI only for UI components; tweaks on MUI components with Tailwind, not `sx`/`styled()`. |
| [0020](0020-oxlint-and-oxfmt.md) | oxlint and oxfmt are the only linter and formatter; ESLint and Prettier are not used. |
| [0021](0021-map-adapter-tomtom-maps.md) | The map SDK sits behind a `MapAdapter` interface; the TomTom Maps SDK implements it. |
| [0022](0022-frontend-testing-strategy.md) | Jest and Testing Library, one test per source file and layer; MSW only for local development. |

---

<details>
<summary>日本語</summary>

# Architecture Decision Records

Trabelle の形を決めた判断を、1 ファイルに 1 つずつ置く。書き方と変え方は [ADR-0001](0001-record-decisions-as-adrs.md) にある。新しい ADR は [`template.md`](template.md) から書き始める。

## 進め方とリポジトリ

| ADR | 決めたこと |
| --- | --- |
| [0001](0001-record-decisions-as-adrs.md) | 判断は `docs/adr/` に ADR として残す。英語で書き、日本語訳を付ける。採用した ADR は書き換えず、新しい ADR で置き換える。 |
| [0005](0005-monorepo-layout.md) | 1 つのリポジトリに `backend/`、`frontend/`、`infra/`、`docs/` を置く。道具の版はアプリごとに持つ。ローカルの開発は docker-compose で動かす。 |
| [0006](0006-issue-driven-workflow.md) | 親 Issue → sub-issue → 層ごとのブランチを機能ごとの親ブランチに merge し、最後に `main` へ PR を 1 つ出す。Conventional Commits、lefthook、CI、Codecov で品質を守る。 |

## プロダクトの判断（business）

| ADR | 決めたこと |
| --- | --- |
| [0002](0002-one-stop-travel-planning.md) | 旅行のスポット、メモ、出発前の情報を 1 枚の地図にまとめる。MVP と v2 は完了し、リアルタイムは v3。写真と SNS のような投稿は作らない。 |
| [0003](0003-plan-membership-and-access.md) | プランを編集できるのはメンバーだけで、作った人が最初のメンバーになる。共有リンクで見るにはログインが要る。ユーザーは自分のことだけを操作できる。 |
| [0004](0004-reuse-spots-from-other-users.md) | 検索結果からピンにしたスポットを保存し、先にそこを探す。手元に一致するものがないときだけ外部の API を呼ぶ。 |

## backend

| ADR | 決めたこと |
| --- | --- |
| [0007](0007-go-single-service-with-chi.md) | Go の 1 つのサービスにする。ルーティングは chi、ほかは標準ライブラリと uuid、lib/pq、bcrypt だけを使う。 |
| [0008](0008-clean-architecture-layers.md) | Domain、Application、Infrastructure、Presentation の 4 層にする。業務の決まりは Domain／Application に置き、usecase はいつも DTO を返す。組み立ては `router.New` で手で書く。 |
| [0009](0009-postgresql-database-sql-and-migrations.md) | PostgreSQL 16 を `database/sql` と手書きの SQL で使う。マイグレーションは up/down の SQL ファイルにし、起動時に advisory lock をかけて流す。 |
| [0010](0010-rest-api-conventions-and-openapi.md) | `/api/v1` の下の REST/JSON にする。`snake_case`、UTC の RFC 3339、`{"message"}` のエラー。手書きの OpenAPI 3.0 にすべてのエンドポイントを書く。 |
| [0011](0011-password-otp-login-with-cookie-sessions.md) | パスワードの後、メールで届く 6 桁のコードでログインする。セッションは PostgreSQL に置き、ブラウザは HttpOnly、SameSite=Lax、開発以外では Secure の cookie だけを持つ。 |
| [0012](0012-authorization-middleware.md) | `Authenticate`、`RequireSelf`、`RequirePlanMember` のミドルウェアで、ルートのグループごとにアクセスを守る。つながりの確認（ピン ↔ プラン）は usecase に残す。 |
| [0013](0013-tomtom-search-api.md) | スポットの自動補完には TomTom Search API を使い、ドメインの `spot.Searcher` のインターフェースの後ろに置く。 |
| [0014](0014-backend-testing-strategy.md) | Domain はユニットテスト。リポジトリと HTTP は本物の PostgreSQL を相手に試す。Presentation は結合テストだけにし、usecase のテストは任意にする。 |

## frontend

| ADR | 決めたこと |
| --- | --- |
| [0015](0015-nextjs-app-router-client-rendered.md) | Next.js App Router、React、strict の TypeScript を使う。page は薄くし、画面はクライアントで描いてデータを取る。 |
| [0016](0016-frontend-five-layers.md) | 機能ごとに Types、Hooks、Mapper、Container、UI に分ける。import は一方向にし、container と UI は画面ごとにする。 |
| [0017](0017-server-state-in-hooks.md) | サーバーのデータは機能の hook に置き、コンテキストに置くのは今のユーザーだけにする。楽観的更新も状態管理のライブラリも使わない。 |
| [0018](0018-api-client-with-zod-validation.md) | fetch を使った 1 つの API クライアントで、すべてのレスポンスを zod で確かめ、cookie を送り、接続先は `NEXT_PUBLIC_API_BASE_URL` からだけ読む。 |
| [0019](0019-tailwind-first-mui-for-components.md) | 基本は Tailwind。MUI は UI のコンポーネントにだけ使い、MUI の細かい調整も `sx`／`styled()` ではなく Tailwind で行う。 |
| [0020](0020-oxlint-and-oxfmt.md) | lint は oxlint、整形は oxfmt だけを使う。ESLint と Prettier は使わない。 |
| [0021](0021-map-adapter-tomtom-maps.md) | 地図の SDK は `MapAdapter` のインターフェースの後ろに置き、TomTom Maps SDK で実装する。 |
| [0022](0022-frontend-testing-strategy.md) | Jest と Testing Library を使い、元のファイルと層ごとに 1 つのテストを置く。MSW はローカルの開発だけに使う。 |

</details>
