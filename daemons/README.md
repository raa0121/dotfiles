# daemons

常駐プロセスを goreman でまとめて動かす。goreman のペインは WezTerm の
unix ドメイン `mux` に置くので、ウィンドウを閉じてもプロセスは止まらない
(デタッチになる)。`mux` ドメインは `.wezterm.lua` で定義している。

## ファイル

| ファイル | 役割 |
|---|---|
| `daemons` | 起動・再接続・操作をまとめたコマンド |
| `run-caddy.sh` | Caddy を1つ、専用の XDG ディレクトリで動かすラッパー |
| `voisona-tts-bridge.py` | VoiSona Talk で読み上げて MP3 を返す HTTP サーバー |
| `Procfile.example` | Procfile の雛形 |

マシンごとの設定は `~/.config/daemons/` (環境変数 `DAEMONS_CONFIG` で変更可) に
置いて、リポジトリには入れない。

| ファイル | 中身 |
|---|---|
| `Procfile` | goreman のプロセス定義 |
| `.env` | 全プロセスに渡す環境変数 |
| `health` | `daemons check` で叩く URL (`<名前> <URL>` を1行ずつ) |
| `.goreman` | 任意。RPC ポートを 8555 から変えるとき (`port: 8556`) |

## 準備

- `go install github.com/mattn/goreman@latest`。`daemons` は `~/go/bin` を PATH に足して呼ぶ。
- `Procfile.example` を `~/.config/daemons/Procfile` にコピーして書き換える。
- 同時に動かす Caddy の Caddyfile には、すべて `admin off` を書く。管理 API の
  `localhost:2019` を取り合って、後から起動したほうが失敗するため。

## 使い方

```sh
daemons open                  # goreman のペインを開く。止まっていれば起動する
daemons check                 # プロセスの状態と health の URL の応答
daemons status                # 以下は goreman run にそのまま渡す
daemons restart voisona-proxy
daemons stop file-proxy
daemons start file-proxy
daemons stop-all

daemons -C ~/develop/ts-novel open     # 別のディレクトリの goreman を扱う
daemons -C ~/develop/ts-novel restart web
```

`daemons open` を WezTerm の中で実行すると、goreman のペインは今のウィンドウの
タブになる。動いていれば、mux をアタッチしてそのタブに切り替える。WezTerm の
外で実行すると、別のウィンドウ (別の GUI プロセス) で開く。

CLI には起動中の GUI にドメインをアタッチさせるコマンドがない
(`wezterm connect` は別の GUI プロセスを起動する)。そこで `open` は、すぐ終わる
ペインを mux に起動して、GUI にアタッチさせている。goreman のタブは、タイトル
(`daemons`、または `daemons:<dir の名前>`) で見つけている。

`-C <dir>` を付けると、`<dir>` の `Procfile`・`.env`・`.goreman`・`health` を使う
別の goreman を扱う。プロジェクトごとの goreman もこれで開いて、常駐プロセスとは
別に止めたり再起動したりできる。goreman の RPC ポートは既定で 8555 なので、
`<dir>` には別のポートを書いた `.goreman` を置く。

```yaml
port: 8556      # goreman run が使う RPC ポート
baseport: 6000  # 子プロセスに渡す $PORT の開始値
```

- ウィンドウを閉じても止まらない。止めるときは `daemons stop-all` か、goreman の
  ペインで Ctrl+C。
- `LEADER a` / `LEADER d` で、今のウィンドウに `mux` をアタッチ・デタッチできる。
- PC を再起動すると mux サーバーごと消える。ログオン時に起動したいときは、
  スタートアップに次のショートカットを置く。

  ```
  C:\msys64\usr\bin\bash.exe -l -c "WEZTERM=D:/Program/WezTerm/wezterm.exe ~/dotfiles/daemons/daemons open"
  ```

## Procfile の書き方

goreman は Windows では各行を `cmd /c` で実行して、`$NAME` を `%NAME%` に
置き換える。`$DAEMONS_DIR` はこのディレクトリを `C:/...` の形で表すので、
bash からも Windows のプログラムからも開ける。

goreman はプロセスを止めるとき、プロセスグループに Ctrl+Break を送る。間に
bash や cmd を挟んでも Caddy などには届く。10秒で止まらないときは `cmd.exe`
だけを強制終了するので、その子プロセスは残る。
