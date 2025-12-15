package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

func helloHandler(w http.ResponseWriter, r *http.Request) {
	// クエリパラメータを解析する
	query := r.URL.Query()
	name := query.Get("name") // "名前"から"name"へ修正

	// レスポンス用のマップを作成
	response := map[string]string{
		"message": "Hello " + name, // “message”： "Hello " + name、から修正
	}

	// Content-Typeヘッダーをapplication/jsonに設定
	w.Header().Set("Content-Type", "application/json")

	// マップをJSONにエンコードしてレスポンスとして送信
	json.NewEncoder(w).Encode(response)
}

func categoriesHandler(w http.ResponseWriter, r *http.Request) {
	categories := []string{"music", "sports", "painting"}

	response := map[string][]string{
		"categories": categories,
	}
	w.Header().Set("Content-Type", "application/json")

	// マップをJSONにエンコードしてレスポンスとして送信
	json.NewEncoder(w).Encode(response)
}

func calculatorHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	operator := query.Get("o")
	x := query.Get("x")
	y := query.Get("y")
	i, err := strconv.Atoi(x)
	if err != nil {
		fmt.Println("変換エラー:", err) // 数値でない文字列の場合エラー
		return
	}
	j, err := strconv.Atoi(y)
	if err != nil {
		fmt.Println("変換エラー:", err) // 数値でない文字列の場合エラー
		return
	}
	var sum int
	switch operator {
	case "+":
		sum = i + j
	case "-":
		sum = i - j
	case "*":
		sum = i * j
	case "/":
		sum = i / j
	}
	response := map[string]int{
		"result": sum,
	}
	w.Header().Set("Content-Type", "application/json")

	// マップをJSONにエンコードしてレスポンスとして送信
	json.NewEncoder(w).Encode(response)
}

func main() {
	fmt.Println("Starting the server!")

	// ルートとハンドラ関数を定義
	http.HandleFunc("/api/hello", helloHandler)

	http.HandleFunc("/api/categories", categoriesHandler)

	http.HandleFunc("/api/calculator", calculatorHandler)

	// 8000番ポートでサーバを開始
	http.ListenAndServe(":8000", nil)
}
