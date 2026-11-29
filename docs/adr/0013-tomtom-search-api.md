# ADR-0013: Use the TomTom Search API for spot auto-complete, behind a domain interface

- Status: Accepted
- Type: technical
- Date: 2026-08-29
- Issue: #479

## Context

Spot auto-complete is a core MVP feature (ADR-0002): the user types part of a place name and picks a result with its name, address and coordinates. We do not own place data, so an external provider is needed. The first implementation used the Google Places API (#66). It was replaced with the TomTom Search API in #479 because of **pricing**: auto-complete sends many requests, and TomTom's pricing suits that usage better than Google's.

## Decision

We will use the **TomTom Search API** (`/search/2/search`) as the external source of spots.

- The domain defines the port: `spot.Searcher` with `Search(ctx, query) ([]*Spot, error)`.
- `infrastructure/external.TomTomClient` implements it with `net/http` and a 10-second timeout. The endpoint URL can be overridden for tests.
- The API key comes from the `TOMTOM_API_KEY` environment variable; the API refuses to start without it. Local development may use a placeholder key, in which case only locally saved spots are found.
- The search use case asks the local spot catalogue first and calls the Searcher only when nothing matches (ADR-0004).
- The frontend map is also TomTom's (ADR-0021), so one provider account covers both.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Google Places API | The original choice (#66); replaced by TomTom in #479 because of its pricing. |
| OpenStreetMap Nominatim | Its public instance forbids auto-complete style usage; self-hosting is a project of its own. |
| Only our own spot catalogue | Empty at the start, so nothing could be found until someone added it. |

## Consequences

- Changing the provider again means writing one new `Searcher` implementation; the use case and handlers do not change. The Google → TomTom switch already worked this way.
- Search quality, coverage and pricing depend on TomTom's terms and quota.
- The API key is sent as a query parameter to TomTom, so it must never be logged with the request URL.
- Without a real key, search only returns spots already saved locally.

---

<details>
<summary>日本語</summary>

# ADR-0013: スポットの自動補完には TomTom Search API を使い、ドメインのインターフェースの後ろに置く

- Status: Accepted
- Type: technical
- Date: 2026-08-29
- Issue: #479

## Context（背景）

スポットの自動補完は MVP の中心の機能である（ADR-0002）。ユーザーが場所の名前の一部を入力し、名前、住所、座標の付いた結果から選ぶ。場所のデータは自分たちでは持っていないので、外部の提供元が要る。最初は Google Places API で作った（#66）。#479 で、**料金**を理由に TomTom Search API に取り替えた。自動補完はリクエストの数が多く、その使い方には Google より TomTom の料金のほうが合う。

## Decision（決定）

スポットの外部の出どころには **TomTom Search API**（`/search/2/search`）を使う。

- ポートはドメインで決める。`Search(ctx, query) ([]*Spot, error)` を持つ `spot.Searcher` である。
- `infrastructure/external.TomTomClient` が、`net/http` と 10 秒のタイムアウトでそれを実装する。テストのために、エンドポイントの URL を差し替えられる。
- API キーは環境変数 `TOMTOM_API_KEY` から読む。ないと API は起動しない。ローカルの開発では仮のキーでもよく、その場合は手元に保存したスポットしか見つからない。
- 検索の usecase は、まず手元のスポットの一覧を探し、一致するものがないときだけ Searcher を呼ぶ（ADR-0004）。
- frontend の地図も TomTom のものなので（ADR-0021）、提供元のアカウントは 1 つで両方をまかなえる。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| Google Places API | 最初に選んだもの（#66）。料金を理由に、#479 で TomTom に取り替えた。 |
| OpenStreetMap Nominatim | 公開のサーバーでは、自動補完のような使い方が禁じられている。自分で立てるなら、それだけで 1 つの仕事になる。 |
| 自分たちのスポットの一覧だけを使う | 最初は空なので、誰かが足すまで何も見つからない。 |

## Consequences（影響）

- 提供元をもう一度変えるなら、新しい `Searcher` の実装を 1 つ書けばよい。usecase もハンドラーも変わらない。Google から TomTom への切り替えも、この形でうまくいった。
- 検索の質、範囲、料金は、TomTom の条件と枠しだいである。
- API キーはクエリパラメーターとして TomTom に送るので、リクエストの URL と一緒にログに残してはいけない。
- 本物のキーがないと、検索では手元に保存したスポットしか返らない。

</details>
