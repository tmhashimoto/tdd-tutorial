# AI と進める API のテスト駆動開発

Go と Gin で、ログインと TODO の API を作ります。API はトークン認証で守ります。テストを先に書き、テストが通る実装を AI に作らせる流れを、6 つのステップで追えるようにしています。

## 前提

- HTTP のメソッドとステータスコード（200、201、401、404）が分かる。
- Go は雰囲気で読めればよい。
- Go 1.27.4 と [Hurl](https://hurl.dev/docs/installation.html)。

## 実行方法

```bash
cd examples/todo-api
./run.sh step04
```

`run.sh` は次の 2 つを実行します。

1. 単体テスト（`go test`）。そのステップにテストファイルがあるときだけ。
2. E2E テスト（`hurl`）。サーバーを起動してから、`api.hurl` を送る。

片方が失敗しても、もう片方も実行します。ポートは既定で 8080 です。使用中なら `PORT=18080 ./run.sh step04` のように変えます。

結果の見方:

- 単体テスト: `ok` は Green（通る）、`FAIL` は Red（失敗する）。
- E2E テスト: `Success` は Green、`error:` と `Failure` は Red。

## 開発の流れ

テストは 2 種類あり、役割が違います。

- E2E テスト（[Hurl](https://hurl.dev)）: サーバーに外から HTTP リクエストを送り、API として何ができるかを確かめる。
- 単体テスト（Go の `testing`）: 認証の判断（パスワードの確認、トークンの確認）を、HTTP を通さずに確かめる。

開発は次の順で進みます。

```mermaid
flowchart TD
  e2eRed["1. E2E を書く（Red）"] --> unitRed["2. 部品の単体テストを書く（Red）"]
  unitRed --> unitGreen["3. 部品を実装する（単体は Green）"]
  unitGreen --> wire["4. 部品を HTTP につなぐ（E2E は Green）"]
  wire --> e2eRed
```

1. 仕様を 1 つ選び、E2E テストに書く。この時点では実装しない。
2. その仕様に判断を持つ部品が要るなら、部品の単体テストを書く。中身は形だけ用意して、テストを失敗させる。
3. 単体テストが通る最小の実装を書く。
4. 部品を HTTP の処理につなぎ、E2E テストを通す。E2E が通るまで完了ではない。

役割分担は次のとおりです。

- AI が、テストも実装も書く。
- 人が、テストを読んで仕様として正しいかを判断する。テストを実行して、失敗することを確かめてから実装を頼む。
- 実装のときは、テストファイルを変えさせない。AI の作業ルールは [AGENTS.md](AGENTS.md) にまとめています。

## ステップ一覧

| ステップ | 単体テスト | E2E テスト | 内容 |
| --- | --- | --- | --- |
| step01 | なし | Red | ログインの仕様を書く。ルートがないので 404 |
| step02 | Red | Red | 認証の単体テストを書く。中身は形だけ |
| step03 | Green | Red | 認証の部品を実装する。まだ HTTP からは使わない |
| step04 | Green | Green | 部品を `/login` につなぐ |
| step05 | Green | Red | TODO の仕様を足す。トークンなしは 401 |
| step06 | Green | Green | TODO の API を作り、`/todos` をトークンで守る（完成形） |

## 各ステップ

各ステップで、AI に送る依頼と結果を書いています。

### step01: ログインの仕様を E2E で書く（Red）

依頼:

> ユーザー名とパスワードで `POST /login` したとき、正しければ 200 とトークン、違えば 401 を返す仕様のテストを Hurl で書いてください。実装はまだ書かないでください。

テストは [step01/api.hurl](examples/todo-api/step01/api.hurl) です。

```hurl
POST {{base_url}}/login
{
  "username": "alice",
  "password": "secret"
}
HTTP 200
[Captures]
token: jsonpath "$.token"
[Asserts]
jsonpath "$.token" isString
```

- `HTTP 200` は期待するステータスコード。
- `[Captures]` は、レスポンスの値を変数に取り出す。ここでは `token`。後の行で `Authorization: Bearer {{token}}` と書くと、その値を使える。

結果: `HTTP 200` の行で `actual value is <404>`。ルートがないので 404 になり、テストは失敗する（Red）。

人が確認すること: 「トークンが返る」「違うパスワードは 401」で仕様として十分か。

### step02: 認証の部品の単体テストを書く（Red）

依頼:

> ログインとトークン確認を行う `authenticator` の単体テストを書いてください。正しいパスワードでトークンが返ること、違うパスワードでは失敗すること、発行したトークンは確認で通ること、知らないトークンは通らないこと、を確かめてください。中身はまだ実装しないでください。

テストは [step02/auth_test.go](examples/todo-api/step02/auth_test.go) です。

```go
func TestLoginWithWrongPasswordFails(t *testing.T) {
    a := newAuth()

    if _, ok := a.Login("alice", "wrong"); ok {
        t.Errorf("間違ったパスワードでログインできてしまった")
    }
}
```

- テストは `func TestXxx(t *testing.T)`。`go test` がこの形の関数を実行する。
- 期待と違えば `t.Errorf` で、実際の値と期待する値を両方出す。

結果: 単体テストが FAIL。`Login(alice, secret) が失敗した` と `Verify("") = false, want true`。

「違うパスワードは失敗」「知らないトークンは通らない」は、形だけの実装でも通ってしまう。断るテストと通すテストの両方が要る理由は、ここで見える。

### step03: 認証の部品を実装する（単体 Green）

依頼:

> `auth_test.go` が通るように `authenticator` を実装してください。テストファイルは変更しないでください。

結果: 単体テストが ok。E2E は 404 のまま。

- [auth.go](examples/todo-api/step03/auth.go) は、固定ユーザー `alice` / `secret` を確かめ、乱数のトークンを発行して覚える。
- 部品は正しく動いている。ただし `main.go` がまだ使っていないので、API としてはログインできない。単体テストだけでは、つなぎ忘れは見つからない。

### step04: 部品を HTTP につなぐ（E2E Green）

依頼:

> `authenticator` を使って、`api.hurl` の仕様 1 と仕様 2 が通るようにしてください。テストファイルは変更しないでください。

結果: 単体テストも E2E も Green。

- [main.go](examples/todo-api/step04/main.go) は、リクエストを読んで `Login` を呼び、結果を返すだけ。

### step05: TODO の仕様を E2E で足す（Red）

依頼:

> トークンなしで `POST /todos` すると 401 になり、トークン付きなら TODO が作られ、id で取得できる、という仕様を `api.hurl` に足してください。実装はまだ書かないでください。

テストは [step05/api.hurl](examples/todo-api/step05/api.hurl) です。

- 「トークンなしは 401」を先に確かめる。
- 2 件目を作ってから 1 件目を取得する。1 件だけだと、id を常に同じにする実装でも通ってしまう。AI の最初の案がこの形だったので、レビューで直させた。

結果: E2E が Failure。3 つ目のリクエスト `POST /todos` で `actual value is <404>`。

### step06: TODO の API を作り、トークンで守る（E2E Green）

依頼:

> `POST /todos` と `GET /todos/:id` を作ってください。`/todos` はトークンが正しいときだけ通すようにしてください。テストファイルは変更しないでください。

結果: 単体テストも E2E（6 リクエスト）も Green。

- [main.go](examples/todo-api/step06/main.go) の `requireAuth` は、`Authorization` ヘッダーのトークンを `Verify` に渡し、だめなら 401 で止める。
- [store.go](examples/todo-api/step06/store.go) は TODO を map に入れるだけ。判断がないので単体テストは書かず、E2E テストで確かめている。

## 実務で進める場合

この教材は学習用ですが、実務でも同じ考え方を使えます。人が決めるのは「何を正しいとするか」です。AI には、それをテストコードにすることと、抜け漏れの候補を出すことを任せます。

人と AI の役割は次のとおりです。

1. **要件（人）**: 受け入れ条件を、入力と出力の例で書く。例: 「空のタイトルは 400」「他人の TODO は 404」。
2. **テストの下書き（AI）**: 例を Hurl や単体テストに変換する。あわせて「この要件の抜け漏れ（境界値、権限、重複、同時実行など）を挙げて」と頼み、候補を出させる。
3. **テストのレビュー（人）**: 候補のうち、どれを仕様にするかを決める。テストが正しい仕様になっているかを読む。
4. **実装（AI）**: テストを変えずに、テストを通す実装を書かせる。
5. **確認（人）**: テストが通ったことと、誤った実装を止めていることを確かめる。

注意する点は次のとおりです。

- **実装の後にテストを書かせると、実装をなぞるテストになる。** 今の結果をそのまま期待値にするので、バグも通る。テストは実装より前に、要件から書かせる。
- **断る仕様が抜けやすい。** 通るケースばかりだと、何でも通す実装が正解になる。パスワードの誤り、権限の不足、不正な入力は、人が明示的に入れる。
- **AI が仕様を勝手に決める。** エラーメッセージの文言など、人が決めていないものを固定してしまうことがある。レビューで確認する。

実務で行う具体的な方法は次のとおりです。

- **誤った実装でテストを確かめる。** 「常に 201 を返す実装」「1 件目の id だけ覚える実装」を人為的に作り、テストが落ちるかを見る。step02 と step05 がこの考え方です。
- **テストと実装を別の PR に分ける。** テストの PR は仕様のレビュー、実装の PR は動作の確認、と分けると、人が見る場所がはっきりする。
- **テストのファイルを保護する。** CODEOWNERS などで、テストファイルの変更に人の承認を必須にすると、AI が実装のついでにテストを直すのを防げる。
- **認証や決済のような重要な部分は、人が手でテストを足す。** AI の下書きを使うとしても、重要なケースは人が書く。

## 割り切った点

学習用に、次の点は簡単にしています。

- トークンと TODO はメモリ上にだけあり、サーバーを止めると消える。
- ユーザーは `alice` 1 人の固定値。
- 本番では、データベースとパスワードのハッシュ化が必要になる。

## 設計判断（ADR）

「なぜこの作りなのか」は、[docs/adr](docs/adr/README.md) に ADR（Architecture Decision Record、設計判断の記録）として残しています。

ADR は、1 つの判断につき 1 つのファイルです。次の 4 項目で書いています。

- **背景**: なぜ決める必要があったか。
- **決定**: 何を選んだか。
- **代替案**: 検討して選ばなかったもの。
- **結果**: 得られること、引き受けること。

この教材の主な判断は次のとおりです。

| 番号 | 判断 |
| --- | --- |
| [0002](docs/adr/0002-use-go-and-gin.md) | Go 1.27.4 と Gin で作る |
| [0003](docs/adr/0003-use-hurl-and-go-test.md) | E2E は Hurl、単体は Go の testing |
| [0004](docs/adr/0004-token-auth-via-login.md) | `POST /login` で得たトークンで守る |
| [0005](docs/adr/0005-in-memory-storage.md) | データはメモリに保存する |
| [0006](docs/adr/0006-unit-tests-only-for-judgment.md) | 単体テストは判断を持つ部品にだけ書く |
| [0007](docs/adr/0007-run-script-runs-both-tests.md) | `run.sh` で両方のテストを実行する |

判断を変えるときは、古い ADR を書き換えず、新しい ADR を追加します。古い ADR のステータスを「置き換え済み」に変え、新しい番号を書きます。

## ファイル

- [AGENTS.md](AGENTS.md): AI に渡す作業ルール。
- [docs/cheatsheet.md](docs/cheatsheet.md): サイクル、依頼文の型、Hurl と Go テストの最小の形、レビューで見ること。
- [docs/adr](docs/adr/README.md): 設計判断の記録（ADR）。
- [examples/todo-api/run.sh](examples/todo-api/run.sh): ステップを指定して、単体テストと E2E テストを実行する。
- [examples/todo-api/step01](examples/todo-api/step01) から [step06](examples/todo-api/step06): 途中状態。step06 が完成形。
