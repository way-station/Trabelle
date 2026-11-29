# ADR-0007: The backend is one Go service; chi for routing, the standard library for the rest

- Status: Accepted
- Type: technical
- Date: 2026-05-14
- Issue: #12

## Context

Trabelle needs an HTTP API that serves plans, pins, notes, users and country guides, calls an external search API for spot auto-complete, and will later need real-time collaboration (v3, ADR-0002). The team is small, so the stack must be quick to learn, easy to deploy, and hard to misuse.

## Decision

We will write the backend in **Go**, as **one service** (`backend/cmd/api`) built into a single binary. A separate `cmd/seed` command loads curated data such as country guides.

- **Routing:** `go-chi/chi` v5, with its `Logger` and `Recoverer` middleware and `go-chi/cors` for CORS.
- **Everything else from the standard library:** `net/http` for the server, `encoding/json` for JSON, `database/sql` for the database (ADR-0009), `context` for cancellation.
- **Only small, focused dependencies beyond that:** `google/uuid` for IDs, `lib/pq` as the PostgreSQL driver, `golang.org/x/crypto/bcrypt` for password hashing.
- The Go version is pinned in `backend/go.mod`; static analysis uses golangci-lint (errcheck with type-assertion checks, govet, staticcheck, unused, ineffassign, gosimple).

We chose Go because:

- **Performance and concurrency:** goroutines handle many concurrent requests and outbound calls (the search API now, real-time features later) without extra machinery.
- **A strict type system:** mistakes surface at compile time, which keeps a growing codebase maintainable.
- **Simple deployment:** one static binary in a small container image.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Node.js / TypeScript | Would let us share types with the frontend, but offers weaker guarantees at runtime and a heavier dependency tree. |
| A full Go web framework (Gin, Echo, Fiber) | chi stays compatible with `net/http`, so handlers and middleware are plain standard-library types and the framework can be swapped out. |
| Several services (e.g. a separate search service) | No load or team-size reason to split yet; one service keeps deployment and local development simple. |

## Consequences

- Handlers and middleware are ordinary `http.Handler`s, so they test with `httptest` and need no framework knowledge.
- Things a framework would give us for free (request binding, validation, error rendering) are written by hand in each handler.
- One binary means the API scales and deploys as a unit.
- The frontend and backend do not share types; the contract is kept in OpenAPI and frontend zod schemas (ADR-0010, ADR-0018).

---

<details>
<summary>日本語</summary>

# ADR-0007: backend は Go の 1 つのサービスにする。ルーティングは chi、ほかは標準ライブラリを使う

- Status: Accepted
- Type: technical
- Date: 2026-05-14
- Issue: #12

## Context（背景）

Trabelle には、プラン、ピン、メモ、ユーザー、国別ガイドを返す HTTP の API が要る。スポットの自動補完のために外部の検索 API を呼び、後にはリアルタイムの共同編集も必要になる（v3、ADR-0002）。チームは小さいので、覚えやすく、デプロイしやすく、間違った使い方をしにくい技術が必要である。

## Decision（決定）

backend は **Go** で書き、1 つのバイナリにビルドする **1 つのサービス**（`backend/cmd/api`）にする。国別ガイドなど、用意したデータの投入には別のコマンド `cmd/seed` を使う。

- **ルーティング：** `go-chi/chi` v5 を使う。ミドルウェアは chi の `Logger` と `Recoverer`、CORS は `go-chi/cors` を使う。
- **ほかは標準ライブラリを使う：** サーバーは `net/http`、JSON は `encoding/json`、データベースは `database/sql`（ADR-0009）、キャンセルは `context`。
- **それ以外は、小さく目的のはっきりした依存だけにする：** ID の `google/uuid`、PostgreSQL のドライバの `lib/pq`、パスワードのハッシュの `golang.org/x/crypto/bcrypt`。
- Go の版は `backend/go.mod` に固定する。静的解析には golangci-lint を使う（型アサーションも確かめる errcheck、govet、staticcheck、unused、ineffassign、gosimple）。

Go を選んだ理由：

- **性能と並行処理：** goroutine を使えば、たくさんの同時リクエストや外向きの呼び出し（今は検索 API、後にはリアルタイムの機能）を、特別な仕組みなしにさばける。
- **厳しい型：** 間違いがコンパイルのときに見つかるので、大きくなっていくコードを保守しやすい。
- **デプロイが簡単：** 小さなコンテナイメージに、静的なバイナリが 1 つ入るだけである。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| Node.js / TypeScript | frontend と型を共有できるが、実行時の保証は弱く、依存も重い。 |
| Go の大きな Web フレームワーク（Gin、Echo、Fiber） | chi は `net/http` と互換なので、ハンドラーもミドルウェアも標準ライブラリの型のままで済み、乗り換えもできる。 |
| 複数のサービスに分ける（例：検索だけ別にする） | 負荷やチームの大きさの面で、まだ分ける理由がない。1 つのサービスのほうが、デプロイもローカルの開発も簡単である。 |

## Consequences（影響）

- ハンドラーもミドルウェアも普通の `http.Handler` なので、`httptest` でテストでき、フレームワークの知識も要らない。
- フレームワークなら用意してくれるもの（リクエストの読み取り、バリデーション、エラーの出し方）は、ハンドラーごとに手で書く。
- バイナリが 1 つなので、API はまとめてスケールし、まとめてデプロイする。
- frontend と backend は型を共有しない。約束ごとは OpenAPI と frontend の zod のスキーマで保つ（ADR-0010、ADR-0018）。

</details>
