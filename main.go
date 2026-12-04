package main

import (
	"log"
	"net/http"

	"github.com/CleverXiugou/MindFlow/api"
	"github.com/CleverXiugou/MindFlow/llm"
	"github.com/joho/godotenv"
)

func main() {

	// 加载 .env 文件
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	// 初始化llm client
	client, err := llm.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	// 注册http路由
	http.HandleFunc("POST /api/chat", api.HandleChat(client))

	// 启动 http server
	log.Println("MindFlow server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))

}
