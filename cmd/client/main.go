package main

import (
	"context"
	"log"
	"time"

	cfg "github.com/Denis/project_chat_server/internal/config"
	desc "github.com/Denis/project_chat_server/pkg/server_v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/timestamppb"
)

// // 1. Адрес сервера
// const (
// 	address = "localhost:50052"
// )

func main() {
	// 2. Устанавливаем соединение с сервером

	conn, err := grpc.Dial(cfg.GRPCClientAddr(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("failed to connect to server: %v", err)
	}

	// 4. Закрываем соединение при выходе из функции
	defer conn.Close()

	// 5. Создаём клиент для нашего API
	c := desc.NewUserV1Client(conn)

	// 6. Создаём контекст с таймаутом
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	// 7. Вызов метода Create
	createResp, err := c.Create(ctx, &desc.CreateRequest{
		Usernames: []string{"denis", "alex", "maria", "ivan"},
	})
	if err != nil {
		log.Println("Create error:", err)
	} else {
		log.Printf("Created user with : %d", createResp.GetId())
	}

	// 2. Delete
	_, err = c.Delete(ctx, &desc.DeleteRequest{Id: 1})
	if err != nil {
		log.Println("Delete error:", err)
	} else {
		log.Println("✅ User deleted")
	}

	// 3. SendMessage
	_, err = c.SendMessage(ctx, &desc.SendMessageRequest{
		From:      "denis",             // Отправитель (username)
		Text:      "Привет! Как дела?", // Текст сообщения
		Timestamp: timestamppb.Now(),   // Время отправки
	})
	if err != nil {
		log.Println("Delete error:", err)
	} else {
		log.Println("✅ User deleted")
	}
}
