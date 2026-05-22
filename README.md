⚡ Multi-Language Logic Puzzle Matrix (Go × JS × PHP)フロントエンド（JavaScript）による直感的な回路アニメーション描画、超高速なリアルタイム同期（Go）、そして動的なステージマスタ管理（PHP）を組み合わせた、3言語ハイブリッド型のマルチプレイヤー対応・論理パズルゲームコアです。
🏗️ システムアーキテクチャ (System Architecture)本プロジェクトは、実務における「高負荷なリアルタイム計算」と「データの堅牢な永続化」を完全に分離した、以下のマルチ言語協調設計（非対称アーキテクチャ）を採用しています。
<img width="1919" height="990" alt="スクリーンショット 2026-05-22 194133" src="https://github.com/user-attachments/assets/6ca312bf-6675-4b99-b132-01cc2cefd669" />

                      [ 1. Webブラウザ (クライアント) ]
                                    │
                                    │ (WebSocket / ws://127.0.0.1:8085)
                                    ▼
                         [ 2. Go リアルタイムサーバー ]
                                    │
                                    │ (HTTP Rest API / ポート 8000)
                                    ▼
                         [ 3. PHP マスタデータAPI ]
JavaScript (HTML5 Canvas API + WebSocket)役割: 視覚表現（UI/UX）および入力インターフェース。特徴: Goから送られてくる電流のON/OFF状態を毎フレーム滑らかにラインアニメーションとして描画。
クライアントサイドでの判定は一切行わず、純粋なレンダラーとして機能するため、チート（不正なデータ書き換え）を完全に無効化します。Go (gorilla/websocket + sync.Mutex)役割: 高速論理演算シミュレータ ＆ ステート同期。
特徴: スレッドセーフな並行処理（ミューテックス制御）により、ミリ秒以下のレイテンシで全プレイヤーのスイッチ状態を同期。PHPのAPIからロードした論理ルールを動的に評価する、システムの「脳」です。
PHP (XAMPP / ビルトインAPI)役割: ステージデータの管理・配信。
特徴: ゲームのルールや進行度といったマスタデータをJSONフォーマットでGoへ提供。ゲームロジックを変更する際も、Goのコードを再コンパイルすることなく、PHP（データベース）側のレコード変更だけでステージを無限に拡張可能です。
🧩 ステージ仕様と論理マトリクスStage 1: AND回路 ($Output = A \land B$) — AとB、両方のスイッチがONで通電。
Stage 2: OR回路 ($Output = A \lor B$) — どちらか一方のスイッチがONで通電。Stage 3: AND_NOT回路 ($Output = A \land \neg B$) — AがON、かつBがOFF（NOTゲート通過によりON）のときのみ通電。
🛠️ 環境構築と起動手順 (Setup & Run)Windows（XAMPP導入環境）を前提とした起動手順です。1. リポジトリの準備PowerShellcd C:\xampp\htdocs\php_code\go-js-php-logic-puzzle
go mod init logic-puzzle
go mod tidy
2. PHPサーバーの起動 (Terminal A)環境変数を汚さず、XAMPPのPHPバイナリを直接指定してポート 8000 で起動します。
PowerShellC:\xampp\php\php.exe -S 127.0.0.1:8000
💡 起動確認: ブラウザで http://127.0.0.1:8000/mock_api.php?id=1 にアクセスし、JSONが表示されれば成功です。
3. Goサーバーの起動 (Terminal B)別のターミナルを開き、リアルタイム同期サーバーをポート 8085 で起動します。
PowerShellgo run server.go
4. ブラウザでプレイブラウザで以下のURLを開きます。
👉 http://127.0.0.1:8085💡 マルチプレイ同期の検証: ブラウザのタブを2つ（またはシークレットウィンドウ）左右に並べて開いてください。
片方の画面でボタンを押すと、もう片方の画面へ一瞬で状態が同期されます。
🔒 技術的なブレイクスルー (Technical Highlights)非同期I/Oと排他制御の分離: Goにおいて、PHPへのHTTP通信（ネットワークI/O待ち）をミューテックス・ロックの外側で非同期に処理することで、通信中の他プレイヤーのボタン操作を一切ブロックしない高スループットな設計を実現しています。
動的型シミュレーション: ハードコードされた条件分岐ではなく、PHPから受け取った文字列（"AND", "OR", "AND_NOT"）に応じてGoのswitch文が評価ロジックを動的に切り替える、インタープリタ型の設計を採用しています。
