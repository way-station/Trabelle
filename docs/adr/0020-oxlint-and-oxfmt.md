# ADR-0020: Lint with oxlint and format with oxfmt

- Status: Accepted
- Type: technical
- Date: 2026-06-14
- Issue: #103

## Context

The frontend needs a linter and a formatter that run on every commit (ADR-0006) without slowing it down. ESLint (through `eslint-config-next`) was installed by the Next.js template alongside oxlint, so two linters with different rules existed, and a hook comment still referred to Prettier although oxfmt was running. It was unclear which tool was authoritative (#530).

## Decision

We will use **oxlint** as the only linter and **oxfmt** as the only formatter for the frontend.

- oxlint runs with the `react`, `react-hooks`, `typescript` and `nextjs` plugins (`.oxlintrc.json`); `no-unused-vars` is an error and `no-console` a warning.
- oxfmt formats `src/` (`.oxfmtrc.json`).
- `npm run lint` runs oxlint, `npm run format` / `format:check` run oxfmt.
- Both run in the lefthook pre-commit hook and in CI, together with `tsc --noEmit` for type checking.
- ESLint, `eslint-config-next` and Prettier are not used.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| ESLint + Prettier | The established choice, but much slower in a pre-commit hook, and running it next to oxlint duplicated the rules. |
| Biome | A comparable fast toolchain; oxlint and oxfmt were already set up and cover our needs. |
| Keep both oxlint and ESLint | Two sources of truth for the same rules. |

## Consequences

- Lint and format checks finish in well under a second, so the pre-commit hook stays fast.
- Some ESLint plugins and rules have no oxlint equivalent yet; we accept the smaller rule set.
- Existing `// eslint-disable-next-line` comments keep working, because oxlint honours them.
- Layer import directions (ADR-0016) are not enforced by a lint rule yet; that would be a follow-up.

---

<details>
<summary>日本語</summary>

# ADR-0020: lint は oxlint、整形は oxfmt を使う

- Status: Accepted
- Type: technical
- Date: 2026-06-14
- Issue: #103

## Context（背景）

frontend には、コミットのたびに動き（ADR-0006）、それでいてコミットを遅くしない lint と整形の道具が要る。Next.js のひな形で ESLint（`eslint-config-next` 経由）が oxlint と並んで入っていたので、決まりの違う lint が 2 つあった。フックのコメントには、実際には oxfmt が動いているのに Prettier と書かれたままだった。どちらの道具を正とするのかがはっきりしなかった（#530）。

## Decision（決定）

frontend の lint は **oxlint** だけ、整形は **oxfmt** だけを使う。

- oxlint は `react`、`react-hooks`、`typescript`、`nextjs` のプラグインで動かす（`.oxlintrc.json`）。`no-unused-vars` はエラー、`no-console` は警告にする。
- oxfmt は `src/` を整形する（`.oxfmtrc.json`）。
- `npm run lint` で oxlint を、`npm run format`／`format:check` で oxfmt を動かす。
- どちらも lefthook の pre-commit のフックと CI で動かす。CI では型チェックの `tsc --noEmit` も一緒に動かす。
- ESLint、`eslint-config-next`、Prettier は使わない。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| ESLint + Prettier | 定番だが、pre-commit のフックでははるかに遅い。oxlint と並べて動かすと、同じ決まりが二重になった。 |
| Biome | 同じくらい速い道具だが、oxlint と oxfmt がすでに入っていて、必要なことはまかなえている。 |
| oxlint と ESLint の両方を残す | 同じ決まりに、正が 2 つあることになる。 |

## Consequences（影響）

- lint と整形のチェックは 1 秒もかからず終わるので、pre-commit のフックは速いままである。
- ESLint のプラグインや決まりの中には、まだ oxlint にないものがある。決まりが少なくなることは受け入れる。
- 今ある `// eslint-disable-next-line` のコメントはそのまま効く。oxlint がそれを読むからである。
- 層の import の向き（ADR-0016）は、まだ lint の決まりで強制していない。これは今後の課題である。

</details>
