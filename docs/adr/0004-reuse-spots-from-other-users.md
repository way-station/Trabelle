# ADR-0004: Reuse spots other users have already added

- Status: Accepted
- Type: business
- Date: 2026-08-02
- Issue: #276

## Context

The Planner persona (ADR-0002) wants to reuse spot information other users have already registered instead of searching for it again. At the same time, every spot search that goes to the external search API costs a call against a paid quota.

## Decision

We will keep a shared catalogue of spots built from what users add.

- When a pin is created from a search result (it carries a `place_id` and `address`), we save that spot in the `spots` table, keyed by `place_id`. Saving is best-effort: if it fails, the pin is still created.
- A spot search looks in this catalogue first. **Only when nothing matches locally** do we call the external search API (ADR-0013).
- A saved spot remembers the plan that first added it and whether that plan was public at the time. That plan is never exposed unless it is public, so the catalogue cannot be used to discover private plans.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Always call the external API | Costs a call on every keystroke search and ignores what other users already found. |
| Merge local and external results on every search | Still calls the external API every time; ranking two sources adds complexity. |
| Copy pins between plans | Pins belong to a plan and carry plan-specific data (category, colour, notes); only the place itself is shared. |

## Consequences

- Popular places are answered from our own database: faster, and with fewer external API calls.
- If any local spot matches, the external API is skipped, so a better or newer external result can be hidden by an older local one.
- The catalogue only contains places someone has pinned, and saved spots are never refreshed from the provider.
- Spot data is shared across all users, so only place information (name, address, coordinates) is stored there, never notes or plan details.

---

<details>
<summary>日本語</summary>

# ADR-0004: ほかのユーザーが追加したスポットを使い回す

- Status: Accepted
- Type: business
- Date: 2026-08-02
- Issue: #276

## Context（背景）

The Planner（ADR-0002）は、ほかのユーザーがすでに登録したスポットの情報を、検索し直さずに使い回したい。一方で、外部の検索 API に送るスポット検索は、1 回ごとに有料の枠を使う。

## Decision（決定）

ユーザーが追加したものから、共有のスポット一覧を作る。

- 検索結果からピンを作ったとき（`place_id` と `address` が付いている）、そのスポットを `place_id` をキーにして `spots` テーブルに保存する。保存はできればよい扱いにし、失敗してもピンは作る。
- スポットの検索は、まずこの一覧を探す。**手元に一致するものがないときだけ**、外部の検索 API を呼ぶ（ADR-0013）。
- 保存したスポットには、最初に追加したプランと、そのときそのプランが公開されていたかを記録する。公開されていないプランは決して外に出さない。そうすれば、この一覧から非公開のプランを見つけられることはない。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| いつも外部の API を呼ぶ | 入力のたびの検索で API を呼ぶことになり、ほかのユーザーが見つけたものも活かせない。 |
| 毎回、手元と外部の結果を混ぜる | 結局毎回外部の API を呼ぶ。2 つの出どころの並べ方も複雑になる。 |
| プランの間でピンをコピーする | ピンはプランのもので、プランごとの情報（分類、色、メモ）を持つ。共有するのは場所そのものだけにする。 |

## Consequences（影響）

- よく使われる場所は自分たちのデータベースから答えられる。速くなり、外部の API を呼ぶ回数も減る。
- 手元に 1 件でも一致するスポットがあると外部の API を呼ばないので、外部のよりよい結果や新しい結果が、古い手元の結果に隠れることがある。
- 一覧には誰かがピンを立てた場所しか入らない。保存したスポットを提供元の情報で更新することもない。
- スポットのデータは全ユーザーで共有するので、ここには場所の情報（名前、住所、座標）だけを置き、メモやプランの中身は置かない。

</details>
