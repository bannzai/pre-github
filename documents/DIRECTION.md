---
status: building
decision_date:
cycle_days: 14
veto_wait_hours: 12
daily_issue_cap: 3
launched_at:
---

# 方向性: pre-github

## 仮説

AI エージェントに並列で開発させている開発者 (まず bannzai 自身) は、GitHub をそのまま使うと次の 5 つで待たされるか、手を縛られる。

1. GitHub の API の回数に上限があり、エージェントが増えるほど早く使い切る
2. GitHub は利用者の側からの命令で動くため、マージ待ちと実行待ちが増える (CI の並列数の上限を含む)
3. PR の履歴を後から変えにくい。今のチーム開発では、変えられないことを厳格に守らなくてよい
4. Merge Queue (マージを順番に検査して入れる仕組み) が無い
5. AI の実行環境の用意が弱い

pre-github は GitHub の Proxy として、これを次の形で解く。

- GitHub の API と同じ形の受け口を持ち、PR・issue を中間の場所として貯め、後でまとめて GitHub に同期する
- CI を自前で動かせる。GitHub Actions に当たる機能を持ち、実行する環境は利用者が用意する
- Merge Queue を持つ
- クラウドに置けることを重視し、無料で使いたい利用者が手元で動かせることも守る。Web の画面を持つ

最初に作った、送る前の PR・issue を GitHub 風の画面で確かめて消せる機能は、この Proxy の最初の部分で、全体ではない。

起票元 https://github.com/bannzai/IdeaMemo/issues/172 。ゴールの訂正 https://github.com/bannzai/pre-github/issues/27 。自分の作業の道具として作り、収益は目的にしない。需要・競合・マネタイズの事前評価 (evaluate-service-idea) は行っていない。

## 判定基準

| 指標 | 計測元 (skill / コマンド) | 継続のしきい値 | 打ち切り条件 | 転換の条件 |
| --- | --- | --- | --- | --- |
| 14 日間に作った preview (PR・issue) の件数 (bannzai 自身のインスタンス) | インスタンスが preview の作成・更新・削除のたびに D1 の `events` テーブルへ 1 行書く。`npx wrangler d1 execute pre-github --remote --json --command "select count(*) as n from events where kind = 'created' and at >= datetime('now', '-14 days')"` | 5 件以上 | 2 回連続で 2 件未満 | 28 日間で preview が 10 件以上あるのに、送る前の修正 (`kind = 'updated'`) と削除 (`kind = 'deleted'`) が合計 0 件なら、見た目の確認 (Proxy の最初の部分。ほかの機能には効かない) をやめて機械検査 (pre-publish-leak-check skill の検査項目) だけに絞る |
| GitHub の star 数 | `gh api repos/bannzai/pre-github --jq .stargazers_count` | 公開の告知から 28 日で 10 以上 | star では打ち切らない (自分が使っていれば継続) | 28 日で 30 以上なら「Deploy to Cloudflare」ボタンと導入手順の整備に進む |

## 必要な機能

Go + gqlgen で上から順に作る。TypeScript の実装 (Hono + Cloudflare Workers) は、同じ機能が Go で動いた後の issue で、その部分ずつ消す。

- [x] 土台: GraphQL の問い合わせに 1 つ答える Go のサーバー、シナリオテスト、CI、規約 ( https://github.com/bannzai/pre-github/issues/27 )
- [ ] PR・issue の受け口と保存 (Go へ移す 1 番目): GitHub の API と同じ形で PR・issue・コメントの作成・取得・更新・削除を受け付けて貯める。REST は TypeScript の実装が受け付けている範囲を下回らず、GraphQL は `gh` が使う操作から足す。1 つの token による認証と、判定基準の計測元になる利用記録を含む。置き場所 (コンテナ等) と保存先の DB はこの issue で決める
- [ ] Web の画面 (Go へ移す 2 番目): PR・issue の一覧とページ (Markdown・差分・コメント)、ログイン、削除、漏えい候補の強調。TypeScript の実装の画面と同じことができる
- [ ] 送信の補助と置き方の手順 (Go へ移す 3 番目): `scripts/preview-pr.sh`・`scripts/preview-issue.sh` を Go の版に向け、クラウドと手元のどちらにも置ける手順を README に書く。ここまでで TypeScript の実装を消し終える
- [ ] GitHub への同期: 貯めた PR・issue・コメントをまとめて GitHub に送る。GitHub の API の回数を減らす (問題 1)
- [ ] PR の履歴の変更: 貯めた PR の履歴を後から直せる (問題 3)
- [ ] CI: GitHub Actions に当たる機能。利用者が用意した環境で実行し、並列数を GitHub の上限に縛られない (問題 2・5)
- [ ] Merge Queue: マージを順番に検査して入れる (問題 2・4)

MVP に入れないもの: 複数ユーザー・組織の権限、画像ファイルのアップロード、CI の実行環境を pre-github が用意して貸すこと (利用者が用意する)、bannzai が第三者向けに運用するホスティング。

## デザインの方向

(関門 2 で決める。GitHub の PR・issue ページに見た目を寄せる前提)

## 決めたこと

| 日付 | 場面 | 決めたこと | 決めた人 |
| --- | --- | --- | --- |
| 2026-10-05 | 関門 1 の前 | リポジトリ名 pre-github・公開設定 public・構成 Web (Hono + Cloudflare Workers) ( https://github.com/bannzai/IdeaMemo/issues/172 の立ち上げ情報) | bannzai |
| 2026-10-05 | 関門 1 の前 | ビルド・テスト・ブラウザの動作確認は外部マシン (public の間は GitHub Actions、private にしたら Devin) で行い、開発マシンでは行わない (`/create-new-app` の起動時の指示) | bannzai |
| 2026-10-05 | 関門 1 の前 | 需要・競合・マネタイズの事前評価は行わない (自分の作業の道具で、収益を目的にせず、ストア配布も課金も無いため) | agent |
| 2026-10-05 | 関門 1 の前 | 「GH API と互換」は、REST の一部 (issues・pulls・comments) を GitHub と同じパスと応答の形で受け付け、`gh api --hostname` と curl で使える範囲とする。git push を受け付けて `gh pr create` をそのまま向ける形は MVP に入れない (git サーバーの実装が要るため)。関門 1 で確認する | agent |
| 2026-10-05 | 関門 1 の前 | 「Issue・PR が HTML アップロード、保存が可能」は、受け取った PR・issue を D1 に保存し GitHub 風の HTML で表示することと読む。関門 1 で確認する | agent |
| 2026-10-05 | 関門 1 の前 | ストレージは D1 だけ (画像は URL 参照で、アップロードを MVP に入れない)。認証は 1 つの token。計測・テレメトリは持たず、判定基準は自分のインスタンスの D1 と GitHub の star で読む | agent |
| 2026-10-05 | 関門 1 の前 | bannzai が第三者向けに運用するサービスが無い (各自がセルフホストする) ため、利用規約・プライバシーポリシー・紹介サイト・特定商取引法の表記・Search Console は作らず、README の記載で代える (同じ構成の bannzai/agent-timeline に合わせた) | agent |
| 2026-10-05 | 関門 1 の前 | この文書は castle の型 (見出し固定) に合わせて日本語で書く。README・AGENTS.md・PROJECT.md・コードのコメントは、他者がセルフホストする OSS として英語で書く。関門 1 で OSS として扱うかの返答を得てから確定する | agent |
| 2026-10-05 | 関門 1 の前 | main へのマージで bannzai のインスタンスへ自動デプロイしない。デプロイの workflow は `workflow_dispatch` だけにし、関門 3 で公開に進むと決めた後に有効化する | agent |
| 2026-10-05 | 関門 1 | 作る。機能は上の一覧のまま (「GH API と互換」「HTML アップロード」の読み方も agent の案のまま)。OSS として扱い MIT・英語のまま。bannzai がチャットで出した進行の指示「マージとかガンガン進めていって。止まらないで」を agent が関門 1 の返答 (提示した案のとおり進める) と解釈した。記録: https://github.com/bannzai/pre-github/issues/1#issuecomment-5993708539 。解釈が違えば同 issue のコメントで指摘を受け、行を足して直す | agent (bannzai の進行の指示を根拠に) |
| 2026-10-05 | API の実装 (#5) | issue の `labels` は受け付けて捨てる (保存も応答もしない)。GitHub と同じ名前で違う振る舞いの field を返さないため | agent |
| 2026-10-05 | API の実装 (#5) | `/issues` の一覧・単体・PATCH・DELETE は issue だけを扱い、PR は `/pulls` で扱う。comments だけは GitHub と同じく issue と PR の両方に効く | agent |
| 2026-10-05 | API の実装 (#5) | 番号は `{owner}/{repo}` ごとの最大値 + 1 で採番する。削除後に `events` 以外を残さないため、最新の preview を消すと次の preview が同じ番号を使う | agent |
| 2026-10-06 | ページの実装 (#6) | Markdown は markdown-it (`html: false` で生の HTML をエスケープし、`javascript:` などのリンク先を既定で拒む。表・取り消し線・autolink を持つ) と @mdit/plugin-tasklist で描画する。差分は parse-diff で解析して自前の表で描く。どれも依存が少ない純粋な JavaScript で Workers で動き、出力を GitHub と同じ class 名に寄せられるため | agent |
| 2026-10-06 | ページの実装 (#6) | ログインの Cookie は有効期限 (30 日) を `PRE_GITHUB_TOKEN` で署名した値だけを持ち、サーバー側にセッションを保存しない。D1 にセッションの表を足さずに済み、token を替えると全セッションが切れるため | agent |
| 2026-10-06 | ページの実装 (#6) | 削除ボタンはスクリプトを使わず、確認の表示を挟んでページの `/delete` へ form で POST し、API の `DELETE` と同じ関数で消して一覧へ戻す。ブラウザは API の token を持たず、API に Cookie 認証を足すと API の守りが広がるため。`Origin` が自分でない POST は拒む | agent |
| 2026-10-06 | ページの実装 (#6) | Cookie の無いページ要求は、preview の有無によらず 401 とログイン画面を返す。API の token のヘッダではページを開けない | agent |
| 2026-10-06 | ページの実装 (#6) | 見た目は documents/design/mock-2026-10-05/ のモックに合わせ、モックにあってもデータに無いもの (作成者名・アバター・commit 数) は描かない。漏えい候補の帯は漏えい候補の強調の issue で足す | agent |
| 2026-10-06 | 漏えい候補の強調 (#8) | 探すのは本文・コメント・差分の追加行だけにする (削除行と変更の無い行は送っても増えず、タイトルは issue の範囲に無いため)。件数は `<mark>` を付けたのと同じ探索から数え、帯の件数と強調の数をずらさない。リンク・画像の URL・title・画像の alt に候補がある時は、候補 1 件ごとに 1 つの `<mark>` でリンク・画像ごと囲む (画面に文字として出ないが GitHub に送られるため)。予約済みの例示ドメイン (`example.com` 等)・`git@`・`/Users/Shared`・`/home/runner` は候補にしない。モックの「Jump to first」は付けない | agent |
| 2026-10-06 | ログインの修正 (#14) | 読めない本文 (boundary の無い `multipart/form-data` 等) の `POST /login` は 400 とメッセージのページを返す。401 はトークンが合わない時の意味に残すため | agent |
| 2026-12-27 | ゴールの訂正 (#27) | ゴールを「送る前の PR・issue の見た目を確かめて消せる道具」から「GitHub の Proxy」に改める。解きたい問題 5 つ・解き方・置き場所は上の「仮説」のとおり。2026-10-05 の「GH API と互換」の範囲と「MVP に入れないもの」のうち、GitHub への転送を入れないことは、この行で取り消す | bannzai |
| 2026-12-27 | ゴールの訂正 (#27) | 実装を Go + gqlgen に変える。2026-10-05 の「構成 Web (Hono + Cloudflare Workers)」と「ストレージは D1 だけ」は TypeScript の実装だけに効き、Go の版の置き場所と保存先は最初の機能を移す issue で決める。リポジトリ名と公開設定は変えない | bannzai |
| 2026-12-27 | ゴールの訂正 (#27) | Go のコード生成は gqlgen だけにし、モックを生成しない。テストは短いシナリオの E2E を網羅的に書き、標準の `go test` で実行する。PR に実装したテストを 1 本ずつ書く | bannzai |
| 2026-12-27 | Go の土台 (#27) | 機能を移す順番は、受け口と保存 → Web の画面 → 送信の補助と置き方の手順とし、同期・履歴の変更・CI・Merge Queue はその後にする。後の機能はどれも貯めた PR・issue を元に動くため | agent |
| 2026-12-27 | Go の土台 (#27) | GraphQL の受け口は GitHub Enterprise Server と同じ `/api/graphql` に置く。`gh` などのクライアントが github.com 以外のホストに対して使うパスのため | agent |
| 2026-12-27 | Go の土台 (#27) | Go のサーバーは認証を持つまで、既定では手元のマシンからの接続 (`127.0.0.1`) だけを受ける | agent |
| 2026-12-27 | Go の土台 (#27) | 停止の合図 (SIGTERM・割り込み) を受けたら新しい接続を断り、処理中の要求を最長 8 秒待つ。待ち切れたら終了コード 0、時間切れなら 1 で終わる。置き直しのたびに処理中の PR の送信を失わせないためで、8 秒は `docker stop` が 10 秒で強制終了する前に自分で終わるため | agent |
| 2026-12-27 | Go の土台 (#27) | GraphQL は POST だけで受ける (GitHub の GraphQL API と同じ)。要求のヘッダーを 10 秒、全体を 30 秒以内に送り終えない接続と、30 秒使われない接続は切る。接続を開いたままにして塞ぐ相手を残さないため | agent |
| 2026-12-27 | Go の土台 (#27) | GraphQL の要求の本文は 16,000,000 バイトまで受け、超えたら GraphQL のエラーを返す。gqlgen が本文の全体をメモリに読むため。値は TypeScript の実装の上限と同じ | agent |

## agent に任せること

- ライブラリの選定、DB のスキーマ、GraphQL のスキーマの足し方、API の細部 (ページング・エラーの形)、ログイン画面の作り
- CI の構成、テストの書き方、E2E の範囲
- 漏えい候補の検出パターンの具体的な正規表現
- 紹介サイトを後から作るか (star の転換の条件に達した時に判断する)
