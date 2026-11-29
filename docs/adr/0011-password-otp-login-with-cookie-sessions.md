# ADR-0011: Log in with password and an emailed code; keep sessions in PostgreSQL behind an HttpOnly cookie

- Status: Accepted
- Type: technical
- Date: 2026-08-09
- Issue: #326

## Context

v2 adds user accounts (ADR-0002) so that plans can belong to people (ADR-0003). The frontend is a browser app calling the API with `fetch`. We need a login that is safe against stolen passwords, and a session that JavaScript cannot read, that we can revoke, and that works with the same cookie in development and production.

## Decision

We will log users in with **two steps**:

1. `POST /api/v1/login` checks the email and password (bcrypt; passwords are at least 8 characters). On success it creates a **6-digit one-time code** (crypto-random, valid for 10 minutes) and sends it through the `EmailSender` port.
2. `POST /api/v1/login/verify` checks the code, deletes it, and creates a **session**.

Sessions:

- **Stored server-side** in the `sessions` table: a 32-byte random token, the user, and an expiry **24 hours** later.
- **Sent to the browser only as a cookie** named `session_token`: `HttpOnly`, `SameSite=Lax`, `Path=/`, and `Secure` everywhere except `APP_ENV=development` (which runs over plain HTTP on localhost). The cookie is used in production too.
- `POST /api/v1/logout` deletes the session and expires the cookie. Deleting a user deletes their sessions.
- **CSRF** is mitigated by `SameSite=Lax` and the CORS origin allowlist (ADR-0010).

Placement: `Session`, `OTP` and `EmailSender` are technical mechanisms of the login use case, not domain concepts, so they live in `usecase/user` with their repository ports; implementations are in Infrastructure (#326, ADR-0008).

For now `EmailSender` only writes the code to the log. In development the code is also returned in the login response so the flow can be tested without email.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| JWT access tokens | Cannot be revoked before they expire without a server-side list, which is a session store anyway; storing them in JavaScript-readable storage invites XSS theft. |
| Password only | A leaked password alone would be enough to take over an account. |
| Social login (Google, LINE) | Adds a dependency on an external identity provider and its review process; can be added later as another login method. |
| Magic link only (no password) | Every login would depend on email delivery, which is not built yet. |

## Consequences

- A session can be revoked instantly (logout, account deletion) because the server owns it.
- Every authenticated request reads the `sessions` table; this is one indexed lookup.
- The frontend and API must be on the same site for a `SameSite=Lax` cookie to be sent with `fetch`, and production must be served over HTTPS for the `Secure` cookie.
- Users cannot log in outside development until a real `EmailSender` (an email provider) is implemented.
- There is no rate limiting on login or code verification yet, so a 6-digit code could be brute-forced within its 10 minutes. This needs its own decision before launch.
- There is no CSRF token or `Origin` check beyond SameSite and CORS.

---

<details>
<summary>日本語</summary>

# ADR-0011: パスワードとメールで届くコードでログインし、セッションは PostgreSQL に置いて HttpOnly の cookie で持つ

- Status: Accepted
- Type: technical
- Date: 2026-08-09
- Issue: #326

## Context（背景）

v2 では、プランを人のものにするために（ADR-0003）、ユーザーのアカウントを入れる（ADR-0002）。frontend はブラウザのアプリで、`fetch` で API を呼ぶ。パスワードが盗まれても安全なログインと、JavaScript からは読めず、取り消すことができ、開発でも本番でも同じ cookie で動くセッションが必要である。

## Decision（決定）

ユーザーは **2 段階**でログインする。

1. `POST /api/v1/login` で、メールアドレスとパスワードを確かめる（bcrypt。パスワードは 8 文字以上）。合っていれば **6 桁のワンタイムコード**（暗号用の乱数、10 分有効）を作り、`EmailSender` のポートで送る。
2. `POST /api/v1/login/verify` で、コードを確かめて消し、**セッション**を作る。

セッション：

- **サーバー側**の `sessions` テーブルに置く。32 バイトの乱数のトークン、ユーザー、**24 時間後**の期限を持つ。
- **ブラウザには cookie だけで渡す。** 名前は `session_token` で、`HttpOnly`、`SameSite=Lax`、`Path=/` にする。`APP_ENV=development`（localhost の素の HTTP で動く）以外では `Secure` も付ける。本番でも cookie を使う。
- `POST /api/v1/logout` でセッションを消し、cookie を期限切れにする。ユーザーを消すと、そのセッションも消える。
- **CSRF** は、`SameSite=Lax` と CORS のオリジンの許可リスト（ADR-0010）で防ぐ。

置き場所：`Session`、`OTP`、`EmailSender` は、ログインの usecase の技術的な仕組みで、ドメインの概念ではない。そのため、リポジトリのポートと一緒に `usecase/user` に置き、実装は Infrastructure に置く（#326、ADR-0008）。

今のところ `EmailSender` は、コードをログに書くだけである。開発のときは、メールなしで流れを試せるように、ログインのレスポンスにもコードを入れる。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| JWT のアクセストークン | サーバー側にリストを持たないと、期限が来る前に取り消せない。そのリストは結局セッションの置き場所である。JavaScript から読める場所に置くと、XSS で盗まれやすい。 |
| パスワードだけ | パスワードが漏れただけで、アカウントを乗っ取られる。 |
| ソーシャルログイン（Google、LINE） | 外部の ID の提供元と、その審査に頼ることになる。後から別のログイン方法として足せる。 |
| マジックリンクだけ（パスワードなし） | 毎回のログインがメールの配信に頼ることになるが、それはまだ作っていない。 |

## Consequences（影響）

- セッションはサーバーが持っているので、すぐに取り消せる（ログアウト、アカウントの削除）。
- 認証の要るリクエストのたびに `sessions` テーブルを読む。インデックスの効いた 1 回の検索である。
- `SameSite=Lax` の cookie を `fetch` で送るには、frontend と API が同じサイトにある必要がある。`Secure` の cookie のため、本番は HTTPS で出す必要がある。
- 本物の `EmailSender`（メールの配信サービス）を作るまで、開発以外ではログインできない。
- ログインとコードの確認には、まだ回数の制限がない。そのため、6 桁のコードは 10 分の間に総当たりされうる。公開する前に、これについて別に判断が要る。
- SameSite と CORS のほかに、CSRF トークンや `Origin` の確認はない。

</details>
