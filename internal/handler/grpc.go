package handler

import (
	"context"
	"time"
	"whatsapp-api/internal/provider"
	proto "zaplio/shared/proto/pb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/keepalive"
	"google.golang.org/protobuf/types/known/emptypb"
)

const grpcRetryPolicy = `{
	"methodConfig": [{
		"name": [{"service": "wacoreproto.WaCoreGateway"}],
		"retryPolicy": {
			"MaxAttempts": 3,
			"InitialBackoff": "0.1s",
			"MaxBackoff": "2s",
			"BackoffMultiplier": 2.0,
			"RetryableStatusCodes": ["UNAVAILABLE", "RESOURCE_EXHAUSTED"]
		}
	}]
}`

type App struct {
	log        provider.ILogger
	grpcClient proto.WaCoreGatewayClient
	grpcConn   *grpc.ClientConn
}

type server struct {
	proto.UnimplementedWaCoreGatewayServer
}

func NewApp(log provider.ILogger) *App {
	return &App{log: log}
}

func (a *App) GRPCClient(addr string) (*grpc.ClientConn, error) {
	grpcConn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithKeepaliveParams(keepalive.ClientParameters{
			Time:                10 * time.Second,
			Timeout:             3 * time.Second,
			PermitWithoutStream: true,
		}),
		grpc.WithDefaultServiceConfig(grpcRetryPolicy),
	)
	if err != nil {
		return nil, err
	}

	a.grpcClient = proto.NewWaCoreGatewayClient(grpcConn)
	a.grpcConn = grpcConn

	return grpcConn, nil
}

func (a *App) GetGRPCClient() proto.WaCoreGatewayClient {
	return a.grpcClient
}

func (a *App) GetGRPCConnection() *grpc.ClientConn {
	return a.grpcConn
}

func (a *App) CloseGRPCConnection() error {
	if a.grpcConn != nil {
		return a.grpcConn.Close()
	}
	return nil
}

func (a *App) IsGRPCConnected() bool {
	return a.grpcClient != nil && a.grpcConn != nil
}

func (a *App) GetAllDevices(ctx context.Context) (*proto.DeviceListResponse, error) {
	if !a.IsGRPCConnected() {
		return nil, ErrGRPCClientNotConnected
	}

	a.log.Infofctx(provider.AppLog, ctx, "gRPC client GetAllDevice request")
	response, err := a.grpcClient.GetAllDevice(ctx, &emptypb.Empty{})
	if err != nil {
		return nil, err
	}
	a.log.Infofctx(provider.AppLog, ctx, "gRPC client GetAllDevice response: %d devices", len(response.GetDevices()))
	return response, nil
}

func (a *App) GetClientContact(ctx context.Context, req *proto.ClientdataRequest) (*proto.ContactListResponse, error) {
	if !a.IsGRPCConnected() {
		return nil, ErrGRPCClientNotConnected
	}

	a.log.Infofctx(provider.AppLog, ctx, "gRPC client GetClientContact request: senderJid=%s", req.SenderJid)
	response, err := a.grpcClient.GetClientContact(ctx, req)
	if err != nil {
		return nil, err
	}
	a.log.Infofctx(provider.AppLog, ctx, "gRPC client GetClientContact response: %d contacts", len(response.GetContacts()))
	return response, nil
}

func (a *App) GetClientGroup(ctx context.Context, req *proto.ClientdataRequest) (*proto.GroupListResponse, error) {
	if !a.IsGRPCConnected() {
		return nil, ErrGRPCClientNotConnected
	}

	a.log.Infofctx(provider.AppLog, ctx, "gRPC client GetClientGroup request: senderJid=%s", req.SenderJid)
	response, err := a.grpcClient.GetClientGroup(ctx, req)
	if err != nil {
		return nil, err
	}
	a.log.Infofctx(provider.AppLog, ctx, "gRPC client GetClientGroup response: %d groups", len(response.GetGroups()))
	return response, nil
}

func (a *App) SendMessage(ctx context.Context, messagePayload *proto.MessagePayload) (*proto.MessageResponse, error) {
	if !a.IsGRPCConnected() {
		return nil, ErrGRPCClientNotConnected
	}

	a.log.Infofctx(provider.AppLog, ctx, "gRPC client SendMessage request: senderJid=%s, to=%s, type=%s", messagePayload.SenderJid, messagePayload.To, messagePayload.Type)
	response, err := a.grpcClient.SendMessage(ctx, messagePayload)
	if err != nil {
		return nil, err
	}
	a.log.Infofctx(provider.AppLog, ctx, "gRPC client SendMessage response: message_id=%s", response.Id)
	return response, nil
}
