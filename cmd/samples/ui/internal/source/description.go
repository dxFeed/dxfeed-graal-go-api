// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package source

import (
	"sync"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/api/osub"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/eventcodes"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events/profile"
)

// Description follows the description of one instrument from its Profile.
type Description struct {
	subscription *api.DXFeedSubscription
	onChange     func(description string)
	mu           sync.Mutex
	symbol       string
}

// NewDescription subscribes to profiles; onChange gets the description of the symbol on a goroutine of the SDK.
func (s *Source) NewDescription(onChange func(description string)) (*Description, error) {
	feed, err := s.Feed()
	if err != nil {
		return nil, err
	}
	subscription, err := feed.CreateSubscription(eventcodes.Profile)
	if err != nil {
		return nil, err
	}
	d := &Description{subscription: subscription, onChange: onChange}
	if err := subscription.AddListener(d); err != nil {
		_ = subscription.Close()
		return nil, err
	}
	return d, nil
}

// SetSymbol follows the description of another symbol.
func (d *Description) SetSymbol(symbol string) error {
	d.mu.Lock()
	d.symbol = symbol
	d.mu.Unlock()
	if err := d.subscription.Clear(); err != nil {
		return err
	}
	return d.subscription.AddSymbol(osub.String(symbol))
}

// Update implements common.EventListener.
func (d *Description) Update(events []any) {
	d.mu.Lock()
	symbol := d.symbol
	d.mu.Unlock()
	for _, event := range events {
		p, ok := event.(*profile.Profile)
		if !ok || p.EventSymbol() == nil || *p.EventSymbol() != symbol {
			continue
		}
		description := ""
		if p.Description() != nil {
			description = *p.Description()
		}
		d.onChange(description)
	}
}

// Close closes the subscription.
func (d *Description) Close() error {
	return d.subscription.Close()
}
