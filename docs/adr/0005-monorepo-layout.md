# ADR-0005: One repository for backend, frontend, infra and docs

- Status: Accepted
- Type: technical
- Date: 2026-06-08
- Issue: #80

## Context

Trabelle started as a Go API living directly under `src/`. When the Next.js frontend was added, the two apps needed a home. They are developed by the same small team, change together (most features touch an endpoint and the screen that calls it, see ADR-0006), and are run together locally.

## Decision

We will keep everything in one repository with this layout:

```
Trabelle/
├── backend/    # Go API (go.mod, migrations/, swagger/)
├── frontend/   # Next.js app (package.json)
├── infra/      # docker-compose.yml, Dockerfiles, .env.example
└── docs/       # ADRs
```

- Each app owns its own toolchain and versions: the Go version and modules are pinned in `backend/go.mod`, the Node packages in `frontend/package-lock.json`. The root `package.json` only holds repository-wide commit tooling (lefthook, commitlint).
- Local development runs through `infra/docker-compose.yml`: PostgreSQL 16, the API (host port 8180), the frontend dev server (host port 3001), nginx in front of the API, swagger-ui (8090) and a golangci-lint container.
- Configuration comes from `infra/.env` (template: `infra/.env.example`).

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Separate repositories for backend and frontend | A feature would need two PRs kept in sync, and API changes could land without the frontend that uses them. |
| Shared toolchain at the root (one workspace manager for both) | Go and Node have unrelated tooling; a shared layer adds configuration without removing any. |

## Consequences

- One PR can change an endpoint, its OpenAPI entry and the screen that calls it.
- CI must decide which jobs to run; today every workflow runs on every PR.
- Paths in Dockerfiles and CI are relative to the repository root, so moving a directory means updating `infra/` and `.github/` too.
- The two apps can still be built and deployed separately, each from its own Dockerfile.

---

<details>
<summary>日本語</summary>

# ADR-0005: backend、frontend、infra、docs を 1 つのリポジトリに置く

- Status: Accepted
- Type: technical
- Date: 2026-06-08
- Issue: #80

## Context（背景）

Trabelle は、`src/` 直下に置いた Go の API から始まった。Next.js の frontend を加えるにあたり、2 つのアプリの置き場所を決める必要があった。どちらも同じ少人数のチームが作り、一緒に変わり（ほとんどの機能は、エンドポイントとそれを呼ぶ画面の両方に手を入れる。ADR-0006 を参照）、ローカルでも一緒に動かす。

## Decision（決定）

すべてを 1 つのリポジトリに、次の構成で置く。

```
Trabelle/
├── backend/    # Go の API（go.mod、migrations/、swagger/）
├── frontend/   # Next.js のアプリ（package.json）
├── infra/      # docker-compose.yml、Dockerfile、.env.example
└── docs/       # ADR
```

- 道具とその版は、アプリごとに自分で持つ。Go の版とモジュールは `backend/go.mod` に、Node のパッケージは `frontend/package-lock.json` に固定する。ルートの `package.json` には、リポジトリ全体で使うコミット用の道具（lefthook、commitlint）だけを置く。
- ローカルの開発は `infra/docker-compose.yml` で動かす。PostgreSQL 16、API（ホストのポート 8180）、frontend の開発サーバー（3001）、API の前段の nginx、swagger-ui（8090）、golangci-lint のコンテナが入っている。
- 設定は `infra/.env` から読む（ひな形は `infra/.env.example`）。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| backend と frontend でリポジトリを分ける | 1 つの機能に 2 つの PR が要り、足並みをそろえる必要がある。API の変更が、それを使う frontend より先に入ってしまうこともある。 |
| 道具をルートで共有する（両方を 1 つのワークスペース管理ツールで扱う） | Go と Node の道具は関係がない。共通の層を作っても設定が増えるだけで、減るものがない。 |

## Consequences（影響）

- 1 つの PR で、エンドポイント、その OpenAPI の記述、それを呼ぶ画面をまとめて変えられる。
- CI はどのジョブを動かすかを決める必要がある。今はどの PR でもすべての workflow が動く。
- Dockerfile と CI のパスはリポジトリのルートからの相対パスなので、ディレクトリを動かすと `infra/` と `.github/` も直す必要がある。
- 2 つのアプリは、それぞれの Dockerfile から別々にビルドしてデプロイすることもできる。

</details>
