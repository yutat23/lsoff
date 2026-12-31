# Changelog

[English](CHANGELOG.md) | [日本語](CHANGELOG.ja.md)

このプロジェクトの主な変更はこのファイルに記録します。

形式は [Keep a Changelog](https://keepachangelog.com/ja/1.1.0/) に従い、バージョンは [Semantic Versioning](https://semver.org/lang/ja/) です。

## [Unreleased]

### Changed

- Homebrew の配布元を公式の [`homebrew/core`](https://formulae.brew.sh/formula/lsoff) に移行した。`brew install lsoff` だけでインストールできる。`yutat23/tap` からインストール済みの場合は、`brew update` で更新元が切り替わる。

## [0.1.8] - 2026-12-28

### Changed

- TUI: プロセス名の表示に必要な幅を確保したうえで、端末の余白に合わせて `ADDRESS` 列を広げ、長い IPv6 アドレスの省略を減らした。[@moonfruit](https://github.com/moonfruit) さんの貢献に感謝します（[#6](https://github.com/yutat23/lsoff/pull/6)）。

## [0.1.7] - 2026-12-19

### Added

- CLI: loopback 以外に bind されたリスナー（`any` と `specific`）だけを表示する `-e` / `--non-loopback` フラグを追加し、JSON の全行に `"bind_scope"`（`any` / `loopback` / `specific` / `unknown`）を含めるようにした。`-p` と同じ表示フィルタのため、結果が空でも終了コードは 0（ポートや検索語が一致しない場合は 1）になり、`-k` の対象も絞り込める。
- TUI: `e` キーで非 loopback フィルタを切り替えられるようにした（`lsoff -e` で有効な状態から起動でき、タイトルに `non-loopback` を表示する。グループ化前にソケット単位で絞り込む）。非 loopback の行、およびそれを含む折りたたみグループでは `ADDRESS` 列の末尾に赤い `!` を表示する。
- TUI: `o` キーで選択中の TCP リスナーを既定のブラウザで開けるようにした（`0.0.0.0` は `127.0.0.1`、`::` は `[::1]` として開き、ポート 443 / 8443 は `https`、それ以外は `http` を使用。UDP とリンクローカル IPv6 は拒否する）。macOS では `open`、Linux / Unix では `xdg-open`、Windows では `ShellExecute` を使う。
- TUI / JSON: プロセスの起動時刻と稼働時間を表示するようにした。TUI の詳細欄に `UP` 行を追加し（稼働時間とローカル時刻での起動時刻、不明な場合や Docker 行では `-`）、JSON 出力に `"start_time"`（UTC の RFC3339、不明時は省略）を含める。Linux では `/proc/stat` の `btime` と `AT_CLKTCK` から算出するため、精度はおおよそ 1 秒程度。
- CLI: カンマ区切りの複数ポートと両端を含むポート範囲をコマンドラインで指定できるようにした（`lsoff 3000-3010`、`lsoff 3000,5173,8080`、`lsoff -k 3000-3010` など）。1 件以上一致すれば終了コード 0、一致しなければ 1、書式不正なら 2 を返し、英字を含む引数は従来どおり検索語として扱う（`3000-3010` のような文字列の検索には `-q` を使う）。`-k` では対象プロセスが一致行以外のポートでも待ち受けている場合の通知、終了可能行に混ざった PID 不明行のスキップ通知、同一 PID 間でプロセス識別子が食い違う場合の拒否を追加した。

### Fixed

- Docker Desktop の共有バックエンドと docker-proxy を終了対象から除外。終了前にソケット所有者とプロセス識別子を再確認し、確認に失敗した場合はエラーを報告する。
- macOS で先頭の引数が空の場合に環境変数がコマンドラインに混入する問題を修正。
- Windows の接続状態が不明な UDP 行を `udp?` と表示し、JSON に `udp_unverified` を追加。この行だけでプロセスを終了する操作を拒否する。
- TUI の確認中に PID とほかのソケットを表示し、終了処理中の重複操作と早期終了を防止。`?` でヘルプを表示し、`BIND` にアドレスと bind 範囲を表示する。長い検索語の切り捨てを解消し、グループのソート時のメモリ確保を削減。
- CLI でポート指定の区切り前後の空白に対応。フィルターで隠れた同一ポートの別アドレスも終了前に通知する。

## [0.1.6] - 2026-11-13

### Changed

- Docker: Engine のソケットを `/var/run/docker.sock` 固定で探すのをやめた。`DOCKER_HOST` が `unix://` のソケットならそれだけを使い、未設定なら `/var/run/docker.sock`、`$XDG_RUNTIME_DIR/docker.sock`（rootless Docker）、`~/.docker/run/docker.sock`（Docker Desktop）の順に、合計 750 ms の範囲で試す。`DOCKER_HOST` がそれ以外（`tcp://`、`ssh://` など）の場合は、リモートの Engine の公開ポートはこのホストのリスナーではないため、Docker の情報は取得しない。

### Fixed

- macOS: IPv4 も受け付ける IPv6 ワイルドカードのリスナー（`rapportd` などのデュアルスタックのソケット）が、`::` ではなく `0.0.0.0` と表示されていた。TUI の `6` フィルターで消え、`y` でコピーされるアドレスも違っていた。`lsof` や Linux と同じく `::` と表示するようにした。
- TUI: kill の確認ダイアログを開いている間に一覧の再読み込みが完了すると、選択が別の行へ移り、`y` で `x` を押したときとは別のプロセスを kill することがあった。確認ダイアログは開いた時点のプロセスを保持するようにした。
- TUI: Docker の行の詳細欄で、`PORT` と `ID` の行が `SVC` や `SRC` のように左端から始まらず、空白 12 桁ぶん右にずれていた。
- Docker: TUI で Docker の行に `x` を押したときや、コンテナだけが公開しているポートに `lsoff -k` を実行したときに、役に立たない `try as root` を案内していた。コンテナ名を示して `docker stop` を案内するようにした。
- CLI: `lsoff -h` の TUI のキー一覧が実装より古くなっていた。`4` / `6`、`ctrl+u` / `ctrl+d`、`ctrl+f`、`g` / `G` など、抜けていたキーを載せた。README のキー表にも同じ別名を追記した。
- Linux: 一覧を取得してから kill するまでの間に終了していたプロセスを kill すると、macOS のように成功扱いにならず `no such process` というエラーになっていた。PID が別のプロセスに再利用されている場合は、これまでどおり拒否する。
- TUI: kill 後の再読み込みが終わるとすぐに `killed pid N` がソケット数の表示で上書きされ、一瞬しか見えなかった。再読み込みの完了では、操作の結果（`killed pid N`、`copied …`、`auto-refresh on`）を上書きしないようにした。ステータス行がソケット数を表示しているときは、これまでどおり更新する。
- TUI: 行が 1 ページ分あるときに kill の確認ボックスを開くと、画面が端末の高さより 1 行長くなり、開いている間タイトル行が上に押し出されていた。
- TUI: 検索文字列が長いと検索行が端末の幅を超え（80 桁の端末に 80 文字で 89 桁）、折り返してその下の行がすべてずれ、マウスクリックの行判定も合わなくなっていた。
- TUI: kill やコピーの失敗が次の再読み込みの成功で消され、自動更新が有効だと 2 秒以内に見えなくなっていた。操作のエラーは、次の操作の結果が表示されるまで残すようにした。一覧取得のエラーは、これまでどおり次の再読み込みの成功で消える。
- TUI: Docker の行の詳細欄で、`PORT` と `ID` の行がコンテナのプロトコルと ID を、`PATH` / `CMD` / `CWD` のような端末向けの無害化をせずに表示していた。
- TUI: 約 74 桁より狭い端末では、タイトル行・ヘッダー・各行が端末の幅を超えて折り返し、その下の行とマウスクリックの行判定がずれていた。27 桁未満ではショートカットの行も複数行に折り返していた。12 桁以上であれば、端末の右端で `…` を付けて切り詰めるようにした。74 桁以上での表示は変わらない。

## [0.1.5] - 2026-09-09

### Added

- Docker: `/var/run/docker.sock` 経由でローカルの Docker Engine API から TCP/UDP の公開ポート情報を取得し、ホストのリスナー一覧に追加。`PROCESS` にコンテナ名、TUI の詳細欄にコンテナ側のポート・プロトコルとコンテナ ID を表示する。
- TUI: `4` / `6` で IPv4 または IPv6 の行だけ表示するフィルタを追加。同じキーをもう一度押すと解除する。
- TUI: `ctrl+u` / `ctrl+d` で 1 ページ上 / 下へ移動できるようにした。検索中も利用できる。

### Changed

- TUI: プロセスまたは Docker コンテナ、プロトコル、ホスト側ポートを単位にグループ化するようにした。同じグループの IPv4/IPv6 の行はまとめて展開でき、ポートやプロトコルが異なるものは別グループになる。

### Fixed

- macOS: root なしで実行すると、他ユーザー（`sshd` や `kdc`、`screensharingd` などの root デーモン）のリスナーが一覧から丸ごと消えていた。`sysctl net.inet.{tcp,udp}.pcblist64` で全リスニングソケットを列挙し、プロセスを覗けない行は Linux と同様に PID / PROCESS を `-` で表示するようにした。
- macOS: 既に終了したプロセスを kill すると、成功扱いにならず `proc_pidinfo bsdinfo: 0` というエラーになっていた（Linux とは挙動が違っていた）。
- TUI: 詳細欄の PATH 行が端末幅で切り詰められておらず、長い macOS のアプリパスで折り返してフッターがずれていた。
- TUI と CLI の表: 全角文字（日本語のプロジェクト名やプロセス名）を含むと、その右側の列がずれていた。表示幅でパディングするようにした。
- TUI: 自動更新を off → on と切り替えるたびに更新ループが 1 本増え、更新間隔がどんどん短くなっていた。
- TUI: PID 不明の行が同じアドレス・ポートに 2 つあると（Linux で root なし、`SO_REUSEPORT` のリスナーなど）、片方が 2 回表示されもう片方が消えていた。
- CLI: `lsoff 65536` のように 0-65535 に収まらない数値を検索語として扱っていたのをやめ、不正なポートとしてエラーにした。
- CLI: `-k` の結果を PID ごとに報告するようにした（`killed pid N` または `pid N: error`）。1 つの PID で失敗しても、kill できた分が隠れない。
- Windows: サイズ問い合わせと取得の間にソケット表が増えると一覧全体が失敗していたのを、再取得するようにした。
- Linux: `/proc/net` のアドレス解釈をビッグエンディアン環境でも正しくした。

## [0.1.4] - 2026-08-25

### Added

- PID が不明な行（`PID <= 0`）を隠す機能を追加（TUI の `p` キーまたは `-p` / `--pid` フラグ）。`-t` / `-u` と同じ表示フィルタなので、0 件でもエラーにはせず、空の表または `[]` を返す。

### Changed

- TUI でグループを展開したとき、子ソケットをツリー表示にした。先頭は `▾`、最後以外の子は `├─`、最後の子は `└─`。マーク列の幅は固定なので、どの行でも列がヘッダーと揃う。
- TUI フッターを `a auto-refresh` と `r reload` に変更（`r` はこれまでバーに出ていなかった）。

## [0.1.3] - 2026-08-16

### Changed

- TUI 下部のショートカットを、キー色とセパレータだけ残した控えめな表示にし、フッターの上にラインを引いた。

## [0.1.2] - 2026-08-16

### Changed

- TUI ヘルプの `enter fold` を `enter expand` に変えた。

### Added

- リリース時に Homebrew tap の formula を更新するようにした。

## [0.1.1] - 2026-08-15

### Changed

- TUI の移動に矢印キーに加えて `j` / `k` を使えるようにした。
- TUI の kill を `k` から `x` に変更し、`k` を上移動に使った。

## [0.1.0] - 2026-08-14

### Added

- 初回リリース。Windows / Linux / macOS で LISTEN 中の TCP/UDP ポートを一覧し、TUI と任意の kill を提供する。

[Unreleased]: https://github.com/yutat23/lsoff/compare/v0.1.8...HEAD
[0.1.8]: https://github.com/yutat23/lsoff/compare/v0.1.7...v0.1.8
[0.1.7]: https://github.com/yutat23/lsoff/compare/v0.1.6...v0.1.7
[0.1.6]: https://github.com/yutat23/lsoff/compare/v0.1.5...v0.1.6
[0.1.5]: https://github.com/yutat23/lsoff/compare/v0.1.4...v0.1.5
[0.1.4]: https://github.com/yutat23/lsoff/compare/v0.1.3...v0.1.4
[0.1.3]: https://github.com/yutat23/lsoff/compare/v0.1.2...v0.1.3
[0.1.2]: https://github.com/yutat23/lsoff/compare/v0.1.1...v0.1.2
[0.1.1]: https://github.com/yutat23/lsoff/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/yutat23/lsoff/releases/tag/v0.1.0
