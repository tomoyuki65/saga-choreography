package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/labstack/echo/v4"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// EMQXからのメッセージの型
type Message struct {
	Event     string `json:"event"`
	Payload   string `json:"payload"`
	Clientid  string `json:"clientid"`
	Topic     string `json:"topic"`
}

// メッセージとして送信するPayloadの型
type Payload struct {
	Event     string `json:"event"`
	Text      string `json:"text"`
	Timestamp string `json:"timestamp"`
}

// 現在日時取得用関数
func time_now_jst() string {
	loc, _ := time.LoadLocation("Asia/Tokyo")
	now := time.Now().In(loc)
	return now.Format("2006-01-02 15:04:05")
}

func main() {
	/********************
	 * EMQXへの接続
	 ********************/
	// EMQXブローカーの接続情報を設定
	// HOSTはcompose.ymlで定義した「emqx」
	broker := "tcp://emqx:1883"
	// クライアントIDは一意の値
	clientID := "emqx_ms-b"

	// MQTTクライアントのオプションを設定
	opts := mqtt.NewClientOptions()
	opts.AddBroker(broker)
	opts.SetClientID(clientID)

	// MQTTクライアントを作成
	client := mqtt.NewClient(opts)
	defer client.Disconnect(250)

	// ブローカーに接続
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		fmt.Printf("EMQXブローカーの接続に失敗しました。[%v]\n", token.Error())
	}
	fmt.Println("EMQXブローカーに接続しました。")

	/********************
	 * 結果切り替えフラグ
	 ********************/
	// 0: 正常終了
	// 1: エラーによる補償トランザクション処理
	// etc: 異常終了
	flag := 0

	/********************
	 * echoのルーター設定
	 ********************/
	e := echo.New()

	// サービスBを実行するAPIのサンプル
	e.POST("/service-b", func(c echo.Context) error {
		// リクエストパラメータの取得処理
		var m Message
		if err := c.Bind(&m); err != nil {
			msg := fmt.Sprintf("リクエストボディが不正です。: %v", err)
			return echo.NewHTTPError(http.StatusBadRequest, msg)
		}

		var p Payload
		if err := json.Unmarshal([]byte(m.Payload), &p); err != nil {
			msg := fmt.Sprintf("リクエストボディのPayloadが不正です。: %v", err)
			return echo.NewHTTPError(http.StatusBadRequest, msg)
		}

		// フラグによって処理結果を切り替える
		switch flag {
		case 0:
			// ログ出力
			msg := "サービスBを実行しました！"
			fmt.Printf("%s [event:%s, text:%s, timestamp:%s] \n", msg, p.Event, p.Text, p.Timestamp)

			// レスポンス結果の設定
			res := map[string]string{
				"message": msg,
			}

			return c.JSON(http.StatusOK, res)
		case 1:
			// ログ出力
			msg := "マイクロサービスAの補償トランザクションを起動！"
			fmt.Printf("%s [event:%s, text:%s, timestamp:%s] \n", msg, p.Event, p.Text, p.Timestamp)

			// EMQXのトピック「topic/service-a/compensate」へのメッセージ設定
			topic := "topic/service-a/compensate"
			timestamp := time_now_jst()
			data := map[string]string{
				"event": "service-a/compensate",
				"text": "マイクロサービスAの補償トランザクションを起動",
				"timestamp": timestamp,
			}
			payload, err := json.Marshal(data)
			if err != nil {
				msg := fmt.Sprintf("json.Marshal処理に失敗しました。: %v", err)
				return echo.NewHTTPError(http.StatusInternalServerError, msg)
			}

			// メッセージ送信
			token := client.Publish(topic, 0, false, payload)
			token.Wait()
			if token.Error() != nil {
				msg := fmt.Sprintf("EMQXへのメッセージ送信に失敗しました。: %v", err)
				return echo.NewHTTPError(http.StatusInternalServerError, msg)
			}

			// レスポンス結果の設定
			res := map[string]string{
				"message": msg,
			}

			return c.JSON(http.StatusOK, res)
		default:
			// ログ出力
			msg := fmt.Sprintf("サービスBで予期せぬエラーが発生しました！ [event:%s, text:%s, timestamp:%s] \n", p.Event, p.Text, p.Timestamp)
			fmt.Println(msg)
			
			return echo.NewHTTPError(http.StatusInternalServerError, msg)
		}

		// if flag {
		// 	// ログ出力
		// 	msg := "サービスBを実行しました！"
		// 	fmt.Printf("%s [event:%s, text:%s, timestamp:%s] \n", msg, p.Event, p.Text, p.Timestamp)

		// 	// レスポンス結果の設定
		// 	res := map[string]string{
		// 		"message": msg,
		// 	}

		// 	return c.JSON(http.StatusOK, res)
		// } else {
		// 	// ログ出力
		// 	msg := "サービスBでエラーが発生しました！"
		// 	fmt.Printf("%s [event:%s, text:%s, timestamp:%s] \n", msg, p.Event, p.Text, p.Timestamp)
			
		// 	// レスポンス結果の設定
		// 	res := map[string]string{
		// 		"message": msg,
		// 	}
		
		// 	return c.JSON(http.StatusInternalServerError, res)
		// }
	})

	e.Logger.Fatal(e.Start(":8082"))
}