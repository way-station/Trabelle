# ADR-0016: Split each frontend feature into Types, Hooks, Mapper, Container and UI

- Status: Accepted
- Type: technical
- Date: 2026-06-28
- Issue: #154

## Context

Screens combine API calls, loading and error state, data reshaping and rendering. Mixing them in components makes components hard to test and to change. The backend already works layer by layer (ADR-0008), and the workflow cuts one branch per layer (ADR-0006), so the frontend needs layers that can be built and reviewed in the same order.

## Decision

We will split each feature (plans, pins, notes, spots, user, country guides, plan members) into five layers, built in this order:

| Layer | Location | Responsibility |
| --- | --- | --- |
| Types | `src/domain/<feature>/types.ts` | zod schemas for API responses and the TypeScript types inferred from them, plus input types. API shapes stay `snake_case`. |
| Hooks | `src/hooks/use<Feature>.ts` | Call the API client, hold `data` / `loading` / `error`, and return action functions. |
| Mapper | `src/mappers/<feature>Mapper.ts` | Pure functions from API types to camelCase **ViewModels** (e.g. ISO strings → `Date`). |
| Container | `src/containers/<Screen>Container.tsx` | One hook per screen (`use<Screen>Container`) that combines hooks and mappers and exposes ViewModels and callbacks. |
| UI | `src/components/<feature>/` | Presentational components that receive ViewModels and callbacks and render them. |

- Imports point one way: UI → Container → Hooks and Mapper → Types. Hooks also use `src/lib` (API client, messages). UI components do not call hooks or the API client directly.
- **Container and UI are scoped per screen,** not per feature.
- All Types, Hooks and Mapper work for a feature is finished before its Container and UI.
- Shared cross-cutting pieces live outside the layers: `components/UserProvider.tsx` (current-user context), `lib/apiClient.ts`, `lib/messages.ts`, `lib/map/`.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Components that fetch their own data | Data fetching, state and rendering become one untestable unit. |
| Feature folders (`features/pins/{hooks,ui,…}`) | Groups by feature instead of by layer; equally valid, but our branches and reviews are per layer. |
| Use API types directly in the UI | Couples components to `snake_case` wire formats and string dates; ViewModels let the API change without touching components. |

## Consequences

- Each layer is tested on its own: mappers as pure functions, hooks and containers with `renderHook`, UI with the container mocked (ADR-0022).
- A new screen follows a fixed recipe, and reviews are small.
- A feature needs more files, and simple screens carry some ceremony.
- The import direction is a convention only; no lint rule enforces it yet, so a component importing a hook directly would pass CI.
- Containers and the `Header` component read the current-user context from `components/UserProvider` directly, a small exception to the direction rule.

---

<details>
<summary>日本語</summary>

# ADR-0016: frontend の機能ごとに、Types、Hooks、Mapper、Container、UI の 5 つの層に分ける

- Status: Accepted
- Type: technical
- Date: 2026-06-28
- Issue: #154

## Context（背景）

画面には、API の呼び出し、読み込み中とエラーの状態、データの形の作り直し、描画がまざっている。これをコンポーネントに混ぜると、テストしにくく、変えにくい。backend はすでに層ごとに作っていて（ADR-0008）、作業の進め方でも層ごとにブランチを切る（ADR-0006）。そのため frontend にも、同じ順番で作ってレビューできる層が要る。

## Decision（決定）

機能（plans、pins、notes、spots、user、country guides、plan members）ごとに、5 つの層に分け、この順に作る。

| 層 | 場所 | 役目 |
| --- | --- | --- |
| Types | `src/domain/<feature>/types.ts` | API のレスポンスの zod のスキーマと、そこから導いた TypeScript の型、入力の型。API の形は `snake_case` のままにする。 |
| Hooks | `src/hooks/use<Feature>.ts` | API クライアントを呼び、`data`／`loading`／`error` を持ち、操作の関数を返す。 |
| Mapper | `src/mappers/<feature>Mapper.ts` | API の型から camelCase の **ViewModel** への純粋な関数（例：ISO の文字列 → `Date`）。 |
| Container | `src/containers/<Screen>Container.tsx` | 画面ごとに 1 つの hook（`use<Screen>Container`）。hooks と mapper を組み合わせ、ViewModel とコールバックを渡す。 |
| UI | `src/components/<feature>/` | ViewModel とコールバックを受け取って描くだけのコンポーネント。 |

- import は一方向にする。UI → Container → Hooks と Mapper → Types。Hooks は `src/lib`（API クライアント、メッセージ）も使う。UI のコンポーネントは、hooks や API クライアントを直接呼ばない。
- **Container と UI は画面ごとに分ける。** 機能ごとではない。
- 1 つの機能の Types、Hooks、Mapper をすべて終えてから、Container と UI に進む。
- 層をまたいで共有するものは、層の外に置く。`components/UserProvider.tsx`（今のユーザーのコンテキスト）、`lib/apiClient.ts`、`lib/messages.ts`、`lib/map/`。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| コンポーネントが自分でデータを取る | データの取得、状態、描画が 1 つになり、テストできなくなる。 |
| 機能ごとのフォルダー（`features/pins/{hooks,ui,…}`） | 層ではなく機能でまとめる形。これも成り立つが、私たちのブランチとレビューは層ごとである。 |
| UI で API の型をそのまま使う | コンポーネントが `snake_case` の通信の形や文字列の日付に縛られる。ViewModel があれば、コンポーネントに触らずに API を変えられる。 |

## Consequences（影響）

- 層ごとにテストできる。mapper は純粋な関数として、hooks と container は `renderHook` で、UI は container をモックにしてテストする（ADR-0022）。
- 新しい画面は決まった手順で作れ、レビューも小さい。
- 1 つの機能に要るファイルが増え、単純な画面でも手順を踏むことになる。
- import の向きは決まりごとにすぎず、まだ lint で強制していない。コンポーネントが hook を直接 import しても CI は通る。
- container と `Header` のコンポーネントは、`components/UserProvider` から今のユーザーのコンテキストを直接読む。これは向きの決まりの小さな例外である。

</details>
