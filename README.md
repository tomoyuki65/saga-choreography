# GoとEMQXによるマイクロサービスのSAGAパターンのコレオグラフィ
Go言語（Golang）とEMQX（メッセージングサービス）を使った、マイクロサービスアーキテクチャのSAGAパターンのコレオグラフィを試すためのサンプルコードです。  
  
<br />
  
## 要件
- **Go**: 1.25
- **echo**: 4.13.4
- **EMQX**: 6.0.0
  
<br />
  
## ローカル開発環境構築
### 1. コンテナのビルドと起動
```
docker compose build --no-cache
docker compose up -d
```  
  
### 2. EMQXのダッジュボード画面
ブラウザで「http://localhost:18083 」を開く
  
> ※ログイン用のID「admin」、初期パスワード「public」
  
### 3. コンテナの停止・削除
```
docker compose down
```  
  
<br />
  
## テストで利用するトピック一覧
EMQXで以下のトピックを使って各種Webhookなどの設定をすればテスト可能です。
  
- **topic/service-b**: マイクロサービスBのAPIを起動させる用
- **topic/service-b/retry1**: マイクロサービスBのリトライ用
- **dlq/service-b**: DLQ用
- **topic/service-a/compensate**: マイクロサービスAの補償トランザクションのAPIを起動させる用
- **topic/service-a/compensate/retry1**: マイクロサービスAの補償トランザクションのリトライ用
- **dlq/service-a/compensate**: DLQ用
  
<br />
  
## テスト時に初回起動用のマイクロサービスAのエンドポイント
EMQXの設定完了後、以下のエンドポイントをPOSTメソッドで実行すればテスト可能です。  
```
http://localhost:8081/service-a
```
  
<br />
  
## 参考記事  
[・マイクロサービスアーキテクチャの基礎知識まとめ](https://golang.tomoyuki65.com/summary-of-basic-knowledge-of-microservice-architecture)  
  