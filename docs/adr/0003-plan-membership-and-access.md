# ADR-0003: Plans are edited by their members; users act only on themselves

- Status: Accepted
- Type: business
- Date: 2026-11-29
- Issue: #526

## Context

In the MVP a plan had no owner. Anyone who knew a plan's `plan_id` or `share_token` could add, change or delete its pins and notes, and anyone could read, update or delete any user through `/user/{id}`. Accounts (v2) and collaborative editing (#295) made this untenable: plans now belong to people, and a plan's members expect that strangers cannot change it.

## Decision

We will control access to plans through membership.

- **Creating a plan requires login.** The creator becomes the plan's first member in the same transaction.
- **Only members of a plan may work on it:** list, add, change and delete its pins and notes; list, add and remove its members; and publish it. Every member has the same rights; there is no separate owner role.
- **Reading a plan through its share link requires login**, but not membership: any logged-in user who has the share token can view the plan.
- **Users act only on themselves:** `GET/PATCH/DELETE /user/{id}` and `GET /user/{id}/plans` are allowed only when `{id}` is the logged-in user.
- **Public without login:** health check, spot search, country guides, registration, login, login verification and logout.

A non-member gets `403` for any plan-scoped request, including for a plan that does not exist, so plan IDs cannot be probed.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Owner and member roles (only the owner manages members and publishes) | More rules and a schema change before anyone has asked for it. It can be added later in a new ADR. |
| Share link readable without login | Rejected by the team: reading a plan needs an account. |
| Any logged-in user may edit any plan | Membership would be meaningless. |
| Keep the token-based MVP behaviour (whoever knows the ID can edit) | Anyone who saw a URL could change or wipe a plan. |

## Consequences

- Plans and accounts are protected; a member of one plan cannot reach another plan's data.
- Every member can remove every other member, including the creator. We accept this until roles are needed.
- Plans created before this decision have no members, so nobody can edit them through the API until a member is added in the database.
- The MVP feature "read-only URL sharing" now needs the reader to have an account.
- The frontend must handle `401` (send the user to log in) and `403`; the screens for this are not designed yet.

---

<details>
<summary>日本語</summary>

# ADR-0003: プランはメンバーが編集し、ユーザーは自分のことだけを操作できる

- Status: Accepted
- Type: business
- Date: 2026-11-29
- Issue: #526

## Context（背景）

MVP では、プランに持ち主がいなかった。プランの `plan_id` か `share_token` を知っていれば、誰でもピンやメモを追加・変更・削除できた。また、`/user/{id}` を使えば、誰でもどのユーザーでも見たり、変えたり、消したりできた。アカウント（v2）と共同編集（#295）が入ったことで、このままではいられなくなった。プランは人のものになり、メンバーは、知らない人にプランを変えられないことを当然と考える。

## Decision（決定）

プランへのアクセスは、メンバーかどうかで決める。

- **プランを作るにはログインが必要である。** 作った人は、同じトランザクションの中でプランの最初のメンバーになる。
- **プランを扱えるのはメンバーだけである。** ピンとメモの一覧・追加・変更・削除、メンバーの一覧・追加・削除、そして公開ができる。メンバーの権限はみな同じで、持ち主という別の役割はない。
- **共有リンクでプランを見るにはログインが必要である。** ただしメンバーである必要はない。共有トークンを持っていれば、ログインしている誰でもプランを見られる。
- **ユーザーは自分のことだけを操作できる。** `GET/PATCH/DELETE /user/{id}` と `GET /user/{id}/plans` は、`{id}` がログインしている本人のときだけ使える。
- **ログインなしで使えるもの：** ヘルスチェック、スポット検索、国別ガイド、登録、ログイン、ログインの確認、ログアウト。

メンバーでない人がプランに対してリクエストすると、`403` を返す。存在しないプランでも同じにして、プランの ID を探られないようにする。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| 持ち主とメンバーの役割を分ける（メンバーの管理と公開は持ち主だけ） | 誰も求めていないうちから、決まりとスキーマの変更が増える。必要になったら新しい ADR で足せる。 |
| 共有リンクはログインなしで見られる | チームとして採用しなかった。プランを見るにはアカウントが要る。 |
| ログインしていれば誰でもどのプランでも編集できる | メンバーという仕組みの意味がなくなる。 |
| MVP のトークン方式のままにする（ID を知っていれば編集できる） | URL を見た人なら誰でも、プランを変えたり消したりできてしまう。 |

## Consequences（影響）

- プランとアカウントが守られる。あるプランのメンバーが、別のプランのデータに触れることはできない。
- どのメンバーも、ほかのメンバー（作った人も含む）を外せる。役割が必要になるまでは、これを受け入れる。
- この判断より前に作られたプランにはメンバーがいない。データベースでメンバーを足すまで、API からは誰も編集できない。
- MVP の「閲覧専用の URL 共有」は、見る人にもアカウントが必要になった。
- frontend では `401`（ログインに誘導する）と `403` を扱う必要がある。そのための画面はまだ設計していない。

</details>
