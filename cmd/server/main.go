package main

import (
	"context"
	"crypto/rand"
	"encoding/binary"

	"log"
	"net"

	cfg "github.com/Denis/project_chat_server/internal/config"
	desc "github.com/Denis/project_chat_server/pkg/server_v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"google.golang.org/protobuf/types/known/emptypb"
)

type server struct {
	desc.UnimplementedUserV1Server
}

// const grpcPort = 50052

// 1. Create -
func (s *server) Create(ctx context.Context, req *desc.CreateRequest) (*desc.CreateResponse, error) {
	log.Printf("Create called with: %v", req.GetUsernames())
	// Генерация случайного uint64 ID

	var id uint64
	err := binary.Read(rand.Reader, binary.BigEndian, &id)
	if err != nil {
		log.Printf("Ошибка генерации ID: %v", err)
		// Можно вернуть ошибку или использовать другой метод
		return nil, err
	}

	// Если нужен int64 для protobuf
	randomID := int64(id)
	if randomID < 0 {
		randomID = -randomID // делаем положительным
	}

	// Возвращаем заглушку
	return &desc.CreateResponse{
		Id: randomID, // временный заглушечный ID
	}, nil

}

// 2. delate -
func (s *server) Delete(ctx context.Context, req *desc.DeleteRequest) (*emptypb.Empty, error) {
	log.Printf("Delete called with: %d", req.GetId())

	// Возвращаем заглушку
	return &emptypb.Empty{}, nil

}

// 2. delate -
func (s *server) SendMessage(ctx context.Context, req *desc.SendMessageRequest) (*emptypb.Empty, error) {
	log.Printf("Create called with: from=%s, text=%s, Timestamp=%v",
		req.GetFrom(), req.GetText(), req.GetTimestamp())

	// Возвращаем заглушку
	return &emptypb.Empty{}, nil

}

func main() {
	// 1. Открываем порт для подключений
	lis, err := net.Listen("tcp", cfg.GRPCServerAddr())
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	// 3. Создаём gRPC сервер
	s := grpc.NewServer()
	// 4. Включаем reflection (отражение)
	reflection.Register(s)
	// 5. Регистрируем наш сервис
	desc.RegisterUserV1Server(s, &server{})

	log.Printf("server listening at %v", lis.Addr())

	if err = s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
