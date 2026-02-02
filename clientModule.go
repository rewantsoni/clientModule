package main

import (
	"context"
	"crypto/tls"
	"flag"
	"fmt"
	"log"
	"net"
	"time"

	pb "github.com/red-hat-storage/ocs-operator/services/provider/api/v4"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/credentials/insecure"
)

// errSignalingCreds wraps TransportCredentials to capture TLS handshake errors
type errSignalingCreds struct {
	credentials.TransportCredentials
	errChan chan error
}

func (c *errSignalingCreds) ClientHandshake(ctx context.Context, addr string, rawConn net.Conn) (net.Conn, credentials.AuthInfo, error) {
	conn, auth, err := c.TransportCredentials.ClientHandshake(ctx, addr, rawConn)
	if err != nil {
		// Non-blocking send to capture the error
		select {
		case c.errChan <- err:
		default:
		}
	}
	return conn, auth, err
}

func main() {
	addr := flag.String("addr", "172.30.27.208:50051", "gRPC server address")
	timeout := flag.Int("timeout", 0, "Timeout in seconds (set to 0 for no timeout)")
	storageClusterUID := flag.String("storageclusteruid", "", "Storage cluster UID")
	block := flag.Bool("block", false, "Use blocking dial (grpc.WithBlock)")
	useTLS := flag.Bool("tls", true, "Enable TLS (default: true)")
	errWrap := flag.Bool("errwrap", false, "Use error wrapper for detailed TLS errors")
	flag.Parse()

	fmt.Printf("--- Debugging gRPC Dial ---\n")
	fmt.Printf("Target: %s\n", *addr)

	var ctx context.Context
	var cancel context.CancelFunc

	if *timeout > 0 {
		fmt.Printf("Mode: Dial with %ds timeout\n", *timeout)
		ctx, cancel = context.WithTimeout(context.Background(), time.Duration(*timeout)*time.Second)
	} else {
		fmt.Printf("Mode: Dial without timeout (Infinite wait)\n")
		ctx, cancel = context.WithCancel(context.Background())
	}
	defer cancel()

	start := time.Now()

	// Channel to capture TLS handshake errors (only used if errWrap is enabled)
	tlsErrChan := make(chan error, 1)

	var dialOpts []grpc.DialOption
	if *useTLS {
		fmt.Println("TLS: enabled (InsecureSkipVerify)")
		baseCreds := credentials.NewTLS(&tls.Config{
			InsecureSkipVerify: true,
		})
		if *errWrap {
			fmt.Println("Error wrapper: enabled (detailed TLS errors)")
			// Wrap credentials to capture TLS handshake errors
			wrappedCreds := &errSignalingCreds{
				TransportCredentials: baseCreds,
				errChan:              tlsErrChan,
			}
			dialOpts = append(dialOpts, grpc.WithTransportCredentials(wrappedCreds))
		} else {
			fmt.Println("Error wrapper: disabled (simple mode)")
			dialOpts = append(dialOpts, grpc.WithTransportCredentials(baseCreds))
		}
	} else {
		fmt.Println("TLS: disabled")
		dialOpts = append(dialOpts, grpc.WithTransportCredentials(insecure.NewCredentials()))
	}
	if *block {
		fmt.Println("Using blocking dial (grpc.WithBlock)")
		dialOpts = append(dialOpts, grpc.WithBlock())
	}

	conn, err := grpc.DialContext(ctx, *addr, dialOpts...)

	duration := time.Since(start)

	if err != nil {
		if *errWrap {
			// Check if we captured a TLS handshake error
			select {
			case tlsErr := <-tlsErrChan:
				log.Fatalf("\n[FAIL] Dial finished after %v\n  Dial error: %v\n  TLS handshake error: %v", duration, err, tlsErr)
			default:
				log.Fatalf("\n[FAIL] Dial finished after %v with error: %v", duration, err)
			}
		} else {
			log.Fatalf("\n[FAIL] Dial finished after %v with error: %v", duration, err)
		}
	}
	defer conn.Close()

	fmt.Printf("\n[SUCCESS] Connection reached READY state in %v\n", duration)

	client := pb.NewOCSProviderClient(conn)

	response, err := client.GetBlockPoolsInfo(ctx, &pb.BlockPoolsInfoRequest{StorageClusterUID: *storageClusterUID, BlockPoolNames: []string{"ocs-storagecluster-cephblockpool"}})
	if err != nil {
		log.Fatalf("\n[FAIL] GetStorageClientsInfo finished after %v with error: %v", duration, err)
	}

	fmt.Printf("StorageClientsInfo: %v\n", response)
}
