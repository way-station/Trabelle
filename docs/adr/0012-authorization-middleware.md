# ADR-0012: Enforce authentication and authorization with middleware in the Presentation layer

- Status: Accepted
- Type: technical
- Date: 2026-11-29
- Issue: #526

## Context

ADR-0003 decides who may do what: some routes are public, some need a session, some only the user themselves, and plan-scoped routes only the plan's members. Before #526 nothing enforced this. Writing the checks in every handler would repeat the same code dozens of times and make a forgotten check easy to miss in review.

## Decision

We will enforce access with middleware in `backend/internal/middleware`, applied per route in `router.go`. Every middleware is a plain `func(http.Handler) http.Handler`, so it composes with chi's `Use`, `With` and `Group`.

- **`Authenticate(resolver)`** reads the `session_token` cookie, resolves it to a user through the user use case, and stores the user ID in the request context. Missing, unknown or expired sessions get `401`.
- **`RequireSelf("id")`** lets the request through only if the `{id}` URL parameter is the authenticated user (`403` otherwise).
- **`RequirePlanMember(checker, resolver)`** lets the request through only if the authenticated user is a member of the target plan (`403` otherwise). The resolver decides how to find the plan: `PlanIDFromURLParam("plan_id")`, or a share-token resolver for `/plans/{share_token}/publish`.
- `router.go` groups routes by access level (public → authenticated → self only / plan members only), so the rules are readable in one place.
- Handlers read the current user with `middleware.UserIDFromContext`.
- **Checks that depend on data relationships stay in the use case.** A note request must name a pin that belongs to the plan in the URL; otherwise a member of plan A could reach plan B's notes through `/plans/{A}/pins/{B's pin}/notes`. The note use case verifies this and returns `404`.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Check access inside each handler | Repeats the same lookups in every handler; a missing check is invisible in the router. |
| Put authorization in the use cases | Use cases would need the session and HTTP concepts. Membership is a precondition of the request, not part of the business operation. |
| A policy engine (Casbin, OPA) | Three simple rules do not justify a policy language and its runtime. |

## Consequences

- The access level of every route is visible in `router.go`; adding a route to the right group is enough to protect it.
- Membership is checked with one query per request, before the handler runs.
- Middleware is tested only through the router (Presentation tests are integration tests, ADR-0014), including public routes, `401`, `403` and the cross-plan note case.
- Rules that depend on relationships inside a plan (pin → plan, note → pin) are not covered by the middleware and must be checked in the use case for every new nested resource.

---

<details>
<summary>日本語</summary>

# ADR-0012: 認証と認可は Presentation 層のミドルウェアで守る

- Status: Accepted
- Type: technical
- Date: 2026-11-29
- Issue: #526

## Context（背景）

ADR-0003 で、誰が何をできるかを決めた。ログインなしで使えるルート、セッションが要るルート、本人だけが使えるルート、プランのメンバーだけが使えるルートがある。#526 より前は、これを守る仕組みがなかった。ハンドラーごとに確認を書くと、同じコードを何十回も繰り返すことになり、確認の書き忘れもレビューで見落としやすい。

## Decision（決定）

アクセスは `backend/internal/middleware` のミドルウェアで守り、`router.go` でルートごとにかける。ミドルウェアはどれも普通の `func(http.Handler) http.Handler` なので、chi の `Use`、`With`、`Group` と組み合わせられる。

- **`Authenticate(resolver)`** は `session_token` の cookie を読み、user の usecase を通してユーザーに結び付け、そのユーザーの ID をリクエストのコンテキストに入れる。セッションがない、知らない、期限切れのときは `401` を返す。
- **`RequireSelf("id")`** は、URL の `{id}` が認証されたユーザー本人のときだけ通す（ほかは `403`）。
- **`RequirePlanMember(checker, resolver)`** は、認証されたユーザーが対象のプランのメンバーのときだけ通す（ほかは `403`）。プランの見つけ方は resolver が決める。`PlanIDFromURLParam("plan_id")` か、`/plans/{share_token}/publish` のための共有トークンの resolver を使う。
- `router.go` では、ルートをアクセスの段階ごと（ログインなし → ログイン済み → 本人だけ／プランのメンバーだけ）にまとめる。そうすれば、決まりを 1 か所で読める。
- ハンドラーは `middleware.UserIDFromContext` で今のユーザーを読む。
- **データのつながりに頼る確認は usecase に残す。** メモのリクエストは、URL のプランに属するピンを指していなければならない。そうしないと、プラン A のメンバーが `/plans/{A}/pins/{B のピン}/notes` を通してプラン B のメモに触れてしまう。note の usecase でこれを確かめ、`404` を返す。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| ハンドラーの中でそれぞれ確認する | どのハンドラーでも同じ検索を繰り返す。確認が抜けていても、ルーターを見ても分からない。 |
| 認可を usecase に置く | usecase がセッションや HTTP の考え方を知る必要が出る。メンバーかどうかはリクエストの前提であり、業務の操作の一部ではない。 |
| ポリシーエンジン（Casbin、OPA） | 3 つの単純な決まりのために、ポリシーの言語とその実行環境を入れるほどではない。 |

## Consequences（影響）

- どのルートのアクセスの段階も `router.go` で見える。ルートを正しいグループに足せば、それだけで守られる。
- メンバーかどうかは、ハンドラーが動く前に、リクエストごとに 1 回のクエリで確かめる。
- ミドルウェアは、ルーターを通してだけテストする（Presentation のテストは結合テスト。ADR-0014）。ログインなしのルート、`401`、`403`、プランをまたぐメモの場合も確かめる。
- プランの中のつながり（ピン → プラン、メモ → ピン）に頼る決まりは、ミドルウェアでは守れない。入れ子のリソースを新しく足すたびに、usecase で確かめる必要がある。

</details>
