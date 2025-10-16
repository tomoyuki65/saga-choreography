package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"github.com/labstack/echo/v4"
)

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
	clientID := "emqx_ms-a"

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
	 * echoのルーター設定
	 ********************/
	e := echo.New()

	// サービスAを実行するAPIのサンプル
	e.POST("/service-a", func(c echo.Context) error {
		// ログ出力
		msg := "サービスAを実行しました！"
		fmt.Println(msg)

		// EMQXのトピック「topic/service-b」へのメッセージ設定
		topic := "topic/service-b"
		timestamp := time_now_jst()
		data := map[string]string{
			"event":     "service-b",
			"text":      "マイクロサービスBを起動",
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
	})

	// サービスAの補償トランザクションを実行するAPIのサンプル
	e.POST("/service-a/compensate", func(c echo.Context) error {
		// ログ出力
		msg := "サービスAの補償トランザクションを実行しました！"
		fmt.Println(msg)

		// レスポンス結果の設定
		res := map[string]string{
			"message": msg,
		}

		return c.JSON(http.StatusOK, res)
	})

	e.Logger.Fatal(e.Start(":8081"))
}
