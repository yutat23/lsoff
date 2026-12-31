# lsoff

[English](README.md) | [日本語](README.ja.md)

[![Homebrew 版のバージョン](https://img.shields.io/homebrew/v/lsoff?logo=homebrew)](https://formulae.brew.sh/formula/lsoff)
[![lsoff on The Terminal Index](https://cli.masoko.net/badge/lsoff.svg)](https://cli.masoko.net/tools/lsoff/)

Windows / Linux / macOS で LISTEN 中の TCP/UDP ポートを一覧する CLI / TUI。

`lsof` のポート版、というより「今誰がこのポートを掴んでいるか」をすぐ見つけて、必要ならプロセスを終了するための小さなツールです。

![lsoff で IPv4・IPv6 のソケットを展開し、非 loopback の絞り込みと Node.js の検索を行い、5173 番ポートのプロセスの終了をキャンセルするデモ](docs/lsoff.gif)

架空のプロセス一覧を使い、xterm で収録しました。リポジトリのルートで `go run -overlay=docs/demo/overlay.json .` を実行すると、同じデモを試せます。デモではプロセスの終了、ブラウザの起動、クリップボードへの書き込みを無効にしています。

## インストール

バイナリは [GitHub Releases](https://github.com/yutat23/lsoff/releases) に付いています（`lsoff-darwin-arm64`、`lsoff-linux-amd64`、`lsoff-windows-amd64.exe` など）。

### Windows（WinGet）

```powershell
winget install yutat23.lsoff
```

### macOS / Linux（Homebrew）

```bash
brew install lsoff
```

`yutat23/tap` からインストール済みの場合は、`brew update` で更新元が [Homebrew 公式](https://formulae.brew.sh/formula/lsoff)に切り替わります。

### Go install

```bash
go install github.com/yutat23/lsoff@latest
```

### ソースからビルド

```bash
git clone https://github.com/yutat23/lsoff
cd lsoff
go build -o lsoff .
```

タグを push すると（`git tag v0.1.0 && git push origin v0.1.0`）バイナリをビルドして Release に添付します。

macOS では libproc を使うため CGO が必要です（通常の `go build` で有効です）。

## 使い方

```bash
lsoff                    # TUI（stdout が TTY でないときは表を出す）
lsoff 8080               # ポート 8080 を掴んでいるプロセスを表示
lsoff 3000-3010          # ポート範囲（両端を含む）のプロセスを表示
lsoff 3000,5173,8080     # 複数ポートのプロセスを表示
lsoff nginx              # 名前・パス・PID・cmdline・プロジェクト・サービス名などで検索
lsoff -q "node 8080"     # 空白区切りは AND
lsoff -t                 # TCP だけ（TUI）
lsoff -p                 # PID が不明な行を隠す
lsoff -e                 # loopback 以外に bind された行だけ表示
lsoff -u 53              # UDP の 53 番
lsoff --json nginx       # 検索結果を JSON で
lsoff -k 8080            # そのポートのプロセスを終了（確認あり）
lsoff -k 3000-3010       # ポート範囲のプロセスを終了（確認あり）
lsoff -k -y 8080         # 確認なし（パイプ経由では必須）
lsoff -h
lsoff -v
```

ポート指定時の出力例:

```
PROTO  PORT  ADDRESS      PID    PROJECT  PROCESS  PATH                 CMD                   CWD
tcp    8080  127.0.0.1    41233  lsoff    node     /usr/local/bin/node  /usr/local/bin/node   ~/mywork/lsoff
```

ポート引数には単一ポートのほか、カンマ区切りのリストや両端を含む範囲（`3000-3010`、`3000,5173,8080`。各ポートは 0〜65535）を指定できます。英字を含む引数はこれまでどおり検索語として扱います。`3000-3010` のような文字列そのものを検索したい場合は `-q`（例: `lsoff -q 3000-3010`）を使ってください。終了コードは 1 件以上一致すれば 0（一致した行だけを表示）、一致しなければ 1、ポート指定の書式が不正なら 2 です。`-k` では、対象プロセスが指定外のポートでも待ち受けている場合の通知、終了できるプロセスに混ざった PID 不明行（Docker コンテナや所有者不明）をスキップする通知、同一 PID の行でプロセス識別子が食い違う場合の拒否通知（その PID は終了せず終了コード 1）を終了前に stderr へ出します。

区切りの前後に空白を入れる場合は、`lsoff "3000 - 3010, 8080"` のように引数全体を引用符で囲んでください。区切りのない `"3000 8080"` は AND 検索です。

`-k` は同じポートでもフィルターで隠れた別のアドレスを知らせます。PID の起動時刻の矛盾はフィルター前の一覧で調べます。CLI と TUI は終了直前に、対象プロセスが選択したソケットを持っているか再確認します。複数行が一致する場合は PID ごとに確認可能な代表ソケットを一つ選びます。所有権が確認できない場合は終了を拒否します。Unix でプロセス自体がすでに終了していれば成功扱いです。確認中の権限エラーなどは失敗として報告します。

### TUI

| 操作 | 動作 |
|------|------|
| `?` | キー一覧を開く・閉じる（`↑` / `↓`、`pgup` / `pgdn` でスクロール） |
| `/` / `Search:` をクリック / `ctrl+f` | 検索（ポート・PID・名前・プロジェクト・パス・cmdline。空白は AND） |
| 検索中の `enter` | 検索を確定して一覧に戻る |
| `↑` / `↓` / `j` / `k` / `ctrl+p` / `ctrl+n` / クリック / ホイール | 移動・選択（検索中も可） |
| `ctrl+u` / `ctrl+d` / `pgup` / `pgdn` | 1 ページ上 / 下へ移動（検索中も可） |
| `g` / `G` / `home` / `end` | 先頭 / 末尾の行へ移動 |
| ヘッダークリック | その列でソート（もう一度で降順） |
| `s` / `S` | ソート列を切り替え / 昇降順 |
| `p` | PID が不明な行を隠す（切り替え） |
| `4` | IPv4 の行だけ表示（もう一度で解除） |
| `6` | IPv6 の行だけ表示（もう一度で解除） |
| `e` | loopback 以外に bind された行だけ表示（切り替え、`!` が目印） |
| `y` | 選択中の `addr:port` をコピー |
| `o` | 選択中の TCP リスナーをブラウザで開く |
| `a` | 2 秒ごとの自動更新（切り替え） |
| `enter` / `space` / `▸` をクリック | グループ内のソケットを展開・折りたたみ |
| `h` / `l` / `←` / `→` | 折りたたみ / 展開 |
| `esc` / `ctrl+c` | 検索をクリア |
| `r` / `ctrl+r` | 今すぐ再読み込み |
| `x` | 選択中プロセスを終了（確認あり） |
| `q` / `ctrl+c` | 終了（検索中以外） |

TUI では `tcp` を緑、`udp` をアンバーで色分けします。選択中の行は背景色が優先されます。CLI の表はスクリプト向けのため着色しません。プロセス名、cmdline、パスは端末向けに制御文字と ANSI/OSC を除去します。JSON は元の文字列を保持します。

同じプロセスまたは Docker コンテナで、プロトコルとホスト側ポートが同じソケット（例えば IPv4 + IPv6）は、最初 `▸` と `+N` で折りたたみます。`enter` で展開すると小さなツリーになります。先頭は `▾`、最後の子は `└─`、それ以外の子は `├─` です。ソケットが 2 つのときは子は `└─` だけ、3 つ以上のときは `├─`、…、`└─` と並びます。ポートやプロトコルが異なるものは別グループになり、Docker は PID の代わりにコンテナ ID でグループを区別します。

`4` と `6` のフィルターはどちらか一方を選べます。もう一方のキーで切り替わり、同じキーをもう一度押すと両方の表示に戻ります。

TUI では、loopback 以外に bind された行の `ADDRESS` 列の末尾に赤い `!` を表示します。折りたたまれたグループでは、含まれるソケットのいずれかが非 loopback なら `!` が付きます。`e`（または `lsoff -e`）はグループ化前にソケット単位で絞り込み、非 loopback の行（`any` と `specific`）だけを表示します。各行の `bind_scope` は 4 種類です：`any`（`0.0.0.0` / `::`）、`loopback`（`127.0.0.0/8`、`::1`、IPv4 射影 loopback）、`specific`（LAN やリンクローカルなど、その他の単一 IP）、`unknown`（IP ではないアドレス）。これはあくまで bind 先のアドレスであり、実際に到達可能かどうかではありません。ホストのファイアウォールが通信を遮断していることもあり、`::` が IPv4 も受け付けるかどうかは OS によって異なります。

よく使うサービス名（http, postgres, redis, vite, …）は検索でき、フッターの `SVC` に出ます。3000 番のように名前が一つに決まらないポートは検索エイリアスのみです。echo / chargen などの歴史的ポートは入れていません。JSON には常に `"bind_scope"` が含まれ、表示名があるときは `"service"` も付きます。

TUI の詳細欄には `UP` 行もあり、プロセスの稼働時間とローカル時刻での起動時刻を表示します（不明な場合や Docker 行では `-` になります）。JSON には UTC の RFC3339 形式で `"start_time"` が含まれ、起動時刻が不明な場合（権限不足や Docker 行など）は省略されます。Linux ではシステムのブート時刻（`/proc/stat` の `btime`）から計算するため、精度はおおよそ 1 秒程度です。

`o` を押すと、選択中の TCP リスナーを既定のブラウザで開きます（折りたたまれたグループでは `y` と同じく代表ソケットを開きます）。ワイルドカードアドレスは `localhost` ではなく `0.0.0.0` を `127.0.0.1`、`::` を `[::1]` として開くため、同じポートを IPv4 と IPv6 で別プロセスが使っていても取り違えません。ポート `443` と `8443` だけ `https://`、それ以外は `http://` を使います。UDP リスナーとリンクローカル IPv6 アドレス（`fe80::/10`）は開けません。起動には macOS では `open`、Linux やその他の Unix では `xdg-open`、Windows では `ShellExecute` を使います。SSH 経由やデスクトップ環境がない場合は失敗し、エラーをステータス行に表示します。

詳細欄の `BIND` にはポート付きアドレスと bind の範囲を表示します。折りたたみ時のアドレスは代表ソケットのものです。検索は表示幅を超えても全文を使います。

`x` の確認中は PID、対象ソケット、プロジェクト、作業ディレクトリ、稼働時間、ほかのソケットの件数と表示できる範囲のアドレスを確認できます。確認欄が収まらない場合は端末を広げるか `esc` でキャンセルしてください。終了処理中に `q` / `ctrl+c` を押すと、成功後に閉じます。失敗した場合はエラーを表示して操作に戻ります。

`x` のあとに `y` で実行、`n` または `esc` でキャンセルします。kill は一覧時のプロセスと同一かを検証します。Linux は `pidfd_open`（fd が PID 番号ではなくそのプロセスを指す）、macOS は `pbi_start_tvsec` / `usec` を確認してから signal、Windows は開いたハンドルの `CreationTime` です。Unix ではまず SIGTERM、2 秒残っていたら同じプロセスへ SIGKILL です。Windows は `TerminateProcess` です。pid 1 と自身は殺しません。

CLI の `-k` も同じです。同じ PID が複数ポートや IPv4/IPv6 で重複していても一度だけ終了します。パイプから呼ぶときは誤爆防止のため `-y` が必要です。

## 制限

- **macOS の kill は atomic ではない。** pidfd 相当がない。`pbi_start_tvsec` / `usec` を `kill(2)` の直前に再確認するが、その隙間で PID が再利用される余地は残る。Linux の pidfd と Windows のプロセスハンドルにはこの隙間がない。
- **Windows の cmdline / cwd** は `NtQueryInformationProcess` を使う。Microsoft は内部 API であり将来変わり得ると説明している。64-bit ビルドは WOW64（32-bit）プロセスの文字列を 32-bit PEB から読む。`ProcessCommandLineInformation` は *呼び出し側* のポインタ幅で解釈し、取れなければ対象の bitness で PEB の `CommandLine` にフォールバックする。32-bit の lsoff から 64-bit プロセスの cmdline / cwd は取れない。
- **バージョン** は `go build` 時に埋め込まれる。`lsoff -v` が `main.go` と違うときはビルドし直す。

## OS ごとの取得方法

一覧の取得には外部コマンド（`lsof` / `ss` / `netstat`）を使いません。TUI の `o` でブラウザを開くときだけ、OS のオープナー（macOS は `open`、Linux やその他の Unix は `xdg-open`、Windows は `ShellExecute`）を使います。

| OS | API |
|----|-----|
| Linux | `/proc/net/{tcp,tcp6,udp,udp6}`、`/proc/<pid>/{fd,cmdline,cwd}` |
| macOS | `sysctl net.inet.{tcp,udp}.pcblist64`（全リスナー）、`libproc`（所有プロセスと cwd）、`sysctl kern.procargs2` |
| Windows | IP Helper、`QueryFullProcessImageName`、`NtQueryInformationProcess`（cmdline と cwd） |

権限のないプロセスは PID やパス、cmdline が空になることがあります。その場合は root / Administrator で実行してください。

Docker の公開ポートにも対応しています。Unix ソケット経由でローカルの Docker Engine API から公開ポート情報を取得し、OS から取得した一覧に追加します。`DOCKER_HOST` が `unix://` のソケットを指している場合は、そのソケットだけを使います。それ以外の場合は `/var/run/docker.sock`、`$XDG_RUNTIME_DIR/docker.sock`（rootless Docker）、`~/.docker/run/docker.sock`（Docker Desktop）の順に試し、最初に応答したものを使います。`DOCKER_HOST` がそれ以外の値（`tcp://`、`ssh://`、`npipe://` など）の場合は、リモートの Engine の公開ポートはこのホストのリスナーではないため、Docker の情報は取得しません。Colima、OrbStack、Rancher Desktop、Podman などのランタイムは、`DOCKER_HOST` にその `unix://` ソケットを指定すれば使えます。実行ユーザーには、ソケットへのアクセス権が必要です。Docker がない場合や、使えるソケットがない場合、API が失敗した場合も、通常のプロセス一覧は表示します。公開ポート情報は、コンテナがホスト側のソケットを所有していることを示すものではありません。

Docker の行は `PROCESS` に `docker:grafana` のようなコンテナ名を表示し、TUI の詳細欄にはコンテナ側のポートとプロトコル、コンテナ ID を表示します。PID を持たないため、`p` / `-p` で非表示になり、`x` / `-k` でコンテナを停止することはできません。Docker の行も公開先のホスト IP で `bind_scope` を判定します（既定では全インターフェース公開です）。Linux では Docker が独自の iptables / nftables ルールで公開ポートを転送するため、`ufw` のルールではフィルタされず、Docker 行の `any` は実際にネットワークから到達できることが多いです（[Docker のパケットフィルタとファイアウォール](https://docs.docker.com/engine/network/packet-filtering-firewalls/) を参照）。

Docker Desktop の共有バックエンドと `docker-proxy` は終了対象から除外します。公開先と一致する転送プロセスは Docker 行にまとめます。Docker API が使えない場合や `-p` 指定時も、識別できた転送プロセスは終了しません。

UDP に LISTEN 状態はありません。Linux と macOS ではリモート未接続でポートに bind されたソケットを表示します。Windows の IP Helper では接続先の有無が分からないため、接続済みのクライアントを含むホストの UDP 行を `udp?` と表示します。JSON は `"proto": "udp"` に `"udp_unverified": true` を追加します。`x` と `-k` はこの行だけを根拠にプロセスを終了しません。`-y` でも同じです。同じ PID の TCP リスナーが指定条件に一致する場合は、TCP を根拠に終了でき、そのプロセスの UDP ソケットも閉じます。拒否された PID がある場合の CLI 終了コードは 1 です。ほかの終了可能な PID は処理します。

## ライセンス

MIT
