# claude-quota-client

Claudeの使用率(直近5時間と7日間)を、ステータスバーの [ironbar](https://github.com/JakeStanger/ironbar) に表示するツールです。

## 必要なもの

- Linux、Nix、ironbar
- Claude Codeでログイン済みであること(`~/.claude/.credentials.json` のログイン情報を使います)

環境変数 `CLAUDE_CODE_OAUTH_TOKEN` があれば、そちらを優先します。

## 認証情報の扱い

アクセストークンは、環境変数または `~/.claude/.credentials.json` から読み取ります。使用率を取得する `HTTPS` リクエストの `Authorization` ヘッダーにだけ使い、認証情報ファイルへは書き込みません。送信先は `https://api.anthropic.com/api/oauth/usage` です。

## インストール

```sh
git clone https://github.com/sh-sunfaded/claude-quota-client
cd claude-quota-client
nix-build -E 'with (import <nixpkgs> {}); callPackage ./default.nix {}'
nix profile add ./result
```

## コマンド

| コマンド | 出力 |
| --- | --- |
| `claude-quota-monitor` | `CLAUDE 42%`(5時間か7日間のどちらか) |
| `claude-quota-monitor --mode 5h` | 5時間の使用率だけ |
| `claude-quota-monitor --mode 7d` | 7日間の使用率だけ |
| `claude-quota-toggle` | 1行目の表示を5時間と7日間で切り替え |

取得に失敗すると `CLAUDE:ERR` と表示します。

## ironbarの設定例

5分ごとに更新し、クリックすると両方の使用率を表示します。`<user>` は自分のユーザー名に変えてください。

```toml
[[end]]
type = "custom"
class = "claude-quota"

  [[end.bar]]
  type = "button"
  label = "{{300000:/home/<user>/.nix-profile/bin/claude-quota-monitor}}"
  on_click = "popup:toggle"

  [[end.popup]]
  type = "box"
  orientation = "vertical"

    [[end.popup.widgets]]
    type = "label"
    label = "5h: {{300000:/home/<user>/.nix-profile/bin/claude-quota-monitor --mode 5h}}"

    [[end.popup.widgets]]
    type = "label"
    label = "7d: {{300000:/home/<user>/.nix-profile/bin/claude-quota-monitor --mode 7d}}"
```

## ライセンス

[Apache-2.0](LICENSE)
