# ADR-0006: Issue-driven workflow, layer-by-layer branches and automated quality gates

- Status: Accepted
- Type: technical
- Date: 2026-05-24
- Issue: #27

## Context

Features in Trabelle cross several layers on both sides (ADR-0008, ADR-0016). Large PRs that touch every layer at once are hard to review, and it is hard to tell later which commit introduced what. Part of the work is done by AI agents, so the process has to be explicit enough to follow mechanically, and risky actions (pushing, merging to `main`) must stay under human control.

## Decision

We will work in a fixed loop, documented in `CLAUDE.md`:

1. Open a **parent issue** for the feature or fix, then **sub-issues** for each granular task.
2. Cut a **parent branch per feature/domain** from `main` (e.g. `feat/plan-collaboration`).
3. For each sub-issue, cut a **sub-branch from that same parent branch**, open a PR into the parent branch, review it and merge it. The next sub-branch is cut from the updated parent.
   - Backend sub-branches follow the layers: Domain → Infrastructure → Application → Presentation.
   - Frontend sub-branches follow the layers: types → hooks → mapper → container → UI, with container and UI scoped per screen.
4. When every sub-issue is merged, open one PR from the parent branch to `main`.

And we will enforce quality automatically:

- **Commits** are granular (one logical change each) and follow Conventional Commits, checked by commitlint.
- **Pre-commit hooks** (lefthook) run oxlint and oxfmt on the frontend and golangci-lint on the backend.
- **CI** (GitHub Actions) runs golangci-lint, `go test -race` against a PostgreSQL service, and the frontend lint, format check, type check and Jest tests. Coverage from both apps is uploaded to Codecov (free plan). A labeler tags PRs from their branch name and changed files.
- **Nothing is pushed without an explicit instruction**, and PR titles and descriptions are written in English.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| One PR per feature straight into `main` | Reviews become large, and a half-finished feature can reach `main`. |
| Trunk-based development with feature flags | Adds flag management that a small team with no production traffic does not need yet. |
| Rely on reviewers instead of hooks and CI | Formatting, lint and failing tests are cheaper to catch by machine. |

## Consequences

- Each PR is small and contains one layer or one screen, so it is easy to review and revert.
- History reads like the architecture: a feature appears as Domain, Infrastructure, Application and Presentation commits.
- The process has more steps: many issues, branches and PRs per feature. Branches cut from the wrong parent must be fixed before work continues.
- Pre-commit hooks lint the working tree, not only the staged files, so every commit must leave the tree buildable.
- Codecov uploads need the `CODECOV_TOKEN` repository secret; without it CI still passes but no coverage is reported.

---

<details>
<summary>日本語</summary>

# ADR-0006: Issue 駆動の進め方、層ごとのブランチ、自動の品質チェック

- Status: Accepted
- Type: technical
- Date: 2026-05-24
- Issue: #27

## Context（背景）

Trabelle の機能は、backend でも frontend でも複数の層にまたがる（ADR-0008、ADR-0016）。すべての層を一度に変える大きな PR はレビューしにくく、どのコミットで何が入ったのかも後から分かりにくい。作業の一部は AI エージェントが行うので、手順は機械的に従えるほどはっきりしている必要がある。また、危険な操作（push や `main` への merge）は人が管理し続ける必要がある。

## Decision（決定）

`CLAUDE.md` に書いた、決まった手順で進める。

1. 機能や修正ごとに**親 Issue** を作り、細かい作業ごとに **sub-issue** を作る。
2. 機能やドメインごとに **親ブランチ**を `main` から切る（例: `feat/plan-collaboration`）。
3. sub-issue ごとに、**同じ親ブランチから sub-branch** を切る。親ブランチに向けて PR を出し、レビューして merge する。次の sub-branch は、更新された親ブランチから切る。
   - backend の sub-branch は層の順に切る。Domain → Infrastructure → Application → Presentation。
   - frontend の sub-branch も層の順に切る。types → hooks → mapper → container → UI。container と UI は画面ごとに分ける。
4. すべての sub-issue が merge されたら、親ブランチから `main` に PR を 1 つ出す。

品質は自動で守る。

- **コミット**は細かく分け（1 つの論理的な変更ごと）、Conventional Commits に従う。commitlint で確かめる。
- **pre-commit のフック**（lefthook）で、frontend には oxlint と oxfmt を、backend には golangci-lint をかける。
- **CI**（GitHub Actions）では、golangci-lint、PostgreSQL のサービスを使った `go test -race`、frontend の lint・フォーマットチェック・型チェック・Jest を動かす。両方のアプリのカバレッジを Codecov（無料プラン）に送る。PR にはブランチ名と変更ファイルからラベルを自動で付ける。
- **明確な指示がない限り push しない**。PR のタイトルと説明は英語で書く。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| 機能ごとに 1 つの PR を `main` に直接出す | レビューが大きくなり、作りかけの機能が `main` に入ることがある。 |
| フィーチャーフラグを使ったトランクベース開発 | フラグの管理が増える。本番のトラフィックがない少人数のチームには、まだ必要ない。 |
| フックや CI を使わず、レビューする人に任せる | フォーマット、lint、テストの失敗は、機械で見つけるほうが安い。 |

## Consequences（影響）

- 各 PR は小さく、1 つの層か 1 つの画面だけを含むので、レビューも差し戻しもしやすい。
- 履歴がアーキテクチャのとおりに並ぶ。1 つの機能が、Domain、Infrastructure、Application、Presentation のコミットとして現れる。
- 手順が増える。1 つの機能に Issue、ブランチ、PR がたくさん要る。間違った親から切ったブランチは、作業を続ける前に直す必要がある。
- pre-commit のフックは、ステージしたファイルだけでなく作業ツリー全体を lint する。そのため、どのコミットの時点でもビルドが通る状態にしておく必要がある。
- Codecov に送るには、リポジトリの Secret に `CODECOV_TOKEN` が要る。ないと、CI は通るがカバレッジは記録されない。

</details>
