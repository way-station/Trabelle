# ADR-0022: Frontend tests per layer with Jest and Testing Library; MSW only for local development

- Status: Accepted
- Type: technical
- Date: 2026-07-05
- Issue: #182

## Context

The five frontend layers (ADR-0016) fail in different ways: a mapper converts data wrongly, a hook mishandles an error response, a container wires the wrong callback, a component renders the wrong state. Tests should hit each of those without a running backend, and stay fast enough to run in CI on every PR. Coverage is tracked on Codecov.

## Decision

We will test with **Jest** (jsdom, configured through `next/jest`) and **React Testing Library**, one test file next to each source file:

| Layer | How it is tested |
| --- | --- |
| Types | Not tested on their own; the zod schemas run in every hook and container test, which parse the mocked responses. |
| Mapper | Plain unit tests of the pure functions. |
| Hooks and Containers | `renderHook`, with `global.fetch` mocked per test; assert state, returned values and the requested URL. |
| UI | `render` with the screen's container hook mocked via `jest.mock`; assert what is shown and which callbacks fire. |

- `jest.setup.ts` loads `@testing-library/jest-dom` and sets `NEXT_PUBLIC_API_BASE_URL`.
- Async assertions wait for the final state with `waitFor` rather than for an intermediate flag, and the test timeout is 15 s for MUI-heavy components under parallel load.
- CI runs Jest with coverage and uploads it to Codecov.
- **MSW is for local development only:** in `NODE_ENV=development` the root layout starts an MSW browser worker (`src/mocks`), which answers selected requests and lets unhandled ones through to the real API. Tests do not use MSW.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Vitest | Comparable, but Jest is what `next/jest` supports out of the box. |
| MSW in tests instead of mocking `fetch` | More realistic, but mocking `fetch` per test is simpler and keeps each test's responses next to its assertions. |
| End-to-end browser tests (Playwright) as the main suite | Slower and need the full stack running; useful later for the map (ADR-0021), which Jest cannot exercise. |

## Consequences

- The suite runs without a backend in seconds and covers almost all statements in `src/`.
- Tests do not exercise the real backend or the map SDK; contract mismatches are caught by zod at runtime instead (ADR-0018), and map behaviour needs manual or browser testing.
- Mocking containers in UI tests means a UI test cannot catch a container that passes wrong data; the container tests cover that side.
- MSW in development currently mocks the plan API by default, which can hide the real backend's behaviour while developing (#519, open).

---

<details>
<summary>日本語</summary>

# ADR-0022: frontend のテストは層ごとに Jest と Testing Library で書く。MSW はローカルの開発だけに使う

- Status: Accepted
- Type: technical
- Date: 2026-07-05
- Issue: #182

## Context（背景）

frontend の 5 つの層（ADR-0016）は、それぞれ違う形で壊れる。mapper はデータを間違えて直し、hook はエラーのレスポンスをうまく扱えず、container は違うコールバックをつなぎ、コンポーネントは違う状態を描く。テストは、backend を動かさずに、そのどれにも当たる必要がある。また、PR のたびに CI で動かせるくらい速くなければならない。カバレッジは Codecov で追う。

## Decision（決定）

**Jest**（jsdom、`next/jest` で設定）と **React Testing Library** でテストする。テストのファイルは、元のファイルのとなりに 1 つ置く。

| 層 | テストのしかた |
| --- | --- |
| Types | 単独ではテストしない。どの hook と container のテストでも、モックのレスポンスを読むときに zod のスキーマが動く。 |
| Mapper | 純粋な関数を、普通のユニットテストで確かめる。 |
| Hooks と Container | `renderHook` を使い、テストごとに `global.fetch` をモックにする。状態、返り値、リクエストした URL を確かめる。 |
| UI | 画面の container の hook を `jest.mock` でモックにして `render` する。何が表示され、どのコールバックが呼ばれるかを確かめる。 |

- `jest.setup.ts` で `@testing-library/jest-dom` を読み込み、`NEXT_PUBLIC_API_BASE_URL` を設定する。
- 非同期の確かめでは、途中のフラグではなく最後の状態を `waitFor` で待つ。MUI を多く使うコンポーネントが並行に動いて重くなることに備え、テストのタイムアウトは 15 秒にする。
- CI では Jest をカバレッジ付きで動かし、Codecov に送る。
- **MSW はローカルの開発だけに使う。** `NODE_ENV=development` のとき、ルートのレイアウトが MSW のブラウザの worker（`src/mocks`）を立ち上げる。決めたリクエストにだけ答え、それ以外は本物の API に通す。テストでは MSW を使わない。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| Vitest | 同じくらい使えるが、`next/jest` がそのまま対応しているのは Jest である。 |
| `fetch` をモックにせず、テストでも MSW を使う | より本物に近いが、テストごとに `fetch` をモックにするほうが簡単で、各テストのレスポンスが確かめる内容のすぐそばに置ける。 |
| ブラウザの E2E テスト（Playwright）を主にする | 遅く、すべての仕組みを動かす必要がある。Jest では試せない地図（ADR-0021）のためには、後で役に立つ。 |

## Consequences（影響）

- テストは backend なしで数秒で終わり、`src/` のほぼすべての文を通る。
- テストは本物の backend も地図の SDK も動かさない。約束ごとの食い違いは代わりに zod が実行時に見つけ（ADR-0018）、地図の振る舞いは手で確かめるかブラウザのテストが要る。
- UI のテストで container をモックにするので、container が間違ったデータを渡しても UI のテストでは見つけられない。そちらは container のテストで確かめる。
- 開発のときの MSW は、今は既定でプランの API をモックにしている。そのため、開発中に本物の backend の振る舞いが隠れることがある（#519、未対応）。

</details>
