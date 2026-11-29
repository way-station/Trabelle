# ADR-0001: Record decisions as ADRs

- Status: Accepted
- Type: technical
- Date: 2026-11-29
- Issue: #521

## Context

Trabelle has been built issue by issue since May 2026. The reasons behind its design (why Go, why the layers look the way they do, who may edit a plan) live scattered across issue bodies, PR descriptions, code comments and `CLAUDE.md`. Some of them were never written down, and some drifted from the code: the API prefix was applied to only half of the routes, use cases returned a mix of DTOs and entities, and three migrations shared one version number. These were found and fixed in #521.

New contributors, and AI agents working in the repository, need one place to learn what was decided and why. That place must not drift again.

## Decision

We will record every significant decision as an Architecture Decision Record (ADR) in `docs/adr/`.

- One decision per file, named `NNNN-short-title.md` with a four-digit, never-reused number.
- Each ADR uses [`template.md`](template.md): Status, Type (`business` or `technical`), Date, Issue, then Context, Decision, Alternatives considered and Consequences.
- ADRs are written in English, with a Japanese translation in a collapsed `<details>` block at the end.
- An accepted ADR is not rewritten. To change a decision, we add a new ADR and mark the old one `Superseded by ADR-NNNN`. Typo fixes and broken links are the only allowed edits.
- [`README.md`](README.md) lists every ADR with a one-line summary.
- ADRs written retroactively use the date and issue where the decision was first made. Their "Alternatives considered" are reconstructed when the ADR is written, because the options weighed at the time were often not recorded; when a reason is unknown, the ADR says so.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Keep decisions in issues and PRs only | They are hard to find later and describe the change, not the standing rule. |
| A single design document | It is edited in place, so the history of why something changed is lost. |
| Japanese only | Issues, PRs and code are in English. A Japanese translation keeps the records easy to read for the team. |
| English only | The team reads Japanese more comfortably; the translation lowers the cost of reviewing a decision. |

## Consequences

- Anyone can learn the current rules and their reasons from one directory.
- A changed decision leaves a trail: the old ADR stays, linked to the one that replaced it.
- Writing two languages costs more time per ADR, and the two versions can drift. The English text is authoritative.
- A decision is not complete until its ADR is merged, which adds a step to the workflow.

---

<details>
<summary>日本語</summary>

# ADR-0001: 判断を ADR として記録する

- Status: Accepted
- Type: technical
- Date: 2026-11-29
- Issue: #521

## Context（背景）

Trabelle は 2026 年 5 月から Issue 単位で作ってきた。設計の理由（なぜ Go か、なぜ今の層構成か、誰が plan を編集できるか）は、Issue の本文、PR の説明、コードのコメント、`CLAUDE.md` に散らばっている。書かれないままのものもあり、コードとずれたものもあった。API のプレフィックスがルートの半分にしか付いていない、usecase の返り値が DTO とエンティティで混在している、3 つのマイグレーションが同じ番号を使っている、といったずれは #521 で見つけて直した。

新しく加わる人や、リポジトリで作業する AI エージェントには、何が決まっていて、なぜそうしたかを知る場所が 1 つ必要である。その場所は二度とずれてはいけない。

## Decision（決定）

重要な判断はすべて、`docs/adr/` に ADR（Architecture Decision Record）として残す。

- 1 ファイルに 1 つの判断を書く。ファイル名は `NNNN-short-title.md` で、番号は 4 桁、使い回さない。
- 各 ADR は [`template.md`](template.md) に従う。Status、Type（`business` か `technical`）、Date、Issue を書き、その後に Context、Decision、Alternatives considered、Consequences を書く。
- ADR は英語で書き、末尾の折りたたみ（`<details>`）に日本語訳を付ける。
- 採用した ADR は書き換えない。判断を変えるときは新しい ADR を足し、古い ADR を `Superseded by ADR-NNNN` にする。直してよいのは誤字とリンク切れだけである。
- [`README.md`](README.md) にすべての ADR を 1 行の要約付きで並べる。
- あとから書く ADR には、その判断を最初にしたときの日付と Issue を書く。当時どの案を比べたかは記録に残っていないことが多いので、「検討した他の案」は ADR を書く時点で組み立て直す。理由が分からないときは、分からないと書く。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| 判断は Issue と PR にだけ残す | 後から探しにくい。また、書かれているのは変更の内容で、守るべき決まりではない。 |
| 1 つの設計書にまとめる | その場で書き換えるので、なぜ変わったかの履歴が残らない。 |
| 日本語だけで書く | Issue、PR、コードは英語である。日本語訳を付ければチームにも読みやすい。 |
| 英語だけで書く | チームは日本語のほうが読みやすい。訳があれば判断を見直す手間が減る。 |

## Consequences（影響）

- 今の決まりとその理由が 1 つのディレクトリで分かる。
- 判断を変えると跡が残る。古い ADR は残り、置き換えた ADR にリンクされる。
- 2 言語で書くので 1 本あたりの手間が増え、英語と日本語がずれることもある。英語を正とする。
- ADR が merge されるまで判断は完了しないので、作業の手順が 1 つ増える。

</details>
