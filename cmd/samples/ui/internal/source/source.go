// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Package source supplies the events of the UI samples: from a feed at an address or, without an address, from a
// local hub where a generator publishes candles, trades and profiles of the symbols the samples subscribe to.
package source

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/candle"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/profile"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/timeandsale"
)

// Interval is how often the generator publishes a trade and updates the last candle of each subscribed symbol.
const Interval = 300 * time.Millisecond

// maxHistory is the most candles the generator publishes for a new candle subscription.
const maxHistory = 1000

// Source is an endpoint with the events of the samples.
type Source struct {
	endpoint  *api.DXEndpoint
	generator *generator // nil with an address
	closeOnce sync.Once
	closeErr  error
}

// Open connects to the address or, if it is empty, opens a local hub with a generator.
func Open(address string) (*Source, error) {
	if address != "" {
		endpoint, err := api.NewEndpoint(api.Feed)
		if err != nil {
			return nil, err
		}
		if err := endpoint.Connect(address); err != nil {
			return nil, errors.Join(err, endpoint.Close())
		}
		return &Source{endpoint: endpoint}, nil
	}

	hub, err := api.NewEndpoint(api.LocalHub)
	if err != nil {
		return nil, err
	}
	publisher, err := hub.GetPublisher()
	if err != nil {
		return nil, errors.Join(err, hub.Close())
	}
	g := newGenerator(publisher)
	for _, eventType := range []eventcodes.EventCode{eventcodes.Candle, eventcodes.TimeAndSale, eventcodes.Profile} {
		subscription, err := publisher.Subscription(eventType)
		if err == nil {
			err = subscription.AddChangeListener(&changeListener{g, eventType})
		}
		if err != nil {
			return nil, errors.Join(err, hub.Close())
		}
	}
	go g.run()
	return &Source{endpoint: hub, generator: g}, nil
}

// Feed returns the feed of the endpoint.
func (s *Source) Feed() (*api.DXFeed, error) {
	return s.endpoint.GetFeed()
}

// Offline reports whether the events are generated.
func (s *Source) Offline() bool {
	return s.generator != nil
}

// Close stops the generator and closes the endpoint; later calls return the result of the first.
func (s *Source) Close() error {
	s.closeOnce.Do(func() {
		if s.generator != nil {
			s.generator.stop()
		}
		s.closeErr = s.endpoint.Close()
	})
	return s.closeErr
}

// changeListener tells the generator which symbols of its event type are subscribed.
type changeListener struct {
	generator *generator
	eventType eventcodes.EventCode
}

func (l *changeListener) SymbolsAdded(symbols []osub.Symbol) {
	l.generator.added(l.eventType, symbols)
}

func (l *changeListener) SymbolsRemoved(symbols []osub.Symbol) {
	l.generator.removed(l.eventType, symbols)
}

func (l *changeListener) SubscriptionClosed() {}

// series is the generated candles of one candle symbol.
type series struct {
	period int64 // milliseconds
	last   *candle.Candle
	random *rand.Rand
}

// trades is the generated trades of one symbol.
type trades struct {
	price  float64
	random *rand.Rand
}

// tradeHistory is how many past trades a symbol gets when it is subscribed, so that a table of trades starts full.
const tradeHistory = 500

// generator publishes the events of the subscribed symbols: the history of candles and trades when they are
// subscribed, then a trade and a change of the last candle every Interval.
type generator struct {
	publisher *api.DXPublisher
	mu        sync.Mutex
	series    map[string]*series
	trades    map[string]*trades
	done      chan struct{}
	stopped   chan struct{}
	stopOnce  sync.Once
}

func newGenerator(publisher *api.DXPublisher) *generator {
	return &generator{publisher: publisher, series: map[string]*series{}, trades: map[string]*trades{},
		done: make(chan struct{}), stopped: make(chan struct{})}
}

func (g *generator) run() {
	defer close(g.stopped)
	ticker := time.NewTicker(Interval)
	defer ticker.Stop()
	for {
		select {
		case <-g.done:
			return
		case now := <-ticker.C:
			g.publish(g.tick(now.UnixMilli()))
		}
	}
}

func (g *generator) stop() {
	g.stopOnce.Do(func() { close(g.done) })
	<-g.stopped
}

func (g *generator) publish(events []any) {
	if len(events) > 0 {
		_ = g.publisher.Publish(events)
	}
}

func (g *generator) added(eventType eventcodes.EventCode, symbols []osub.Symbol) {
	var events []any
	now := time.Now().UnixMilli()
	g.mu.Lock()
	for _, s := range symbols {
		symbol, fromTime := unwrap(s)
		if symbol == "" {
			continue
		}
		switch eventType {
		case eventcodes.Candle:
			events = append(events, g.addSeries(symbol, fromTime, now)...)
		case eventcodes.TimeAndSale:
			events = append(events, g.addTrades(symbol, now)...)
		case eventcodes.Profile:
			p := profile.NewProfile(symbol)
			description := fmt.Sprintf("%s (generated sample data)", symbol)
			p.SetDescription(&description)
			events = append(events, p)
		}
	}
	g.mu.Unlock()
	g.publish(events)
}

func (g *generator) removed(eventType eventcodes.EventCode, symbols []osub.Symbol) {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, s := range symbols {
		symbol, _ := unwrap(s)
		switch eventType {
		case eventcodes.Candle:
			delete(g.series, symbol)
		case eventcodes.TimeAndSale:
			delete(g.trades, symbol)
		}
	}
}

// addTrades starts the trades of a symbol and returns their history before now; a symbol that has trades gets none.
func (g *generator) addTrades(symbol string, now int64) []any {
	if g.trades[symbol] != nil {
		return nil
	}
	random := newRandom(symbol)
	t := &trades{price: startPrice(random), random: random}
	history := make([]any, 0, tradeHistory)
	for i := tradeHistory; i > 0; i-- {
		history = append(history, t.next(symbol, now-int64(i)*Interval.Milliseconds()))
	}
	g.trades[symbol] = t
	return history
}

// addSeries starts the candles of a candle symbol and returns their history from the time.
func (g *generator) addSeries(symbol string, fromTime, now int64) []any {
	period := candle.NewCandleSymbol(symbol).Period().PeriodIntervalMillis()
	if period <= 0 {
		return nil
	}
	start := max(fromTime, now-maxHistory*period)
	start -= start % period
	random := newRandom(symbol)
	s := &series{period: period, random: random}
	price := startPrice(random)
	var history []any
	for t := start; t <= now; t += period {
		c := newCandle(symbol, t, price)
		for i := 0; i < 10; i++ {
			s.move(c)
		}
		price = c.Close()
		s.last = c
		published := *c // tick changes s.last while the history is being published
		history = append(history, &published)
	}
	g.series[symbol] = s
	return history
}

// tick returns the events of one Interval: a trade of each symbol and the last candle of each candle symbol.
func (g *generator) tick(now int64) []any {
	g.mu.Lock()
	defer g.mu.Unlock()
	var events []any
	for symbol, s := range g.series {
		if s.last == nil {
			continue
		}
		if start := now - now%s.period; start > s.last.Time() {
			s.last = newCandle(symbol, start, s.last.Close())
		}
		s.move(s.last)
		events = append(events, s.last)
	}
	for symbol, t := range g.trades {
		events = append(events, t.next(symbol, now))
	}
	return events
}

func newCandle(symbol string, time int64, price float64) *candle.Candle {
	c := candle.NewCandle(symbol)
	c.SetTime(time)
	c.SetOpen(price)
	c.SetHigh(price)
	c.SetLow(price)
	c.SetClose(price)
	return c
}

// move changes the close of the candle by a random step and updates its high, low, count and volume.
func (s *series) move(c *candle.Candle) {
	price := step(s.random, c.Close())
	c.SetClose(price)
	c.SetHigh(math.Max(c.High(), price))
	c.SetLow(math.Min(c.Low(), price))
	c.SetCount(c.Count() + 1)
	c.SetVolume(c.Volume() + float64(1+s.random.IntN(100)))
}

var exchanges = []int16{'Q', 'N', 'K', 'Z'}

var conditions = []string{"", "", "", "@", "F", "T"}

func (t *trades) next(symbol string, now int64) *timeandsale.TimeAndSale {
	t.price = step(t.random, t.price)
	trade := timeandsale.NewTimeAndSale(symbol)
	trade.SetTime(now)
	trade.SetExchangeCode(exchanges[t.random.IntN(len(exchanges))])
	trade.SetPrice(t.price)
	trade.SetSize(float64(1 + t.random.IntN(500)))
	trade.SetBidPrice(round(t.price - 0.01))
	trade.SetAskPrice(round(t.price + 0.01))
	if c := conditions[t.random.IntN(len(conditions))]; c != "" {
		trade.SetExchangeSaleConditions(&c)
	}
	return trade
}

// unwrap returns the symbol as text and the time a time series subscription starts from.
func unwrap(symbol osub.Symbol) (string, int64) {
	switch s := symbol.(type) {
	case osub.String:
		return string(s), 0
	case *osub.CandleSymbol:
		return s.String(), 0
	case *osub.TimeSeriesSubscriptionSymbol:
		return text(s.Symbol()), s.FromTime()
	case *osub.IndexedEventSubscriptionSymbol:
		return text(s.Symbol()), 0
	}
	return "", 0
}

func text(symbol any) string {
	switch s := symbol.(type) {
	case string:
		return s
	case osub.Symbol:
		text, _ := unwrap(s)
		return text
	case fmt.Stringer:
		return s.String()
	}
	return ""
}

// newRandom returns a generator of random numbers seeded by the symbol, so that a symbol gets the same history.
func newRandom(symbol string) *rand.Rand {
	h := fnv.New64a()
	_, _ = h.Write([]byte(symbol))
	return rand.New(rand.NewPCG(h.Sum64(), 0))
}

func startPrice(random *rand.Rand) float64 {
	return float64(20 + random.IntN(300))
}

// step returns the price moved by up to 0.5 percent, rounded to cents and at least a cent.
func step(random *rand.Rand, price float64) float64 {
	return math.Max(0.01, round(price*(1+(random.Float64()-0.5)/100)))
}

func round(price float64) float64 {
	return math.Round(price*100) / 100
}
