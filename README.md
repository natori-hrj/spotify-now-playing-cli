# spotify-now-playing-cli

Spotifyで現在再生中の曲をターミナルに表示するCLIツール

## 機能

- 現在再生中の曲のタイトル・アーティスト・アルバムを表示
- 再生状態（再生中 / 一時停止）の表示
- 曲の進捗バー表示
- ウォッチモード（`--watch`）でリアルタイム更新
- 再生履歴の表示（`--history`）
- WezTermペインにアルバムアート付きミニプレイヤーを常駐表示

## セットアップ

### 1. Spotify Developer Appの作成

1. [Spotify Developer Dashboard](https://developer.spotify.com/dashboard) でアプリを作成
2. Redirect URI に `http://127.0.0.1:8888/callback` を追加
3. Client ID と Client Secret を取得

### 2. 環境変数の設定

```bash
cp .env.example .env
```

`.env` を編集して Client ID と Client Secret を設定:

```
SPOTIFY_CLIENT_ID=your_client_id_here
SPOTIFY_CLIENT_SECRET=your_client_secret_here
```

### 3. ビルド

```bash
go build -o spotify-now .
```

### 4. 認証

```bash
./spotify-now login
```

ブラウザが開き、Spotifyアカウントでの認証を求められます。認証後、トークンが `~/.config/spotify-now-playing/token.json` に保存されます。

## 使い方

### 現在再生中の曲を表示

```bash
./spotify-now
```

```
▶ 再生中
♪ Bohemian Rhapsody
  Queen
  A Night at the Opera
  2:15 [===============---------------] 5:55
```

### ウォッチモード

5秒間隔で自動更新:

```bash
./spotify-now --watch
```

### 再生履歴

```bash
./spotify-now --history
./spotify-now --history --limit 10
```

### WezTermプレイヤーモード

WezTermの上部ペインにアルバムアート付きミニプレイヤーを常駐表示します。下のペインで通常作業を続けられます。

```bash
./spotify-now player
```

```
┌──────────────────────────────────────────┐
│ [Album Art]  ▶ Bohemian Rhapsody         │
│                Queen                     │
│                A Night at the Opera      │
│                2:15 ████████░░░░░░░ 5:55 │
├──────────────────────────────────────────┤
│ $ 通常の作業スペース                       │
│ $                                        │
└──────────────────────────────────────────┘
```

上部ペインを閉じるには、ペインにフォーカスして `Ctrl+C` を押してください。

> **Note:** WezTermが必要です。iTerm2 inline image protocolでアルバムアートを表示します。

## 技術スタック

- Go
- [cobra](https://github.com/spf13/cobra) - CLIフレームワーク
- [godotenv](https://github.com/joho/godotenv) - 環境変数管理
- [golang.org/x/oauth2](https://pkg.go.dev/golang.org/x/oauth2) - OAuth2.0認証
- [rasterm](https://github.com/BourgeoisBear/rasterm) - ターミナル画像表示

## ライセンス

MIT
