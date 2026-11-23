# 全体アーキテクチャ設計仕様書 (`docs/architecture.md`)

## 1. 背景と根拠

Linux および Windows の両環境で動作するPDF編集デスクトップアプリを構築するにあたり、以下の技術的課題がある。
- PDFの結合・ページ削除・回転をフロントエンドのJavaScriptライブラリのみで行うと、大容量PDFでメモリ消費が増大しやすい。
- 一方、GoバックエンドでPDFページの画像ラスタライズ（プレビュー生成）を行おうとすると、`MuPDF` (`go-fitz`) や `Poppler` などの CGo / 外部Cライブラリ依存が発生し、Windows/Linux向けのビルド・配布が複雑化する。

**解決策**:
- **PDFの構造操作（結合・ページ抽出・回転・保存）**: 純Goライブラリである `pdfcpu` を用いてバックエンドで実行する。
- **PDFのページプレビュー描画**: フロントエンドの `pdfjs-dist` (PDF.js) を用い、WebView内の `<canvas>` に直接描画する。
- **PDFバイナリ供給**:
  - Wails WebView 上のカスタム URI スキーム（`wails://`）でも確実に PDF.js へバイナリを渡せるよう、フロントエンドは Wails バインディング `GetPDFBase64(sourceId)` を優先利用し、`window.go` 非存在時のプレビュー環境では Wails の `AssetServer.Middleware` が提供する `/local-pdf/{sourceId}` エンドポイント（`http.ServeFile`）へフォールバックする。
  - なお、`GetPDFBase64` 経路ではバイナリ＋Base64文字列＋デコード済み `Uint8Array` が一時的にメモリ上に併存するため、大容量PDFの連続読み込み時は `ClearSources()` / `resetAll()` および `clearPDFDocumentCache()` によって不要キャッシュを速やかに解放する設計としている。

---

## 2. コンポーネント構成とデータフロー

```mermaid
sequenceDiagram
    participant User as ユーザー
    participant FE as Frontend (Svelte / PDF.js)
    participant Wails as Wails Bridge / AssetServer
    participant BE as Backend (Go / pdfcpu)

    User->>FE: PDF追加 (ダイアログ or ファイルドロップ)
    FE->>Wails: SelectPDFs() (または OnFileDrop イベント通知)
    Wails->>BE: PDF検証 & ページ数取得 (pdfcpu)
    BE-->>FE: []SourcePDF (id, fileName, pageCount)
    opt 複数ファイル(2件以上)の場合
        FE->>User: FileOrderModal (名前順ソート / 手動並び替え / 不要除外)
        User-->>FE: 順序確定
    end
    FE->>FE: editorStore に PageItem[] を生成・追加
    FE->>Wails: GetPDFBase64(sourceId) (非Wails環境では GET /local-pdf/{sourceId})
    Wails->>BE: ReadSourceBytes / ServeFile(sourceId)
    BE-->>FE: PDF バイナリ
    FE->>FE: Canvas にサムネイル / 拡大プレビュー描画
    User->>FE: 並び替え・削除・回転・別PDF挿入・ファイル単位再配置 (Undo/Redo管理)
    User->>FE: 「PDFを出力」クリック
    FE->>Wails: ExportPDF(ExportRequest)
    Wails->>BE: 保存ダイアログ表示 & Compose() 実行
    BE-->>FE: 保存先ファイルパス (またはエラー)
```

---

## 3. インターフェース定義

### 3.1 Wails バインディング (`App` メソッド)
| メソッド名 | 引数 | 戻り値 | 役割 |
|---|---|---|---|
| `SelectPDFs()` | なし | `([]pdfcomposer.SourcePDF, error)` | OSのファイル選択ダイアログを開き、選択されたPDFを登録してメタデータを返す（ファイルドロップ時は `runtime.OnFileDrop` 経由で `pdf:files-dropped` イベントを発行） |
| `GetPDFBase64(sourceId)` | `sourceId string` | `(string, error)` | 登録済みPDFファイルのバイナリをBase64文字列として返し、カスタムURIスキーム（`wails://`）環境に依存せず `pdfjs-dist` へ `Uint8Array` を供給する |
| `ExportPDF(req)` | `req pdfcomposer.ExportRequest` | `(string, error)` | OSの保存ダイアログを開き（`req.OutputPath` が空の場合）、指定ページ順・回転角でPDFを合成出力する。キャンセル時は空文字列を返す |
| `ClearSources()` | なし | なし | バックエンドに登録された元PDFの管理情報（`sources` マップおよび `pathMap`）をすべてクリアし、内部IDカウンタを初期化する |

### 3.2 ローカルPDF配信エンドポイント
- **パス**: `GET /local-pdf/{sourceId}`（`GET` / `HEAD` のみ許可、その他のメソッドは `405 Method Not Allowed`）
- **挙動**:
  - `sourceId` に対応する登録済みローカルPDFファイルパスを `Service.GetSource(sourceId)` で解決し、`http.ServeFile`（`Cache-Control: no-store`）で返す。
  - 未登録の `sourceId` が指定された場合は `404 Not Found` を返す（任意のファイルパス読み取りを防ぐセキュリティ境界）。

### 3.3 ウィンドウサイズとディスプレイ対応
- **初期サイズ**: `1120×620`（最小 `840×560`）とし、HD（`1280×720`）解像度や FullHD 150% DPI スケーリング相当の環境でもタスクバー・タイトルバーを含めて画面内に収まる設計とする。
- **起動時クランプ**: Linux (GTK3) 環境では `OnStartup` 時点でウィンドウが未生成の可能性があるため、`OnDomReady`（`App.domReady`）にて `runtime.ScreenGetAll` を呼び出し、表示中モニター（`IsCurrent` 優先 → `IsPrimary` → 先頭）の論理解像度を取得する。
- **狭小・高 DPI 環境への追従**: 画面の安全領域（横マージン `80px`・縦マージン `100px` を差し引いた範囲）を超過する場合のみ、ウィンドウサイズを縮小して中央配置する（必要に応じて `runtime.WindowSetMinSize` で最小サイズ制約も緩和）。画面情報の取得に失敗した場合は初期サイズのまま安全に継続する。

---

## 4. 実装原則・エラーハンドリング
1. **パストラバーサル防止**: フロントエンドからは生のファイルパスではなく、バックエンドが発行したランダムまたは連番の `sourceId` のみで `/local-pdf/{sourceId}` にアクセスさせる。
2. **一時ファイルの確実な削除**: PDF合成時に作成する一時ディレクトリは `os.MkdirTemp` で生成し、`defer os.RemoveAll` によって成功・失敗を問わず必ず削除する。
3. **ユーザーキャンセルの扱い**: ファイル選択ダイアログや保存ダイアログでユーザーがキャンセルした場合はエラーではなく空結果（`nil` スライスまたは空文字列 `""`）として返し、UI側でエラートーストを出さない。
