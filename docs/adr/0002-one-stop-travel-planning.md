# ADR-0002: Build a one-stop travel planner around a single map

- Status: Accepted
- Type: business
- Date: 2026-05-14
- Issue: #54

## Context

Planning a trip today means jumping between tools: a map app for places, a notes app for to-dos, and a messaging app to share the plan. Three kinds of travellers feel this most:

- **The Planner** finds typing spot names tedious, wants auto-complete, and would like to reuse spots other people have already added.
- **The Minimalist** uses chat-app notes and a map app, wants to avoid complicated apps full of features they never use, and needs the pre-travel logistics (entry applications, required cards) in one place.
- **The Researcher** collects places from Instagram and the web, saves notes, and drops pins on a map. Switching between the map and the notes is annoying, and sharing through a messaging app is inconvenient because nobody is told when the plan changes.

## Decision

We will build Trabelle, a web application where a trip's spots, notes and pre-travel information live together on one map.

A user can:

- **Create a plan** for a trip and see it as a map with pins.
- **Search for spots with auto-complete** (TomTom Search API, ADR-0013) and drop them as pins.
- **Categorise pins with colours** (restaurant, hotel, sightseeing, transport, other).
- **Attach notes to each pin.**
- **Share a plan by URL** (a per-plan share token).
- **Sign up and log in** with email, password and a one-time code (ADR-0011).
- **Read country-specific pre-travel guides** (entry cards, SIM recommendations, packing tips; e.g. Thailand, Taiwan, South Korea, Australia, Canada).
- **Reuse spots other users have already added** (ADR-0004).
- **Edit a plan together** with other members, and publish it (ADR-0003).
- **List their own plans.**

We will ship in stages:

| Stage | Scope | State |
| --- | --- | --- |
| MVP | Spot auto-complete, categorised pins, notes on spots, URL sharing | Done |
| v2 | Accounts, country guides, spot reuse, collaborative editing | Done |
| v3 | Real-time update notifications, real-time collaborative editing | Not started |

We will keep the app simple. **Out of scope:** photo uploads and social-media-style posting.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Keep using a map app + notes + messaging | This is the problem itself: constant switching, and no update notifications when sharing. |
| A full-featured itinerary app (bookings, budgets, social feed) | The Minimalist explicitly wants to avoid feature-heavy apps. |
| A native mobile app first | A web app reaches every device with one codebase and can be shared by URL. |

## Consequences

- Every feature is judged by whether it keeps the plan on one map; features that do not (photos, posts) are rejected by default.
- The map is the centre of the UI, so the map provider is a key dependency (ADR-0021).
- Sharing works, but people who share a plan are not notified when it changes until v3.
- Country guides are curated data seeded by us, so their coverage and freshness depend on maintenance.

---

<details>
<summary>日本語</summary>

# ADR-0002: 1 枚の地図を中心にした、ひとまとめの旅行計画アプリを作る

- Status: Accepted
- Type: business
- Date: 2026-05-14
- Issue: #54

## Context（背景）

今の旅行の計画では、道具をいくつも行き来することになる。場所は地図アプリ、やることはメモアプリ、共有はメッセージアプリである。とくに困っているのは、次の 3 種類の旅行者である。

- **The Planner**：観光地の名前を入力するのが面倒で、自動補完がほしい。ほかの人がすでに登録した場所も使い回したい。
- **The Minimalist**：チャットアプリのメモと地図アプリを使っている。使わない機能ばかりの複雑なアプリは避けたい。出発前の手続き（入国の申請、必要なカード）を 1 か所にまとめたい。
- **The Researcher**：Instagram やウェブで調べ、メモを残し、地図にピンを立てる。地図とメモを行き来するのが面倒で、メッセージアプリでの共有は計画が変わっても誰にも知らされないので不便である。

## Decision（決定）

旅行のスポット、メモ、出発前の情報を 1 枚の地図にまとめて扱えるウェブアプリ、Trabelle を作る。

ユーザーができること：

- 旅行ごとに**プランを作り**、ピンの立った地図として見る。
- **自動補完でスポットを検索し**（TomTom Search API、ADR-0013）、ピンとして立てる。
- **ピンを色で分類する**（レストラン、ホテル、観光、交通、その他）。
- **ピンごとにメモを付ける。**
- **URL でプランを共有する**（プランごとの共有トークンを使う）。
- メール、パスワード、ワンタイムコードで**登録・ログインする**（ADR-0011）。
- **国別の出発前ガイドを読む**（入国カード、おすすめの SIM、持ち物のヒント。例：タイ、台湾、韓国、オーストラリア、カナダ）。
- **ほかのユーザーが追加したスポットを使い回す**（ADR-0004）。
- ほかのメンバーと**一緒にプランを編集し**、公開する（ADR-0003）。
- **自分のプランを一覧で見る。**

段階を分けて出す。

| 段階 | 範囲 | 状態 |
| --- | --- | --- |
| MVP | スポットの自動補完、色分けしたピン、スポットごとのメモ、URL での共有 | 完了 |
| v2 | アカウント、国別ガイド、スポットの使い回し、共同編集 | 完了 |
| v3 | 更新のリアルタイム通知、リアルタイムの共同編集 | 未着手 |

アプリはシンプルに保つ。写真のアップロードと、SNS のような投稿機能は**作らない**。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| 地図アプリ、メモ、メッセージアプリを使い続ける | それ自体が解きたい問題である。行き来が絶えず、共有しても更新が知らされない。 |
| 何でもできる旅程アプリ（予約、予算、SNS のフィード） | The Minimalist は、機能の多いアプリを避けたいとはっきり言っている。 |
| まずネイティブのモバイルアプリを作る | ウェブアプリなら 1 つのコードでどの端末にも届き、URL で共有もできる。 |

## Consequences（影響）

- どの機能も、プランを 1 枚の地図にまとめられるかで判断する。そうでない機能（写真、投稿）は、原則として入れない。
- 地図が UI の中心なので、地図の提供元が重要な依存先になる（ADR-0021）。
- 共有はできるが、v3 までは、プランが変わっても共有した相手には知らされない。
- 国別ガイドは私たちが用意して投入するデータなので、どの国をどれだけ新しく保てるかは保守しだいである。

</details>
