# claude-quota-client

Claude APIのクォータ使用率を ironbar に表示するツール。

## 機能

- 5時間 / 7日のクォータ使用率をリアルタイム表示
- ironbarの custom module (button + popup) でクリック時に詳細表示
- Nix パッケージ対応

## インストール

### Nix profile

```bash
nix profile add --impure --expr 'with (import <nixpkgs> {}); callPackage https://raw.githubusercontent.com/sh-sunfaded/claude-quota-client/v0.1.0/default.nix {}'
```

### ビルドから

```bash
git clone https://github.com/sh-sunfaded/claude-quota-client
cd claude-quota-client
nix-build -E 'with (import <nixpkgs> {}); callPackage ./default.nix {}'
nix profile add ./result
```

## 設定

### 1. APIキーの設定

```bash
claude-quota-monitor  # 初回実行でブラウザが開き、認証を行う
```

### 2. ironbar設定

```toml
[[end]]
type = "custom"
class = "claude-quota"

  [[end.bar]]
  type = "button"
  label = "{{300000:/home/user/.nix-profile/bin/claude-quota-monitor}}"
  on_click = "popup:toggle"

  [[end.popup]]
  type = "box"
  orientation = "vertical"

    [[end.popup.widgets]]
    type = "label"
    label = "5h: {{300000:/home/user/.nix-profile/bin/claude-quota-monitor --mode 5h}}"

    [[end.popup.widgets]]
    type = "label"
    label = "7d: {{300000:/home/user/.nix-profile/bin/claude-quota-monitor --mode 7d}}"
```

## 使い方

- **鉄_bar上**: `CLAUDE XX%` と表示 (5時間または7日の使用率)
- **クリック**: ポップアップに `5h` と `7d` の両方を表示
- **モード切り替え**: `claude-quota-toggle` で 5h/7d を切り替え

## ライセンス

ASL 2.0
