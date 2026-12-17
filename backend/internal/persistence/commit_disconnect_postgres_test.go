package persistence

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgproto3"
	"github.com/jackc/pgx/v5/pgxpool"

	"pvo.local/backend/internal/operations"
)

func executeWithBrokenCommitSocket(t *testing.T, ctx context.Context, config *pgxpool.Config,
	service operations.Service, request operations.Request, work operations.Work, afterCommit bool) {
	t.Helper()
	commit, err := (&pgproto3.Query{String: "commit"}).Encode(nil)
	if err != nil {
		t.Fatal(err)
	}
	disconnected := make(chan error, 1)
	faultConfig := config.Copy()
	dial := faultConfig.ConnConfig.DialFunc
	faultConfig.ConnConfig.DialFunc = func(ctx context.Context, network, address string) (net.Conn, error) {
		conn, err := dial(ctx, network, address)
		if err != nil {
			return nil, err
		}
		return &commitDisconnectConn{
			Conn: conn, commit: commit, afterCommit: afterCommit, disconnected: disconnected,
		}, nil
	}
	faultPool, err := pgxpool.NewWithConfig(ctx, faultConfig)
	if err != nil {
		t.Fatal(err)
	}
	defer faultPool.Close()
	service.Runner = MutationRunner{Pool: faultPool}
	out, err := service.Execute(ctx, request, work)
	if !errors.Is(err, ErrCommitUnknown) || out.OperationID != "" {
		t.Fatalf("socket failure outcome = %+v, %v; want ErrCommitUnknown and no success outcome", out, err)
	}
	select {
	case err := <-disconnected:
		if err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatal("the expected COMMIT socket fault did not occur")
	}
}

// commitDisconnectConn breaks a real loopback TCP connection carrying plaintext
// PostgreSQL messages. The test harness confines this connection to its scratch database.
type commitDisconnectConn struct {
	net.Conn
	commit       []byte
	afterCommit  bool
	awaitReply   atomic.Bool
	disconnected chan<- error
}

func (conn *commitDisconnectConn) Write(p []byte) (int, error) {
	if bytes.Equal(p, conn.commit) {
		if !conn.afterCommit {
			conn.disconnected <- conn.Conn.Close()
		} else {
			conn.awaitReply.Store(true)
		}
	}
	return conn.Conn.Write(p)
}

func (conn *commitDisconnectConn) Read(p []byte) (int, error) {
	if conn.awaitReply.Swap(false) {
		// Read the server's confirmation from the wire and withhold it from pgx.
		frontend := pgproto3.NewFrontend(conn.Conn, conn.Conn)
		message, err := frontend.Receive()
		if err == nil {
			complete, ok := message.(*pgproto3.CommandComplete)
			if !ok || string(complete.CommandTag) != "COMMIT" {
				err = fmt.Errorf("expected PostgreSQL COMMIT confirmation, got %T", message)
			}
		}
		closeErr := conn.Conn.Close()
		conn.disconnected <- errors.Join(err, closeErr)
	}
	return conn.Conn.Read(p)
}
