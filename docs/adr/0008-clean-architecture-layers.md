# ADR-0008: Four layers following Clean Architecture and DDD

- Status: Accepted
- Type: technical
- Date: 2026-05-24
- Issue: #54

## Context

The backend has several domains (plan, pin, note, spot, user, plan member, country guide), each with business rules, persistence and an HTTP surface. Without clear boundaries, business rules end up hidden in SQL or HTTP handlers. For example, email uniqueness was once enforced only by a Postgres error code (#324), and the password policy was bypassed by hashing in the use case.

## Decision

We will split `backend/internal/` into four layers, and dependencies only point inwards:

| Layer | Package | Holds |
| --- | --- | --- |
| Domain | `domain/<name>` | Entities, value objects (`Email`, `Password`, `PlaceID`, `Location`), sentinel errors, and the interfaces it needs from the outside: repositories and `spot.Searcher` |
| Application | `usecase/<name>` | Use cases. They take `Command`/`Input` structs and **always return DTOs, never domain entities**. |
| Infrastructure | `infrastructure/{persistence,external,notification}` | PostgreSQL repositories, the TomTom client, the email sender |
| Presentation | `handler`, `middleware`, `router` | Request/response structs, mapping errors to HTTP status codes, authentication and authorization (ADR-0012), routing |

Rules:

- **Business rules are written in Domain or Application,** not inferred from database errors. Database constraints stay as a safety net against races (#324).
- **Technical mechanisms that are not domain concepts live in Application.** Login sessions, OTP codes, share-token generation and the `EmailSender` port belong to the use cases (#326).
- **Infrastructure translates its errors into domain errors** (e.g. a foreign-key violation on `plan_id` becomes `plan.ErrNotFound`); handlers map those errors to status codes with `errors.Is`.
- **Wiring is explicit:** `router.New` constructs every repository, use case and handler by hand. There is no DI container.
- Each domain gets its own branch per layer (ADR-0006).

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Flat MVC (handlers talking to the database) | Business rules leak into handlers and SQL, as happened with email uniqueness. |
| Return domain entities from use cases | Couples the HTTP layer to the domain model; was the mixed state fixed in #524. |
| A DI framework (wire, fx) | The dependency graph fits in one readable function; generated or reflective wiring would hide it. |
| CQRS (separate read and write models) | Reads and writes are still simple CRUD; two models would double the code without a benefit yet. |

## Consequences

- Each layer can be tested on its own: domain rules with unit tests, repositories against a real database, handlers through the router (ADR-0014).
- Swapping infrastructure (the search provider, the email sender) touches only one package; the TomTom switch did exactly this (ADR-0013).
- More code per feature: an entity, a repository interface and implementation, a use case with its DTO, and a handler with its request/response types.
- Most entities are still plain data structs; behaviour lives in value objects and use cases. We accept this while the rules are simple.

---

<details>
<summary>日本語</summary>

# ADR-0008: Clean Architecture と DDD に沿った 4 層

- Status: Accepted
- Type: technical
- Date: 2026-05-24
- Issue: #54

## Context（背景）

backend にはいくつものドメイン（plan、pin、note、spot、user、plan member、country guide）があり、それぞれに業務の決まり、永続化、HTTP の入り口がある。境界がはっきりしないと、業務の決まりは SQL や HTTP のハンドラーの中に埋もれる。たとえば、メールアドレスの重複禁止が Postgres のエラーコードだけで守られていたことがあり（#324）、usecase の中で直接ハッシュしたせいでパスワードの決まりが素通りされていた。

## Decision（決定）

`backend/internal/` を 4 つの層に分け、依存は内側にだけ向ける。

| 層 | パッケージ | 置くもの |
| --- | --- | --- |
| Domain | `domain/<name>` | エンティティ、値オブジェクト（`Email`、`Password`、`PlaceID`、`Location`）、センチネルエラー、外に求めるインターフェース（リポジトリと `spot.Searcher`） |
| Application | `usecase/<name>` | usecase。`Command`／`Input` の構造体を受け取り、**いつも DTO を返し、ドメインのエンティティは返さない** |
| Infrastructure | `infrastructure/{persistence,external,notification}` | PostgreSQL のリポジトリ、TomTom のクライアント、メールの送信 |
| Presentation | `handler`、`middleware`、`router` | リクエストとレスポンスの構造体、エラーから HTTP ステータスへの対応、認証と認可（ADR-0012）、ルーティング |

決まり：

- **業務の決まりは Domain か Application に書く。** データベースのエラーから推し量らない。データベースの制約は、競合に備えた安全網として残す（#324）。
- **ドメインの概念ではない技術的な仕組みは Application に置く。** ログインのセッション、OTP のコード、共有トークンの生成、`EmailSender` のポートは usecase に属する（#326）。
- **Infrastructure は自分のエラーをドメインのエラーに直す**（例：`plan_id` の外部キー違反は `plan.ErrNotFound` にする）。ハンドラーは `errors.Is` でそれらをステータスコードに対応させる。
- **組み立てははっきり書く：** `router.New` で、すべてのリポジトリ、usecase、ハンドラーを手で作る。DI コンテナは使わない。
- ドメインごとに、層ごとのブランチを切る（ADR-0006）。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| 平らな MVC（ハンドラーが直接データベースを扱う） | メールの重複禁止で起きたように、業務の決まりがハンドラーや SQL に漏れる。 |
| usecase からドメインのエンティティを返す | HTTP の層がドメインのモデルに縛られる。#524 で直した、混在した状態がこれである。 |
| DI のフレームワーク（wire、fx） | 依存の組み立ては 1 つの読みやすい関数に収まる。生成やリフレクションで組み立てると、それが見えなくなる。 |
| CQRS（読み込みと書き込みでモデルを分ける） | 読み書きはまだ単純な CRUD である。モデルを 2 つにすると、得るものがないままコードが倍になる。 |

## Consequences（影響）

- 層ごとにテストできる。ドメインの決まりはユニットテスト、リポジトリは本物のデータベース、ハンドラーはルーター経由でテストする（ADR-0014）。
- Infrastructure（検索の提供元、メールの送信）を取り替えても、変わるのは 1 つのパッケージだけである。TomTom への切り替えがまさにそうだった（ADR-0013）。
- 1 つの機能あたりのコードは増える。エンティティ、リポジトリのインターフェースと実装、usecase とその DTO、ハンドラーとそのリクエスト・レスポンスの型が要る。
- ほとんどのエンティティは、まだただのデータの構造体で、振る舞いは値オブジェクトと usecase にある。決まりが単純なうちは、これを受け入れる。

</details>
