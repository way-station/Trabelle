# ADR-0009: PostgreSQL through database/sql with hand-written SQL and a built-in migration runner

- Status: Accepted
- Type: technical
- Date: 2026-05-14
- Issue: #15

## Context

The data is relational: plans have pins, pins have notes, plans have members, users have sessions. We need foreign keys, uniqueness and transactions. The team wants to see exactly what SQL runs, and the schema has to be created automatically in local development, in CI (a fresh database on every run) and in tests.

## Decision

We will store all data in **PostgreSQL 16**.

- **Access:** `database/sql` with the `lib/pq` driver. Repositories in `infrastructure/persistence` hold **hand-written SQL** and scan rows into domain structs. No ORM, no query builder.
- **Keys and timestamps:** UUID primary keys (`gen_random_uuid()`), `created_at`/`updated_at` set by the database.
- **Errors:** repositories translate PostgreSQL error codes into domain errors (foreign-key violation `23503` → `ErrNotFound`, unique violation `23505` → e.g. `ErrEmailTaken`, `ErrAlreadyMember`).
- **Transactions** are used where one operation writes several tables, e.g. creating a plan together with its creator's membership.
- **Migrations:** plain SQL files in `backend/migrations/`, named `NNN_description.up.sql` with a matching `.down.sql`. A small runner in `internal/db` applies pending `up` files **at API startup**, in order, each in its own transaction, and records them in `schema_migrations`. A PostgreSQL advisory lock makes concurrent runners (several replicas, parallel test packages) wait for each other. Version numbers are unique; a test enforces that every `up` has a `down` and that up → down → up works.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| An ORM (GORM, ent) | Hides the SQL and the queries it produces; our queries are simple enough to write directly. |
| sqlc (generate Go from SQL) | Would remove the scanning boilerplate, but adds a code-generation step; a candidate if repositories grow. |
| golang-migrate | A full tool for a need the ~100-line runner already covers; it would mainly add a CLI for `down`. |
| pgx instead of `lib/pq` | `lib/pq` was already in place and works with `database/sql`; switching is possible later behind the repositories. |

## Consequences

- Every query is visible and reviewable in the repository code.
- Scanning code is repetitive, and a column added to a table must be added to every matching `SELECT` and `Scan` by hand.
- The schema is always up to date when the API starts, with no separate migration step to forget.
- There is no command to run `down` migrations; they are applied by hand (or by the test) when needed.
- `lib/pq` is in maintenance mode upstream; moving to pgx would touch only the persistence package and `internal/db`.

---

<details>
<summary>日本語</summary>

# ADR-0009: PostgreSQL を database/sql と手書きの SQL で使い、マイグレーションは自前の仕組みで流す

- Status: Accepted
- Type: technical
- Date: 2026-05-14
- Issue: #15

## Context（背景）

データは関係を持つ。プランにはピンがあり、ピンにはメモがあり、プランにはメンバーがいて、ユーザーにはセッションがある。外部キー、一意性、トランザクションが要る。チームは、実際にどんな SQL が流れるかを正確に見たい。また、スキーマは、ローカルの開発でも、CI（毎回まっさらなデータベース）でも、テストでも、自動で作られる必要がある。

## Decision（決定）

データはすべて **PostgreSQL 16** に置く。

- **アクセス：** `database/sql` とドライバの `lib/pq` を使う。`infrastructure/persistence` のリポジトリに **SQL を手で書き**、行をドメインの構造体に読み込む。ORM もクエリビルダーも使わない。
- **キーと時刻：** 主キーは UUID（`gen_random_uuid()`）、`created_at`／`updated_at` はデータベースが入れる。
- **エラー：** リポジトリは PostgreSQL のエラーコードをドメインのエラーに直す（外部キー違反 `23503` → `ErrNotFound`、一意制約違反 `23505` → `ErrEmailTaken` や `ErrAlreadyMember` など）。
- **トランザクション**は、1 つの操作で複数のテーブルに書くときに使う。たとえば、プランと作った人のメンバー登録を一緒に作るときである。
- **マイグレーション：** `backend/migrations/` に素の SQL ファイルとして置く。名前は `NNN_description.up.sql` で、対になる `.down.sql` も置く。`internal/db` の小さな仕組みが、**API の起動時に**まだ流していない `up` を順番に、1 つずつ別のトランザクションで流し、`schema_migrations` に記録する。PostgreSQL の advisory lock を使い、同時に動くもの（複数のレプリカ、並行に動くテストのパッケージ）がお互いを待つようにする。番号は重ならない。すべての `up` に `down` があること、up → down → up が通ることをテストで確かめる。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| ORM（GORM、ent） | SQL と、それが作るクエリが見えなくなる。今のクエリは、直接書けるくらい単純である。 |
| sqlc（SQL から Go のコードを作る） | 読み込みの決まりきったコードは消えるが、コード生成の手順が増える。リポジトリが大きくなったら候補になる。 |
| golang-migrate | 100 行ほどの仕組みで足りている用途に、大きな道具を入れることになる。増えるのは主に `down` を流す CLI だけである。 |
| `lib/pq` ではなく pgx | `lib/pq` がすでに入っていて、`database/sql` と一緒に動く。リポジトリの裏側なので、後から乗り換えられる。 |

## Consequences（影響）

- どのクエリもリポジトリのコードの中に見えていて、レビューできる。
- 読み込みのコードは繰り返しが多い。テーブルに列を足したら、対応する `SELECT` と `Scan` のすべてに手で足す必要がある。
- API が起動したとき、スキーマはいつも最新になっている。マイグレーションを流し忘れることがない。
- `down` を流すコマンドはない。必要なときは手で（あるいはテストで）流す。
- `lib/pq` は上流で保守だけの状態になっている。pgx に移っても、変わるのは persistence のパッケージと `internal/db` だけである。

</details>
