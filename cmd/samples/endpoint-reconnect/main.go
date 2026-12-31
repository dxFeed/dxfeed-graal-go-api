// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// The endpoint-reconnect sample builds a named endpoint, watches its message connectors and their connection errors,
// and reconnects it on a timer.
//
//	go run ./cmd/samples/endpoint-reconnect -address demo.dxfeed.com:7300 -reconnect 20s -duration 1m
//
// With -pause it controls the connectors one by one instead: on each tick of the timer it stops the next connector for
// that time, while the connectors of the other addresses go on.
//
//	go run ./cmd/samples/endpoint-reconnect -address "(host1:7300)(host2:7300)" -reconnect 20s -pause 5s
//
// An address where nothing listens, such as 127.0.0.1:1, shows the connection errors.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/common"
)

// printConnector prints each change of a connector, with the newest error the first time it is seen.
type printConnector struct {
	lastErrorCount int64
}

func (p *printConnector) ConnectorChanged(c api.MessageConnectorInfo) {
	fmt.Printf("%s %s %s: %v, connected to %v\n", time.Now().Format("15:04:05.000"), c.Name, c.Address, c.State,
		c.CurrentAddresses)
	// The listener is called on one SDK thread, one call at a time: no lock is needed.
	if e := c.LastError; e != nil && e.Count != p.lastErrorCount {
		p.lastErrorCount = e.Count
		fmt.Printf("  error #%d at %s: %v\n", e.Count, e.Time.Format("15:04:05.000"), e)
	}
}

type printState func(old, new common.ConnectionState)

func (f printState) UpdateState(old, new common.ConnectionState) { f(old, new) }

func main() {
	address := flag.String("address", "demo.dxfeed.com:7300", "the address to connect to")
	user := flag.String("user", "", "the user name, for the services that require credentials")
	password := flag.String("password", "", "the password, for the services that require credentials")
	reconnect := flag.Duration("reconnect", 20*time.Second, "how often to reconnect")
	pause := flag.Duration("pause", 0, "stop one connector for this time instead of reconnecting the endpoint")
	duration := flag.Duration("duration", time.Minute, "how long to run")
	flag.Parse()
	if err := run(*address, *user, *password, *reconnect, *pause, *duration); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(address, user, password string, reconnect, pause, duration time.Duration) error {
	if reconnect <= 0 {
		return fmt.Errorf("the reconnect period must be positive: %v", reconnect)
	}
	if pause < 0 {
		return fmt.Errorf("the pause must not be negative: %v", pause)
	}
	endpoint, err := api.NewEndpointBuilder().
		WithRole(api.Feed).
		WithName("reconnect-sample").
		Build()
	if err != nil {
		return err
	}
	defer func() { _ = endpoint.Close() }()

	endpoint.AddListener(printState(func(old, new common.ConnectionState) {
		fmt.Printf("%s endpoint: %v -> %v\n", time.Now().Format("15:04:05.000"), old, new)
	}))
	if err := endpoint.AddMessageConnectorListener(&printConnector{}); err != nil {
		return err
	}
	if user != "" {
		if err := endpoint.User(user); err != nil {
			return err
		}
		if err := endpoint.Password(password); err != nil {
			return err
		}
	}
	if err := endpoint.Connect(address); err != nil {
		return err
	}

	ticker := time.NewTicker(reconnect)
	defer ticker.Stop()
	ctx, cancel := context.WithTimeout(context.Background(), duration)
	defer cancel()
	for i := 0; ; i++ {
		if ctx.Err() != nil {
			return printSummary(endpoint)
		}
		select {
		case <-ticker.C:
			if pause > 0 {
				if err := pauseConnector(ctx, endpoint, i, pause); err != nil {
					return err
				}
				continue
			}
			fmt.Println("reconnecting")
			if err := endpoint.Reconnect(); err != nil {
				return err
			}
		case <-ctx.Done():
			return printSummary(endpoint)
		}
	}
}

// pauseConnector stops the connector number i of the endpoint, counted around, and starts it again after the pause or
// when ctx ends. A stopped connector starts only through its own object: endpoint.Reconnect would leave it stopped.
func pauseConnector(ctx context.Context, endpoint *api.DXEndpoint, i int, pause time.Duration) error {
	connectors, err := endpoint.MessageConnectors()
	if err != nil {
		return err
	}
	defer func() {
		for _, c := range connectors {
			_ = c.Close()
		}
	}()
	if len(connectors) == 0 {
		return nil
	}
	connector := connectors[i%len(connectors)]
	info, err := connector.Info()
	if err != nil {
		return err
	}
	fmt.Printf("stopping %s for %v\n", info.Address, pause)
	if err := connector.Stop(); err != nil {
		return err
	}
	select {
	case <-time.After(pause):
	case <-ctx.Done():
	}
	fmt.Printf("starting %s\n", info.Address)
	return connector.Start()
}

func printSummary(endpoint *api.DXEndpoint) error {
	connectors, err := endpoint.Connectors()
	if err != nil {
		return err
	}
	for _, c := range connectors {
		s := c.Statistics
		fmt.Printf("%s %s: %v, %d connections closed, %d bytes read, %d bytes written\n", c.Name, c.Address, c.State,
			c.ClosedConnectionCount, s.ReadBytes, s.WrittenBytes)
	}
	lastError, err := endpoint.LastConnectionError()
	if err != nil {
		return err
	}
	if lastError == nil {
		fmt.Println("no connection errors")
	} else {
		fmt.Printf("last error (%d in all): %v\n", lastError.Count, lastError)
	}
	return nil
}
