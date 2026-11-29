# ADR-0019: Tailwind CSS by default; MUI only for UI components

- Status: Accepted
- Type: technical
- Date: 2026-11-29
- Issue: #534

## Context

The frontend was set up with Tailwind CSS. shadcn/ui was planned as the component library (#116) but never installed. We chose MUI instead, because it offers a richer set of ready-made components and tools (buttons, inputs, dialogs, icons and more), and its colours fit the look of the app. Without a rule, the same screen could be styled three ways: Tailwind classes, MUI's `sx` prop and `styled()`.

## Decision

We will style the frontend as follows:

- **Tailwind CSS is the default** for layout, spacing, typography and colour.
- **MUI is used only for UI components** (buttons, text fields, dialogs, lists, icons). We do not hand-roll a component MUI already provides.
- **Fine-grained CSS tweaks on MUI components use Tailwind** (`className`), not MUI's `sx` prop or `styled()`.
- MUI runs in dark mode from one theme (`MuiThemeProvider`), and its Emotion styles are wired into the App Router with `AppRouterCacheProvider`.
- The rule is recorded in `CLAUDE.md`. UI changes are still discussed and agreed before they are built.

## Alternatives considered

| Option | Why it was not chosen |
| --- | --- |
| shadcn/ui (the original plan, #116) | MUI offers more components and tools out of the box, and its colours fit the app's look better. |
| MUI only, styled with `sx` / `styled()` | The layout was already written in Tailwind, and mixing two styling systems on one element is hard to read. |
| Tailwind only, building every component by hand | Reimplementing accessible dialogs, inputs and menus is slow and error-prone. |

## Consequences

- One element is styled one way, and most layout code reads as Tailwind classes.
- Two styling systems ship to the browser (Tailwind's CSS and MUI's Emotion runtime), which costs some bundle size.
- Where MUI's internal styles and Tailwind classes conflict, specificity has to be checked case by case.
- The existing code already follows the rule: it has no `sx` or `styled()` usage.

---

<details>
<summary>日本語</summary>

# ADR-0019: 基本は Tailwind CSS を使い、MUI は UI のコンポーネントにだけ使う

- Status: Accepted
- Type: technical
- Date: 2026-11-29
- Issue: #534

## Context（背景）

frontend は Tailwind CSS で立ち上げた。コンポーネントのライブラリには shadcn/ui を予定していたが（#116）、入れなかった。代わりに MUI を選んだ。MUI のほうが出来合いのコンポーネントや道具（ボタン、入力、ダイアログ、アイコンなど）が豊富で、色合いもアプリの見た目に合うと判断したからである。決まりがないと、同じ画面に 3 つの書き方がまざりうる。Tailwind のクラス、MUI の `sx`、`styled()` である。

## Decision（決定）

frontend の見た目は次のように作る。

- **基本は Tailwind CSS を使う。** レイアウト、余白、文字、色は Tailwind で書く。
- **MUI は UI のコンポーネントにだけ使う**（ボタン、テキストの入力、ダイアログ、リスト、アイコン）。MUI にあるコンポーネントを自分で作ることはしない。
- **MUI のコンポーネントの細かい CSS の調整は Tailwind（`className`）で行う。** MUI の `sx` や `styled()` は使わない。
- MUI は 1 つのテーマ（`MuiThemeProvider`）でダークモードにする。Emotion のスタイルは `AppRouterCacheProvider` で App Router に組み込む。
- この決まりは `CLAUDE.md` に書く。UI の変更は、これまでどおり作る前に相談して合意する。

## Alternatives considered（検討した他の案）

| 案 | 採用しなかった理由 |
| --- | --- |
| shadcn/ui（最初の予定、#116） | MUI のほうが、最初から使えるコンポーネントや道具が多く、色合いもアプリの見た目に合う。 |
| MUI だけにして、`sx`／`styled()` で見た目を作る | レイアウトはすでに Tailwind で書いていた。1 つの要素に 2 つの書き方をまぜると読みにくい。 |
| Tailwind だけにして、コンポーネントをすべて自分で作る | アクセシビリティに配慮したダイアログ、入力、メニューを作り直すのは、時間がかかり、間違いも起きやすい。 |

## Consequences（影響）

- 1 つの要素の見た目は 1 つの書き方で作られ、レイアウトのコードはほとんど Tailwind のクラスとして読める。
- ブラウザには 2 つのスタイルの仕組み（Tailwind の CSS と MUI の Emotion の実行時の仕組み）が届くので、バンドルの大きさが少し増える。
- MUI の内部のスタイルと Tailwind のクラスがぶつかったときは、その都度、優先度を確かめる必要がある。
- 今のコードはすでにこの決まりに沿っている。`sx` も `styled()` も使っていない。

</details>
