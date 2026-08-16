package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
)

func main() {
	// クラウド環境が割り当てるポート（基本は環境変数PORT）を取得
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// ヘルスチェック用エンドポイント（サーバー起動確認用）
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	fmt.Printf("Server listening on port %s...\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
