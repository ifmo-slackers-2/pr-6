package creditscore

import (
	"context"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"

	creditscorev1 "github.com/ifmo-slackers-2/pr-6/internal/generated/creditscore/v1"
)

type Lookup func(context.Context, *creditscorev1.GetCreditInfoRequest) (*creditscorev1.GetCreditInfoResponse, error)

type Stub struct {
	creditscorev1.UnimplementedCreditScoreServiceServer
	Lookup Lookup
}

func (s Stub) GetCreditInfo(ctx context.Context, req *creditscorev1.GetCreditInfoRequest) (*creditscorev1.GetCreditInfoResponse, error) {
	return s.Lookup(ctx, req)
}

func Open(t testing.TB, lookup Lookup) *grpc.ClientConn {
	t.Helper()

	listener := bufconn.Listen(1024 * 1024)
	server := grpc.NewServer()
	creditscorev1.RegisterCreditScoreServiceServer(server, Stub{Lookup: lookup})

	done := make(chan struct{})
	go func() {
		defer close(done)

		_ = server.Serve(listener)
	}()

	t.Cleanup(func() {
		server.Stop()

		_ = listener.Close()

		<-done
	})

	conn, err := grpc.NewClient(
		"passthrough:///credit-score",
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return listener.DialContext(ctx)
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = conn.Close() })

	return conn
}
