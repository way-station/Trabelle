# ADR-0021: Put the map behind a MapAdapter interface; use the TomTom Maps SDK

- Status: Accepted
- Type: technical
- Date: 2026-07-04
- Issue: #178

## Context

The map is the centre of the app (ADR-0002). Map SDKs are imperative, browser-only and differ between providers, while the rest of the UI is declarative React. The first plan used Google Maps (#95); we use TomTom instead because of pricing, the same reason the spot search provider moved to TomTom (ADR-0013). Tying components to one SDK would make such a switch touch every screen, and SDK calls inside React render code caused the map to re-fit or re-initialise unexpectedly (#215).

## Decision

We will hide the map SDK behind an interface in `src/lib/map/adapter.ts`:

```ts
interface MapAdapter {
  onMarkerClick?: (id: string) => void;
  initialize(container: HTMLElement, center: LatLng, zoom: number): Promise<void>;
  addMarker(marker: MapMarker): void;
  removeMarker(id: string): void;
  fitToMarkers(markers: MapMarker[]): void;
  destroy(): void;
}
```

- `TomTomMapAdapter` implements it with `@tomtom-international/web-sdk-maps`, loaded with a dynamic `import()` (with its CSS) so the SDK only runs in the browser. Its key comes from `NEXT_PUBLIC_TOMTOM_API_KEY`.
- `MapCanvas` is the only component that talks to the adapter. It initialises the map once per adapter, syncs markers by diffing IDs, and calls `fitToMarkers` **only when the set of markers actually changed** (#215).
- Other components pass plain `MapMarker` data (`id`, `position`, `color`) and receive marker clicks as callbacks.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Google Maps (the first plan, #95) | Its pricing; TomTom costs less for our usage and is also the spot search provider (ADR-0013). |
| A React wrapper library for one provider | Ties every component to that provider's component API; swapping would mean rewriting screens. |
| Leaflet with OpenStreetMap tiles | Free tiles, but a second provider next to TomTom search, and public tile servers have usage limits. |

## Consequences

- Changing the map provider means writing one new adapter class; screens do not change.
- The adapter only exposes what we use today (markers, fit, click). New map features (routes, clustering, popups) must be added to the interface first.
- Map behaviour is not covered by Jest (the SDK needs a real browser); `MapCanvas` logic is checked manually or would need browser tests.
- A TomTom key is needed in the browser, so it is public by nature and must be restricted by domain in the TomTom dashboard.

---

<details>
<summary>日本語</summary>

# ADR-0021: 地図は MapAdapter のインターフェースの後ろに置き、TomTom Maps SDK を使う

- Status: Accepted
- Type: technical
- Date: 2026-07-04
- Issue: #178

## Context（背景）

地図はアプリの中心である（ADR-0002）。地図の SDK は命令的で、ブラウザでしか動かず、提供元ごとに違う。一方、ほかの UI は宣言的な React である。最初は Google Maps を予定していたが（#95）、料金を理由に TomTom を使う。スポット検索の提供元を TomTom に移したのも同じ理由である（ADR-0013）。コンポーネントを 1 つの SDK に縛ると、そうした切り替えのたびにすべての画面に手が入る。また、React の描画のコードの中で SDK を呼んでいたせいで、地図が思いがけず合わせ直されたり、作り直されたりした（#215）。

## Decision（決定）

地図の SDK は、`src/lib/map/adapter.ts` のインターフェースの後ろに隠す。

```ts
interface MapAdapter {
  onMarkerClick?: (id: string) => void;
  initialize(container: HTMLElement, center: LatLng, zoom: number): Promise<void>;
  addMarker(marker: MapMarker): void;
  removeMarker(id: string): void;
  fitToMarkers(markers: MapMarker[]): void;
  destroy(): void;
}
```

- `TomTomMapAdapter` が、`@tomtom-international/web-sdk-maps` でこれを実装する。SDK は（CSS と一緒に）動的な `import()` で読み込み、ブラウザでだけ動かす。キーは `NEXT_PUBLIC_TOMTOM_API_KEY` から読む。
- アダプターと話すのは `MapCanvas` のコンポーネントだけである。アダプターごとに 1 回だけ地図を作り、ID の差分でマーカーをそろえ、**マーカーの組が実際に変わったときだけ** `fitToMarkers` を呼ぶ（#215）。
- ほかのコンポーネントは、ただの `MapMarker` のデータ（`id`、`position`、`color`）を渡し、マーカーのクリックはコールバックで受け取る。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| Google Maps（最初の予定、#95） | 料金。私たちの使い方では TomTom のほうが安く、スポット検索の提供元でもある（ADR-0013）。 |
| 1 つの提供元向けの React のラッパーのライブラリ | すべてのコンポーネントが、その提供元のコンポーネントの API に縛られる。取り替えるなら画面を書き直すことになる。 |
| Leaflet と OpenStreetMap のタイル | タイルは無料だが、TomTom の検索と並べて 2 つ目の提供元を持つことになる。公開のタイルのサーバーには使い方の制限もある。 |

## Consequences（影響）

- 地図の提供元を変えるなら、新しいアダプターのクラスを 1 つ書けばよい。画面は変わらない。
- アダプターは、今使っているもの（マーカー、合わせ込み、クリック）しか出さない。新しい地図の機能（経路、まとめ表示、ポップアップ）は、まずインターフェースに足す必要がある。
- 地図の振る舞いは Jest では試せない（SDK は本物のブラウザが要る）。`MapCanvas` の処理は手で確かめるか、ブラウザのテストが要る。
- TomTom のキーはブラウザで要るので、もともと公開されるものである。TomTom の管理画面でドメインを絞る必要がある。

</details>
