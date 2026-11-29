# ADR-0014: Backend tests per layer, against a real PostgreSQL

- Status: Accepted
- Type: technical
- Date: 2026-08-01
- Issue: #221

## Context

The backend's correctness lives in three places: business rules in the domain, SQL in the repositories, and the HTTP behaviour (status codes, authorization) at the edge. Mocking the database would test our mocks rather than our SQL, and unit-testing handlers in isolation would miss how middleware and routing fit together. Coverage is tracked on Codecov.

## Decision

We will test each layer the way it can fail:

| Layer | Tests |
| --- | --- |
| Domain | **Unit tests** for value objects and rules, table-driven, with `t.Parallel()`. |
| Infrastructure | **Integration tests against a real PostgreSQL** for every repository, and tests of the TomTom client against an `httptest` server. |
| Application (use cases) | **Not required.** Use cases are thin orchestration, covered through the Presentation tests. Mock-based tests are written where a use case has its own branching (user, spot, country guide). |
| Presentation | **Integration tests only, no unit tests.** Requests go through `router.New` with a real database, and authenticated tests log in through the real register → login → verify flow. |

- Tests connect with `DB_*` environment variables (default: the local docker-compose database) and **skip** if PostgreSQL is unreachable, so `go test ./...` never fails just because the database is down locally.
- Tests create their own data with unique values and clean it up, so packages can run in parallel against one database.
- CI runs `go test -race` with a PostgreSQL 16 service, so integration tests never skip there, and measures coverage with `-coverpkg=./internal/...` so the router tests count towards the handler, middleware and use-case packages. Coverage is uploaded to Codecov.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Mock the database in repository tests | Would not catch wrong SQL, missing columns or constraint behaviour. |
| Unit-test handlers with mocked use cases | Misses routing, middleware and error mapping working together; duplicates what the integration tests already cover. |
| Testcontainers per test package | Slower start-up and a Docker requirement inside the test binary; a shared database with isolated data is enough. |
| Require tests for every use case | Mostly retests the same paths as the Presentation tests. |

## Consequences

- Tests exercise the real SQL and the real HTTP stack, including authentication, so passing tests mean the API behaves as clients see it.
- Running the full suite locally needs the docker-compose database; without it, most tests are skipped silently and only the domain tests run.
- Shared-database tests must not depend on global state (e.g. counting all rows); each test has to scope its assertions to the data it created.
- Use-case logic is only covered indirectly, so a bug that the HTTP tests do not reach can go unnoticed.

---

<details>
<summary>日本語</summary>

# ADR-0014: backend のテストは層ごとに、本物の PostgreSQL を相手に書く

- Status: Accepted
- Type: technical
- Date: 2026-08-01
- Issue: #221

## Context（背景）

backend の正しさは 3 か所にある。ドメインの業務の決まり、リポジトリの SQL、入り口の HTTP の振る舞い（ステータスコード、認可）である。データベースをモックにすると、SQL ではなくモックを試すことになる。ハンドラーを切り離してユニットテストすると、ミドルウェアやルーティングとのかみ合わせを見落とす。カバレッジは Codecov で追う。

## Decision（決定）

層ごとに、その層が壊れうる形でテストする。

| 層 | テスト |
| --- | --- |
| Domain | 値オブジェクトと決まりの**ユニットテスト**。テーブル駆動で、`t.Parallel()` を使う。 |
| Infrastructure | すべてのリポジトリについて、**本物の PostgreSQL を相手にした結合テスト**。TomTom のクライアントは `httptest` のサーバーを相手に試す。 |
| Application（usecase） | **必須ではない。** usecase は薄い組み立てで、Presentation のテストで通る。usecase に固有の分岐があるもの（user、spot、country guide）だけ、モックを使ったテストを書く。 |
| Presentation | **結合テストだけにし、ユニットテストは書かない。** リクエストは本物のデータベースとつないだ `router.New` を通す。認証の要るテストでは、本物の登録 → ログイン → 確認の流れでログインする。 |

- テストは `DB_*` の環境変数で接続する（既定は docker-compose のローカルのデータベース）。PostgreSQL につながらないときは **skip** するので、ローカルでデータベースが止まっているだけで `go test ./...` が失敗することはない。
- テストは、重ならない値で自分のデータを作り、後片付けもする。そうすれば、1 つのデータベースを相手にパッケージを並行に動かせる。
- CI では、PostgreSQL 16 のサービスを使って `go test -race` を動かすので、結合テストが skip されることはない。カバレッジは `-coverpkg=./internal/...` で測り、ルーターのテストが handler、middleware、usecase のパッケージの分として数えられるようにする。カバレッジは Codecov に送る。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| リポジトリのテストでデータベースをモックにする | 間違った SQL、足りない列、制約の振る舞いを見つけられない。 |
| usecase をモックにしてハンドラーをユニットテストする | ルーティング、ミドルウェア、エラーの対応が一緒に動くところを見落とす。結合テストで済んでいることを繰り返すことにもなる。 |
| テストのパッケージごとに Testcontainers を使う | 立ち上がりが遅く、テストのバイナリの中で Docker が要る。データを分けて 1 つのデータベースを共有すれば足りる。 |
| すべての usecase にテストを必須にする | ほとんどは、Presentation のテストと同じ道筋をもう一度試すだけになる。 |

## Consequences（影響）

- テストは、認証も含めて本物の SQL と本物の HTTP の仕組みを動かす。テストが通れば、API はクライアントから見たとおりに振る舞う。
- ローカルですべてのテストを動かすには、docker-compose のデータベースが要る。ないと、ほとんどのテストは何も言わずに skip され、ドメインのテストだけが動く。
- データベースを共有するテストは、全体の状態（たとえば全行の数）に頼ってはいけない。どのテストも、自分が作ったデータの範囲で確かめる必要がある。
- usecase の処理は間接的にしか試されないので、HTTP のテストが通らない道筋のバグは見落とされうる。

</details>
