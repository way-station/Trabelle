# ADR-0018: One fetch-based API client that validates every response with zod

- Status: Accepted
- Type: technical
- Date: 2026-08-15
- Issue: #431

## Context

The frontend and backend do not share types (ADR-0007, ADR-0010). TypeScript types alone describe what we *expect* the API to return, not what it actually returns, so mismatches surfaced late. The frontend read `{error}` while the backend sent `{message}` (#351), cookies were not sent because `credentials` was missing (#431), and `is_public` was silently dropped from plans (#529). The API's base URL also had a hard-coded fallback that pointed at the wrong port.

## Decision

We will route every API call through one client, `src/lib/apiClient.ts`, built on `fetch`:

- **Every call passes a zod schema,** and the response is parsed with it. A response that does not match throws `Unexpected response from server (<path>)`. Types are inferred from the schemas (`z.infer`), so the schema is the single source of truth (#456).
- **`credentials: "include"`** on every request, so the session cookie (ADR-0011) is sent.
- **JSON in and out;** `204` responses are parsed as `void`.
- **Errors:** a non-2xx response throws an `Error` with the backend's `message`, or the HTTP status text if there is none. Hooks catch it and fall back to the messages in `src/lib/messages.ts`.
- **The base URL comes only from `NEXT_PUBLIC_API_BASE_URL`.** There is no hard-coded fallback; if it is unset, the client throws. Locally it is `http://localhost:8180` (ADR-0005).
- Hooks call `apiClient.get/post/patch/delete`; nothing else calls `fetch` for the API.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| Trust TypeScript types without runtime validation | Exactly how the `{error}`/`{message}` and `is_public` mismatches went unnoticed. |
| Generate a client from OpenAPI (openapi-typescript, orval) | Requires spec-first discipline (ADR-0010) and adds a generator; zod catches the same drift at runtime today. |
| axios | `fetch` is built in and enough for JSON requests with cookies. |
| A fallback base URL for convenience | Silently pointed at the wrong host; failing loudly is easier to diagnose. |

## Consequences

- Any backend change that breaks the contract shows up immediately as a clear error, not as `undefined` deep inside a component.
- Every endpoint needs a zod schema, and schemas must be updated with the API.
- `NEXT_PUBLIC_API_BASE_URL` must be set in every environment: `infra/.env` for docker-compose, `frontend/.env.local` for `npm run dev`, `jest.setup.ts` for tests, and as a build argument for the production image.
- Parsing every response costs a little CPU, which is negligible at our payload sizes.

---

<details>
<summary>日本語</summary>

# ADR-0018: fetch を使った 1 つの API クライアントで、すべてのレスポンスを zod で確かめる

- Status: Accepted
- Type: technical
- Date: 2026-08-15
- Issue: #431

## Context（背景）

frontend と backend は型を共有しない（ADR-0007、ADR-0010）。TypeScript の型だけでは、API が返すと*思っているもの*しか表せず、実際に返すものは分からない。そのため、食い違いは遅れて見つかった。frontend は `{error}` を読んでいたが backend は `{message}` を送っていた（#351）。`credentials` がなかったので cookie が送られなかった（#431）。プランの `is_public` は黙って捨てられていた（#529）。API の接続先にも、間違ったポートを指すハードコードの代わりの値があった。

## Decision（決定）

API の呼び出しはすべて、`fetch` で作った 1 つのクライアント `src/lib/apiClient.ts` を通す。

- **どの呼び出しにも zod のスキーマを渡し、** レスポンスをそれで読む。合わないレスポンスは `Unexpected response from server (<path>)` を投げる。型はスキーマから導く（`z.infer`）ので、スキーマを唯一の正とする（#456）。
- どのリクエストにも **`credentials: "include"`** を付け、セッションの cookie（ADR-0011）を送る。
- **入出力は JSON にする。** `204` のレスポンスは `void` として読む。
- **エラー：** 2xx 以外のレスポンスでは、backend の `message`、なければ HTTP のステータスの文言を持つ `Error` を投げる。hooks はそれを受け止め、`src/lib/messages.ts` のメッセージを代わりに使う。
- **接続先は `NEXT_PUBLIC_API_BASE_URL` からだけ読む。** ハードコードの代わりの値はなく、設定されていなければクライアントは例外を投げる。ローカルでは `http://localhost:8180` である（ADR-0005）。
- hooks は `apiClient.get/post/patch/delete` を呼ぶ。API のために `fetch` を呼ぶのはこのクライアントだけである。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| 実行時に確かめず、TypeScript の型を信じる | `{error}`／`{message}` や `is_public` の食い違いが気づかれなかったのは、まさにこのためである。 |
| OpenAPI からクライアントを生成する（openapi-typescript、orval） | spec-first の進め方（ADR-0010）が要り、生成の道具も増える。同じずれは、今は zod が実行時に見つけてくれる。 |
| axios | `fetch` は組み込みで、cookie 付きの JSON のリクエストにはそれで足りる。 |
| 便利のために接続先の代わりの値を持つ | 黙って違うホストを指していた。大きな声で失敗するほうが、原因を見つけやすい。 |

## Consequences（影響）

- backend の変更で約束ごとが壊れれば、コンポーネントの奥の `undefined` ではなく、はっきりしたエラーとしてすぐに現れる。
- どのエンドポイントにも zod のスキーマが要り、API と一緒にスキーマも直す必要がある。
- `NEXT_PUBLIC_API_BASE_URL` は、どの環境でも設定する必要がある。docker-compose なら `infra/.env`、`npm run dev` なら `frontend/.env.local`、テストなら `jest.setup.ts`、本番のイメージならビルドの引数である。
- どのレスポンスも読むたびに少し CPU を使うが、今のデータの大きさなら気にならない。

</details>
