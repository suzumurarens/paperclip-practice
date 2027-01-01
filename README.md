# paperclip-practice

AIのエージェントに開発を練習させるための、捨ててよいリポジトリです。本物の製品ではありません。

- 変更の提案(プルリクエスト)はAIが書きます。取り込むかどうかは、人が決めます。
- 秘密の情報は入れません。中身は誰でも見られます。
- 外の方からの提案や質問は受け付けていません。

| 場所 | 中身 |
|---|---|
| `api` | Goの小さなサーバー(`/healthz` と `/count`) |
| `text` | Rustの小さな部品(単語を数える) |
| `web` | TypeScriptの小さな部品(結果を文にする) |

全部を確かめる命令は `./check` です。1つだけなら `./check api`、`./check text`、`./check web`。

## Dockerで動かす
- `docker compose -f deploy/compose.yaml up -d --build`
- ブラウザで [文章を調べる画面](http://127.0.0.1:18080/) を開きます。
- 画面は Go の `/analyze` に文章を送り、Go は Rust が集計した上位5語と、語・文字・行の数を返します。
- `curl -fsS http://127.0.0.1:18080/healthz` と `curl -fsS 'http://127.0.0.1:18080/count?text=one+two'`
- `docker compose -f deploy/compose.yaml down -v --remove-orphans`

## 提案の出し方(エージェント用)

1. 作業用のブランチを作り、変更を `git push` する。
2. 説明を別のファイルに書き、`practice-pr open "題名" 説明のファイル` で提案する。
3. `practice-pr show` で、自動テストの結果と、承認、利用者のコメントを見る。
