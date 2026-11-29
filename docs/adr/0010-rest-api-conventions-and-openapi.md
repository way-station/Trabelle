# ADR-0010: REST/JSON under /api/v1, documented in a hand-written OpenAPI file

- Status: Accepted
- Type: technical
- Date: 2026-05-14
- Issue: #6

## Context

The frontend is the only client of the API, but it is written in a different language (ADR-0007, ADR-0015), so the two sides need a clear, stable contract. Before #521 the contract had drifted: the frontend expected `{error}` while the backend returned `{message}` (#351), half the routes lacked the version prefix (#314, #525), and the OpenAPI file covered only the MVP endpoints.

## Decision

We will expose a REST API with these conventions:

- **Prefix:** every route is under `/api/v1`, including the health check.
- **Resources are nested by ownership:** `/plans/{plan_id}/pins/{pin_id}/notes/{note_id}`, `/plans/{plan_id}/members/{user_id}`. A plan is also addressable by its share token: `/plans/{share_token}`.
- **JSON in and out, with `snake_case` field names.** Timestamps are RFC 3339 in UTC; IDs are UUID strings.
- **Status codes:** `201` with the created resource, `200` with the updated or fetched resource, `204` with no body for deletes and logout. `400` for invalid input, `401` without a valid session, `403` when the session may not access the resource, `404` when it does not exist, `409` for conflicts, `500` otherwise.
- **Errors are always `{"message": "..."}`.** Internal errors never leak details.
- **Partial updates use `PATCH`;** absent fields are left unchanged.
- **CORS** allows only the origins listed in `CORS_ALLOWED_ORIGINS`, with credentials, so the browser can send the session cookie.
- **Documentation:** `backend/swagger/openapi.yaml` (OpenAPI 3.0) documents every endpoint, the cookie security scheme and the shared responses. It is written by hand, served locally by swagger-ui, and checked with `redocly lint`. Any API change updates it in the same PR.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Spec-first with code generation (oapi-codegen, openapi-typescript) | Removes drift between the spec, Go and TypeScript, but adds generators and generated code to maintain. A candidate if the API grows; for now the frontend validates every response with zod (ADR-0018). |
| GraphQL | One client with simple, resource-shaped screens does not need flexible queries. |
| Version in a header instead of the URL | A URL prefix is visible in logs, proxies and the browser, and is simple to route. |
| camelCase JSON | `snake_case` matches the database columns and Go struct tags; the frontend mappers already convert to camelCase view models (ADR-0016). |

## Consequences

- Every endpoint follows the same shape, so a new one can be written and consumed by copying an existing one.
- The OpenAPI file can drift from the code because nothing generates or tests it; the PR review is the only guard.
- The contract is written three times (Go handler structs, OpenAPI, zod schemas). A mismatch shows up at runtime as a zod validation error in the frontend.
- A future breaking change can be introduced as `/api/v2` alongside `/api/v1`.

---

<details>
<summary>日本語</summary>

# ADR-0010: /api/v1 の下の REST/JSON にし、手書きの OpenAPI で記述する

- Status: Accepted
- Type: technical
- Date: 2026-05-14
- Issue: #6

## Context（背景）

API を使うのは frontend だけだが、frontend は別の言語で書かれている（ADR-0007、ADR-0015）。そのため、両者の間にははっきりした、変わらない約束ごとが要る。#521 の前には、約束ごとがずれていた。frontend は `{error}` を待っていたが backend は `{message}` を返していた（#351）。ルートの半分にはバージョンのプレフィックスがなかった（#314、#525）。OpenAPI のファイルには MVP のエンドポイントしかなかった。

## Decision（決定）

次の決まりに従う REST の API を出す。

- **プレフィックス：** ヘルスチェックも含めて、すべてのルートを `/api/v1` の下に置く。
- **リソースは持ち主に沿って入れ子にする：** `/plans/{plan_id}/pins/{pin_id}/notes/{note_id}`、`/plans/{plan_id}/members/{user_id}`。プランは共有トークンでも指せる：`/plans/{share_token}`。
- **入出力は JSON で、項目名は `snake_case` にする。** 時刻は UTC の RFC 3339、ID は UUID の文字列にする。
- **ステータスコード：** 作ったら作ったリソースと `201`、更新や取得はそのリソースと `200`、削除とログアウトは本文なしの `204`。入力が正しくなければ `400`、有効なセッションがなければ `401`、セッションがそのリソースに触れられなければ `403`、存在しなければ `404`、ぶつかれば `409`、それ以外は `500`。
- **エラーはいつも `{"message": "..."}` にする。** 内部のエラーの詳細は外に出さない。
- **一部の更新には `PATCH` を使う。** 送られなかった項目は変えない。
- **CORS** は `CORS_ALLOWED_ORIGINS` に並べたオリジンだけを、認証情報付きで許す。そうすればブラウザがセッションの cookie を送れる。
- **ドキュメント：** `backend/swagger/openapi.yaml`（OpenAPI 3.0）に、すべてのエンドポイント、cookie のセキュリティスキーム、共通のレスポンスを書く。手で書き、ローカルでは swagger-ui で見せ、`redocly lint` で確かめる。API を変えたら、同じ PR でこのファイルも直す。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| spec-first にしてコードを生成する（oapi-codegen、openapi-typescript） | 仕様、Go、TypeScript の間のずれはなくなるが、生成の道具と生成されたコードを保守することになる。API が大きくなったら候補になる。今は frontend がすべてのレスポンスを zod で確かめている（ADR-0018）。 |
| GraphQL | 使うのは 1 つのクライアントで、画面もリソースの形に沿った単純なものなので、柔軟なクエリは要らない。 |
| バージョンを URL ではなくヘッダーに入れる | URL のプレフィックスなら、ログ、プロキシ、ブラウザで見え、ルーティングも簡単である。 |
| JSON を camelCase にする | `snake_case` のほうが、データベースの列や Go のタグと合う。frontend の mapper で camelCase の ViewModel に直す（ADR-0016）。 |

## Consequences（影響）

- どのエンドポイントも同じ形なので、新しいものは既存のものを真似て書けるし、使える。
- OpenAPI のファイルは、何からも生成されず、テストもされないので、コードとずれることがある。防ぐのは PR のレビューだけである。
- 約束ごとを 3 回書くことになる（Go のハンドラーの構造体、OpenAPI、zod のスキーマ）。食い違いは、frontend での zod の検証エラーとして実行時に現れる。
- 将来、互換性を壊す変更は、`/api/v1` と並べて `/api/v2` として入れられる。

</details>
