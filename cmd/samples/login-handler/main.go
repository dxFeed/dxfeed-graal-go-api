// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Command login-handler connects through a login handler and prints the quotes of a symbol until Ctrl+C or the end of
// -duration. The handler has no initial token, so the server asks for one: the function of the handler gets the
// request, obtains a token and completes the request. It is asked again when the server rejects the token; a token
// renewed with SetToken is sent without asking. The login handler is experimental.
//
// Without -address the sample starts a local publisher that requires the user and the password and publishes the
// quotes of the symbol, so it runs offline:
//
//	go run ./cmd/samples/login-handler -duration 5s
//	go run ./cmd/samples/login-handler -address host:7500 -user demo -password demo -symbol AAPL
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"strconv"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/pkg/auth"
	"github.com/dxfeed/dxfeed-graal-go-api/pkg/events/eventcodes"
	"github.com/dxfeed/dxfeed-graal-go-api/pkg/events/quote"
)

var (
	address  = flag.String("address", "", "the address to connect to, without a login; empty starts a local publisher")
	user     = flag.String("user", "demo", "the user of the basic authorization")
	password = flag.String("password", "demo", "the password of the basic authorization")
	symbol   = flag.String("symbol", "LOGIN-SAMPLE", "the symbol to print the quotes of")
	duration = flag.Duration("duration", 0, "how long to run; 0 runs until Ctrl+C")
)

type listener func(events []any)

func (l listener) Update(events []any) { l(events) }

// fetchToken stands for a request of a token from an authorization service; it may block.
func fetchToken() (*auth.Token, error) {
	return auth.NewBasicUser(*user, *password)
}

// onLogin runs on a goroutine of its own for each login request of the server.
func onLogin(request *api.LoginRequest) {
	fmt.Printf("Login request: %s\n", request.Reason())
	token, err := fetchToken()
	if err != nil {
		// The SDK logs the message of Fail, so it holds no detail that may be a secret.
		log.Println("no token:", err)
		_ = request.Fail("no token")
		return
	}
	if err := request.Complete(token); err != nil {
		log.Println(err)
	}
}

func main() {
	flag.Parse()
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *duration > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, *duration)
		defer cancel()
	}

	target := *address
	if target == "" {
		local, err := startPublisher(ctx)
		if err != nil {
			return err
		}
		target = local
	}

	handler, err := api.NewLoginHandler(nil, onLogin)
	if err != nil {
		return err
	}
	// Deferred before the endpoint, so it closes after the endpoint, whose connections stop asking it.
	defer func() { _ = handler.Close() }()

	endpoint, err := api.NewEndpoint(api.Feed)
	if err != nil {
		return err
	}
	defer func() { _ = endpoint.Close() }()
	feed, err := endpoint.GetFeed()
	if err != nil {
		return err
	}
	subscription, err := feed.CreateSubscription(eventcodes.Quote)
	if err != nil {
		return err
	}
	defer func() { _ = subscription.Close() }()
	err = subscription.AddListener(listener(func(events []any) {
		for _, event := range events {
			if q, ok := event.(*quote.Quote); ok {
				fmt.Println(q)
			}
		}
	}))
	if err != nil {
		return err
	}
	if err := subscription.AddSymbols(osub.String(*symbol)); err != nil {
		return err
	}

	// The address with the login property of the handler: "host:port[login=callback:<name>]".
	withLogin, err := handler.Address(target)
	if err != nil {
		return err
	}
	if err := endpoint.Connect(withLogin); err != nil {
		return err
	}
	<-ctx.Done()
	return nil
}

// startPublisher starts a publisher on a free local port that requires the user and the password, publishes a quote
// of the symbol every second until the context ends and returns its address.
func startPublisher(ctx context.Context) (string, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", err
	}
	port := strconv.Itoa(listener.Addr().(*net.TCPAddr).Port)
	_ = listener.Close()

	endpoint, err := api.NewEndpoint(api.Publisher)
	if err != nil {
		return "", err
	}
	if err := endpoint.Connect(":" + port + "[bindAddr=127.0.0.1,auth=" + *user + ":" + *password + "]"); err != nil {
		_ = endpoint.Close()
		return "", err
	}
	publisher, err := endpoint.GetPublisher()
	if err != nil {
		_ = endpoint.Close()
		return "", err
	}
	go func() {
		defer func() { _ = endpoint.Close() }()
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for bid := 100.0; ; bid++ {
			q := quote.NewQuote(*symbol)
			q.SetBidPrice(bid)
			q.SetAskPrice(bid + 1)
			if err := publisher.Publish([]any{q}); err != nil {
				log.Println(err)
			}
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
			}
		}
	}()
	// Wait until the publisher listens, so that the feed does not wait for a reconnect.
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(10 * time.Millisecond) {
		if conn, err := net.Dial("tcp", "127.0.0.1:"+port); err == nil {
			_ = conn.Close()
			return "127.0.0.1:" + port, nil
		}
		if time.Now().After(deadline) {
			return "", fmt.Errorf("the local publisher does not listen on port %s", port)
		}
	}
}
