# doh-lookup

公開リゾルバ（**Cloudflare** または **Google**）へ **DoH（DNS over HTTPS）**で
問い合わせ、ドメインの DNS レコードを収集する CLI 兼ローカル MCP サーバー。

`dig` は OS/設定のリゾルバへ UDP/53 で問い合わせるため、調査クエリが通常のトラフィックに
埋没し、組織リゾルバのキャッシュやログを汚染する。**doh-lookup** は公開リゾルバへ
**帯域外・HTTPS/443** で問い合わせ、すべての結果に**どのリゾルバ／エンドポイントが応答したか**と
**DNSSEC の AD フラグ**を明記する。これにより調査は通常 DNS と明示的に区別可能となり、監査証跡が
残り、自組織の DNS 基盤には一切触れない。

[`asn-lookup`](https://github.com/nlink-jp/asn-lookup)（帰属）・
[`abuse-lookup`](https://github.com/nlink-jp/abuse-lookup)（評判）・
[`whois-lookup`](https://github.com/nlink-jp/whois-lookup)（登録情報）・
[`tor-exit-lookup`](https://github.com/nlink-jp/tor-exit-lookup)（Tor exit 判定）の
**DNS 解決版**の姉妹ツール。**credential ゼロ・サードパーティ製の依存なし。**

## インストール

```bash
# Homebrew（nlink-jp tap; prebuilt・Developer ID 署名 + notarized・arm64 macOS）
brew install nlink-jp/tap/doh-lookup

# ソースから（Go 1.27.4+）
make build      # → dist/doh-lookup
```

## 使い方

```bash
# 正引き — 既定プロファイル（A/AAAA/MX/TXT/NS/SOA/CAA）を一括取得
doh-lookup lookup example.com

# レコード種別を絞る
doh-lookup lookup --type A,MX example.com

# アンダースコア始まりのサービスラベルも引ける（DMARC / DKIM / SRV / TLSA）
doh-lookup lookup --type TXT _dmarc.example.com
doh-lookup lookup --type SRV _sip._tcp.example.com

# 逆引き（PTR）— IP を渡す
doh-lookup lookup 8.8.8.8

# リゾルバを選択（既定: cloudflare）
doh-lookup lookup --provider google example.com

# JSON 出力（複数ターゲットは JSONL）。bulk は引数・--input・stdin で
doh-lookup lookup --json example.com
printf 'example.com\ncloudflare.com\n' | doh-lookup lookup --type A --json
doh-lookup lookup --input targets.txt

# リゾルバ生 JSON を含める／キャッシュをバイパス
doh-lookup lookup --raw example.com
doh-lookup lookup --refresh example.com

# キャッシュ管理
doh-lookup cache status
doh-lookup cache clear
```

実行例:

```
$ doh-lookup lookup example.com
example.com  [forward, NOERROR, DNSSEC:validated]  via cloudflare (https://cloudflare-dns.com/dns-query)
  A      example.com                    201    104.20.23.154
  AAAA   example.com                    43     2606:4700:10::6814:179a
  MX     example.com                    300    0 .
  TXT    example.com                    300    "v=spf1 -all"
  NS     example.com                    86400  hera.ns.cloudflare.com.
  SOA    example.com                    1800   elliott.ns.cloudflare.com. dns.cloudflare.com. ...
```

### 終了コード（`lookup`）

| コード | 意味 |
|------|---------|
| `0`  | 1 つ以上のターゲットが解決 |
| `1`  | 全ターゲットが NXDOMAIN（存在しない） |
| `2`  | エラー（不正入力・ネットワーク障害 …） |

## MCP サーバー

サーバーは、プロトコルの新旧両方の時代を話します。2026-07-28 版（`server/discover` で探るクライアント）と、
それより前の `initialize` の握手（2025-11-25・2025-06-18・2024-11-05）です。パイプで流し込んだ要求には、
入力の終わりで終了する前にすべて答えます。

```bash
doh-lookup mcp   # stdio JSON-RPC 2.0
```

ツール: `lookup`（ドメインまたは IP）・`cache_status`・`get_usage`。まず
`get_usage` を呼んで全リファレンスとエラー回復表を取得すること。エラーは構造化
JSON（`{code, message, details}`）。引数の誤りは `invalid_arguments`（または
`missing_argument`）で、`details.argument` に引数の名前が入る。DoH の問い合わせの失敗は `network_error`。

**引数は厳格に検査されます.** ツールが宣言していない引数を含む呼び出しは
`invalid_arguments` で失敗し、その名前を挙げます（`types` のつもりで `type` を
渡した場合は `unknown argument "type"`）。知らない `provider` やレコードの型も、
問い合わせを送る前に同じく断ります。従来は無視して実行して
いたため、`types` の綴り間違いは設定プロファイルの結果を「要求したレコード型」
として返していました。型が違う引数も同様に拒否されます。引数のデコードより前には
何も実行しないので、拒否された呼び出しは DNS クエリを送りません。引数をまったく
渡さない呼び出しは従来どおり「引数なし」として扱われます。

登録例（Claude Code）:

```json
{
  "mcpServers": {
    "doh-lookup": { "command": "doh-lookup", "args": ["mcp"] }
  }
}
```

## 設定

任意。[`config.example.toml`](config.example.toml) を
`~/.config/doh-lookup/config.toml` にコピーする。優先順位は
**フラグ > 環境変数 > ファイル > 既定**。credential 不要。

| 設定 | TOML | 環境変数 | 既定 |
|---------|------|-----|---------|
| プロバイダ | `[provider] default` | `DOH_LOOKUP_PROVIDER` | `cloudflare` |
| Cloudflare エンドポイント | `[provider] cloudflare_url` | `DOH_LOOKUP_CLOUDFLARE_URL` | `https://cloudflare-dns.com/dns-query` |
| Google エンドポイント | `[provider] google_url` | `DOH_LOOKUP_GOOGLE_URL` | `https://dns.google/resolve` |
| 既定プロファイル | `[query] profile` | `DOH_LOOKUP_PROFILE` | `A,AAAA,MX,TXT,NS,SOA,CAA` |
| ECS 抑止 | `[query] suppress_ecs` | `DOH_LOOKUP_SUPPRESS_ECS` | `true` |
| キャッシュ TTL フロア | `[cache] ttl_floor_seconds` | `DOH_LOOKUP_CACHE_TTL_FLOOR_SECONDS` | `60` |
| キャッシュディレクトリ | `[cache] dir` | `DOH_LOOKUP_CACHE_DIR` | `~/.cache/doh-lookup` |
| ネットワークタイムアウト | `[network] timeout_seconds` | `DOH_LOOKUP_TIMEOUT_SECONDS` | `10` |

使えない値（知らないプロバイダ、プロファイルの知らないレコード型、空のプロファイル、正の数でないタイムアウト）は、
それを使わない呼び出しであっても、問い合わせ・`cache`・`mcp` のどのコマンドも起動の時点で、設定の名前を挙げて
exit 2 で止めます。設定はそれぞれ読む場所で検査するので、ファイルの誤った値は、環境変数が上書きする場合でも断ります。プロバイダ名とレコード型は大文字小文字を問わず、前後の空白も無視します。

## 「見分けがつく」を保つ仕組み

- **帯域外・HTTPS 経由。** クエリはローカルリゾルバではなく `1.1.1.1` / `8.8.8.8` の
  443 へ向かい、ネットワーク層でブラウジング DNS と分離可能。
- **すべての結果に来歴。** リゾルバ名とエンドポイント URL を常に報告し、調査を
  匿名でなく監査可能にする。
- **DNSSEC AD を報告。** `authenticated` フラグはリゾルバが応答チェーンを検証したかを
  示す（AD を意味あるものにするため DO ビットを要求する。署名自体の検証は行わない）。
- **ECS を既定で抑止。** リゾルバに EDNS Client Subnet を転送しないよう要求し、
  調査元ネットワークを権威サーバーへ漏らさない。

## 注記

- **DNSSEC:** `authenticated: true` は「リゾルバがチェーンを検証した」の意で、
  doh-lookup が署名を検証したわけではない。独立検証（RFC 8484 wireformat + 暗号）は
  v2 候補。
- **レート制限:** 公開 DoH には IP 単位のソフト制限がある。応答は DNS TTL を尊重して
  （フロア付きで）キャッシュされ、bulk は礼儀正しくペーシングする（積極リトライなし）。

## 開発

```bash
make build      # → dist/doh-lookup（`go build` を直接使わない）
make test       # オフラインの単体/結合テスト（HTTP はモック）
make e2e        # 実 Cloudflare/Google DoH への live E2E（ネットワーク必須）
make check      # lint + test + build-all
```

Go 1.27.4+。標準ライブラリと、同じ規則で書かれた組織の共通モジュール
[nlink-jp/mcp](https://github.com/nlink-jp/mcp)（MCP のプロトコル）と
[nlink-jp/mcptool](https://github.com/nlink-jp/mcptool)（引数の読み取り・構造化されたエラー・起動）だけを使います。アーキテクチャは [AGENTS.md](AGENTS.md) を参照。

## ライセンス

MIT — [LICENSE](LICENSE) を参照。
