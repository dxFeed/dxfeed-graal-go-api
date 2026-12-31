// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package api_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/quote"
)

// quoteServer is a local publisher with a symbol of its own.
type quoteServer struct {
	symbol    string
	port      string
	publisher *api.DXPublisher
}

func startQuoteServer(t *testing.T, symbol string) *quoteServer {
	t.Helper()
	s := &quoteServer{symbol: symbol, port: freePort()}
	endpoint, err := api.NewEndpoint(api.Publisher)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = endpoint.Close() })
	if err := endpoint.Connect(":" + s.port); err != nil {
		t.Fatal(err)
	}
	waitListening(s.port)
	if s.publisher, err = endpoint.GetPublisher(); err != nil {
		t.Fatal(err)
	}
	return s
}

// connectorTest is a feed connected to two local publishers, with the connector of each.
type connectorTest struct {
	t          *testing.T
	endpoint   *api.DXEndpoint
	address    string
	servers    [2]*quoteServer
	connectors [2]*api.MessageConnector
	received   eventChannel
	price      float64
}

func newConnectorTest(t *testing.T) *connectorTest {
	t.Helper()
	c := &connectorTest{t: t, received: make(eventChannel, 10000)}
	c.servers = [2]*quoteServer{startQuoteServer(t, "CTRL-A"), startQuoteServer(t, "CTRL-B")}
	endpoint, err := api.NewEndpoint(api.Feed)
	if err != nil {
		t.Fatal(err)
	}
	c.endpoint = endpoint
	t.Cleanup(func() { _ = endpoint.Close() })
	c.address = "(127.0.0.1:" + c.servers[0].port + ")(127.0.0.1:" + c.servers[1].port + ")"
	c.check("Connect", endpoint.Connect(c.address))
	feed, err := endpoint.GetFeed()
	c.check("GetFeed", err)
	subscription, err := feed.CreateSubscription(eventcodes.Quote)
	c.check("CreateSubscription", err)
	c.check("AddListener", subscription.AddListener(c.received))
	c.check("AddSymbol", subscription.AddSymbol(osub.String("CTRL-A")))
	c.check("AddSymbol", subscription.AddSymbol(osub.String("CTRL-B")))

	connectors, err := endpoint.MessageConnectors()
	c.check("MessageConnectors", err)
	if len(connectors) != 2 {
		t.Fatalf("MessageConnectors() returned %d connectors; want 2", len(connectors))
	}
	for _, connector := range connectors {
		connector := connector
		t.Cleanup(func() { _ = connector.Close() })
		info := c.info(connector)
		for i, s := range c.servers {
			if strings.HasSuffix(info.Address, ":"+s.port) {
				c.connectors[i] = connector
			}
		}
		// The default delay is 10 s: a connection that did not last longer is connected again only after it.
		c.check("SetReconnectDelay", connector.SetReconnectDelay(50*time.Millisecond))
	}
	if c.connectors[0] == nil || c.connectors[1] == nil {
		t.Fatalf("MessageConnectors() has no connector of %s", c.address)
	}
	// The new delay restarted the connectors: wait until both are connected and their counts are final.
	c.wantData(0, "connected")
	c.wantData(1, "connected")
	closedCounts := func() [2]int64 {
		return [2]int64{c.info(c.connectors[0]).ClosedConnectionCount, c.info(c.connectors[1]).ClosedConnectionCount}
	}
	for before := closedCounts(); ; {
		time.Sleep(200 * time.Millisecond)
		after := closedCounts()
		if after == before {
			return c
		}
		before = after
	}
}

func (c *connectorTest) check(what string, err error) {
	c.t.Helper()
	if err != nil {
		c.t.Fatalf("%s: %v", what, err)
	}
}

func (c *connectorTest) info(connector *api.MessageConnector) api.MessageConnectorInfo {
	c.t.Helper()
	info, err := connector.Info()
	c.check("Info", err)
	return info
}

// publish publishes a new quote on the server i and reports whether the feed gets it within the timeout.
func (c *connectorTest) publish(i int, timeout time.Duration) bool {
	c.t.Helper()
	c.price++
	q := quote.NewQuote(c.servers[i].symbol)
	q.SetBidPrice(c.price)
	c.check("Publish", c.servers[i].publisher.Publish([]interface{}{q}))
	for after := time.After(timeout); ; {
		select {
		case event := <-c.received:
			if got, ok := event.(*quote.Quote); ok && got.BidPrice() == c.price {
				return true
			}
		case <-after:
			return false
		}
	}
}

// wantData publishes on the server i until the feed gets a quote: after a connect the subscription takes a while.
func (c *connectorTest) wantData(i int, when string) {
	c.t.Helper()
	for deadline := time.Now().Add(30 * time.Second); !c.publish(i, 100*time.Millisecond); {
		if time.Now().After(deadline) {
			c.t.Fatalf("%s: no data of %s within 30 s", when, c.servers[i].symbol)
		}
	}
}

// wantStopped checks that the connector i is stopped and its data does not come.
func (c *connectorTest) wantStopped(i int, when string) {
	c.t.Helper()
	info := c.info(c.connectors[i])
	if info.Active || info.State != api.ConnectorDisconnected || info.ConnectionCount != 0 {
		c.t.Errorf("%s: %+v; want a stopped connector", when, info)
	}
	if c.publish(i, 500*time.Millisecond) {
		c.t.Errorf("%s: the data of %s comes", when, c.servers[i].symbol)
	}
}

// wantClosedMore waits until the connector has closed more connections than before.
func (c *connectorTest) wantClosedMore(connector *api.MessageConnector, before int64, when string) {
	c.t.Helper()
	for deadline := time.Now().Add(30 * time.Second); c.info(connector).ClosedConnectionCount <= before; {
		if time.Now().After(deadline) {
			c.t.Fatalf("%s: no connection was closed within 30 s", when)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

// TestMessageConnectorStopStart stops one of two connectors: only its data stops, the methods of the endpoint leave it
// stopped, and Start brings the data back.
func TestMessageConnectorStopStart(t *testing.T) {
	c := newConnectorTest(t)
	c.wantData(0, "connected")
	c.wantData(1, "connected")

	c.check("Stop", c.connectors[0].Stop())
	c.wantStopped(0, "after Stop")
	if !c.publish(1, 10*time.Second) {
		t.Error("after Stop of a connector: the data of the other one stopped")
	}
	c.check("Stop of a stopped connector", c.connectors[0].Stop())

	closed := c.info(c.connectors[1]).ClosedConnectionCount
	c.check("DXEndpoint.Reconnect", c.endpoint.Reconnect())
	c.wantClosedMore(c.connectors[1], closed, "after DXEndpoint.Reconnect")
	c.wantData(1, "after DXEndpoint.Reconnect")
	c.wantStopped(0, "after DXEndpoint.Reconnect")
	c.check("Connect", c.endpoint.Connect(c.address))
	c.wantStopped(0, "after Connect to the same address")

	c.check("Start", c.connectors[0].Start())
	c.wantData(0, "after Start")
	if info := c.info(c.connectors[0]); !info.Active || info.State != api.ConnectorConnected {
		t.Errorf("after Start: %+v; want a connected connector", info)
	}
	c.check("Start of a started connector", c.connectors[0].Start())
	c.wantData(1, "after Start of the other connector")
}

// TestMessageConnectorReconnect checks the methods that close the connections and connect again, on a started and on a
// stopped connector.
func TestMessageConnectorReconnect(t *testing.T) {
	c := newConnectorTest(t)
	connector := c.connectors[0]
	for _, m := range []struct {
		name string
		call func() error
	}{
		{"Restart", connector.Restart},
		{"Reconnect", connector.Reconnect},
		{"SetReconnectDelay", func() error { return connector.SetReconnectDelay(60 * time.Millisecond) }},
	} {
		c.wantData(0, "before "+m.name)
		other := c.info(c.connectors[1])
		closed := c.info(connector).ClosedConnectionCount
		c.check(m.name, m.call())
		c.wantClosedMore(connector, closed, m.name)
		c.wantData(0, "after "+m.name)
		if got := c.info(c.connectors[1]); got.ClosedConnectionCount != other.ClosedConnectionCount {
			t.Errorf("%s closed a connection of the other connector: %+v", m.name, got)
		}
	}

	for name, call := range map[string]func() error{"Restart": connector.Restart, "Reconnect": connector.Reconnect} {
		c.check("StopAndWait", connector.StopAndWait(context.Background()))
		c.wantStopped(0, "after StopAndWait")
		c.check(name, call())
		c.wantData(0, "after "+name+" of a stopped connector")
	}
}

func TestMessageConnectorReconnectDelay(t *testing.T) {
	c := newConnectorTest(t)
	connector := c.connectors[0]
	for _, d := range []struct{ set, want time.Duration }{
		{3 * time.Second, 3 * time.Second}, {0, 0}, {time.Microsecond, time.Millisecond},
		{1500 * time.Microsecond, time.Millisecond},
	} {
		c.check("SetReconnectDelay", connector.SetReconnectDelay(d.set))
		if got, err := connector.ReconnectDelay(); err != nil || got != d.want {
			t.Errorf("ReconnectDelay after SetReconnectDelay(%v) = %v, %v; want %v", d.set, got, err, d.want)
		}
	}
	if err := connector.SetReconnectDelay(-time.Nanosecond); err == nil {
		t.Error("SetReconnectDelay(-1ns): no error")
	}
	if got, err := connector.ReconnectDelay(); err != nil || got != time.Millisecond {
		t.Errorf("ReconnectDelay after a negative one = %v, %v; want 1ms", got, err)
	}
}

// TestMessageConnectorStopAndWaitDoneContext checks that a done context ends the wait, not the stop, also when the
// object is closed right after the call.
func TestMessageConnectorStopAndWaitDoneContext(t *testing.T) {
	c := newConnectorTest(t)
	done, cancel := context.WithCancel(context.Background())
	cancel()
	for i := 0; i < 20; i++ {
		c.check("Start", c.connectors[0].Start())
		closing := c.sameConnector(0)
		if err := closing.StopAndWait(done); !errors.Is(err, context.Canceled) {
			t.Fatalf("StopAndWait with a done context = %v; want context.Canceled", err)
		}
		c.check("Close", closing.Close())
		if c.info(c.connectors[0]).Active {
			t.Fatal("StopAndWait with a done context: the connector is not stopped")
		}
		if err := closing.StopAndWait(done); !errors.Is(err, api.ErrMessageConnectorClosed) {
			t.Fatalf("StopAndWait of a closed object with a done context = %v; want ErrMessageConnectorClosed", err)
		}
	}
}

// sameConnector returns another object of the connector i.
func (c *connectorTest) sameConnector(i int) *api.MessageConnector {
	c.t.Helper()
	connectors, err := c.endpoint.MessageConnectors()
	c.check("MessageConnectors", err)
	var result *api.MessageConnector
	for _, connector := range connectors {
		if strings.HasSuffix(c.info(connector).Address, ":"+c.servers[i].port) {
			result = connector
		} else {
			c.check("Close", connector.Close())
		}
	}
	if result == nil {
		c.t.Fatalf("no connector of %s", c.servers[i].symbol)
	}
	return result
}

// stoppingListener stops a connector from the listener when it is connected.
type stoppingListener struct {
	connector *api.MessageConnector
	once      sync.Once
	done      chan error
}

func (l *stoppingListener) ConnectorChanged(api.MessageConnectorInfo) {
	l.once.Do(func() { l.done <- l.connector.StopAndWait(context.Background()) })
}

func TestMessageConnectorStopAndWaitInListener(t *testing.T) {
	c := newConnectorTest(t)
	c.wantData(0, "connected")
	c.wantData(1, "connected")
	listener := &stoppingListener{connector: c.connectors[0], done: make(chan error, 1)}
	c.check("AddMessageConnectorListener", c.endpoint.AddMessageConnectorListener(listener))
	c.check("Reconnect", c.connectors[1].Reconnect())
	select {
	case err := <-listener.done:
		c.check("StopAndWait in a listener", err)
	case <-time.After(30 * time.Second):
		t.Fatal("StopAndWait in a listener does not return within 30 s")
	}
	c.wantStopped(0, "after StopAndWait in a listener")
}

// controls are the methods of a connector that act on it.
func controls(c *api.MessageConnector) map[string]func() error {
	return map[string]func() error{
		"Info":              func() error { _, err := c.Info(); return err },
		"Start":             c.Start,
		"Stop":              c.Stop,
		"StopAndWait":       func() error { return c.StopAndWait(context.Background()) },
		"Restart":           c.Restart,
		"Reconnect":         c.Reconnect,
		"ReconnectDelay":    func() error { _, err := c.ReconnectDelay(); return err },
		"SetReconnectDelay": func() error { return c.SetReconnectDelay(70 * time.Millisecond) },
	}
}

// TestMessageConnectorOfClosedEndpoint checks that the methods succeed on a connector that its endpoint closed, and
// only the delay changes.
func TestMessageConnectorOfClosedEndpoint(t *testing.T) {
	c := newConnectorTest(t)
	c.check("Close", c.endpoint.Close())
	for name, call := range controls(c.connectors[0]) {
		if err := call(); err != nil {
			t.Errorf("%s after the close of the endpoint: %v", name, err)
		}
		if info := c.info(c.connectors[0]); info.Active || info.State != api.ConnectorDisconnected {
			t.Errorf("%s started a connector of a closed endpoint: %+v", name, info)
		}
	}
	if got, err := c.connectors[0].ReconnectDelay(); err != nil || got != 70*time.Millisecond {
		t.Errorf("ReconnectDelay = %v, %v; want 70ms", got, err)
	}
	if _, err := c.endpoint.MessageConnectors(); err == nil {
		t.Error("MessageConnectors of a closed endpoint: no error")
	}
	c.check("Close of the connector", c.connectors[0].Close())
}

func TestMessageConnectorClose(t *testing.T) {
	c := newConnectorTest(t)
	c.check("Close", c.connectors[0].Close())
	c.check("the second Close", c.connectors[0].Close())
	for name, call := range controls(c.connectors[0]) {
		if err := call(); !errors.Is(err, api.ErrMessageConnectorClosed) {
			t.Errorf("%s after Close = %v; want ErrMessageConnectorClosed", name, err)
		}
	}
	c.wantData(0, "after Close of the connector object")
}

// TestMessageConnectorConcurrentClose closes a connector while other goroutines call its methods in a loop: each call
// succeeds until the object is closed. The calls of a connector wait for each other in the SDK, and a loop without a
// pause would hold up the others. StopAndWait does not return while the connector is restarted again and again, so it
// takes turns with the methods that do it: Restart, Reconnect, and Stop together with Start.
func TestMessageConnectorConcurrentClose(t *testing.T) {
	c := newConnectorTest(t)
	for i := 0; i < 20; i++ {
		connector := c.sameConnector(0)
		var called, ended sync.WaitGroup
		for name, call := range controls(connector) {
			restarts := name == "Stop" || name == "Restart" || name == "Reconnect"
			if i%2 == 0 && name == "StopAndWait" || i%2 == 1 && restarts {
				continue
			}
			called.Add(1)
			ended.Add(1)
			go func(name string, call func() error) {
				defer ended.Done()
				err := call()
				called.Done()
				for err == nil {
					time.Sleep(5 * time.Millisecond)
					err = call()
				}
				if !errors.Is(err, api.ErrMessageConnectorClosed) {
					t.Errorf("%s during Close: %v", name, err)
				}
			}(name, call)
		}
		called.Wait()
		c.check("Close", connector.Close())
		ended.Wait()
	}
}

func TestMessageConnectorsOfLocalHub(t *testing.T) {
	endpoint, err := api.NewEndpoint(api.LocalHub)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = endpoint.Close() }()
	if connectors, err := endpoint.MessageConnectors(); err != nil || len(connectors) != 0 {
		t.Errorf("MessageConnectors of a local hub = %v, %v; want none", connectors, err)
	}
}
