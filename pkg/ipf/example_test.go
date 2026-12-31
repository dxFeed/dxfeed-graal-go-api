// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package ipf_test

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/common"
	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/ipf"
)

// A Java exception inside the SDK, here for a missing file, is returned as common.JavaError.
func ExampleInstrumentProfileReader_ReadFromFile() {
	reader, err := ipf.NewInstrumentProfileReader()
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = reader.Close() }()

	_, err = reader.ReadFromFile("no-such-file.ipf")
	var javaErr common.JavaError
	fmt.Println(errors.As(err, &javaErr), javaErr.ClassName != "")
	// Output: true true
}

// A request reads the profiles with timeouts, and the end of its context cancels it.
func ExampleInstrumentProfileRequest() {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	profiles, err := ipf.NewInstrumentProfileRequest("testdata/profiles.ipf").
		WithConnectTimeout(5 * time.Second).
		WithReadTimeout(10 * time.Second).
		Read(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(*profiles[0].Symbol())
	// Output: TEST
}

// A filter tells whether a symbol belongs to an instrument profile source. With the option update, a feed that uses the
// same specification updates it; here the program does it with Update.
func ExampleIPFSymbolFilter() {
	filter, err := ipf.NewIPFSymbolFilter("ipf[testdata/profiles.ipf,update=1h]")
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = filter.Close() }()

	for _, symbol := range []string{"TEST", "TEST{=d}", "/TESTZ26", "AAPL"} {
		accepted, err := filter.Accept(symbol)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(symbol, accepted)
	}
	// If the source cannot be read, the filter keeps its symbols.
	if err := filter.Update(); err != nil {
		log.Print(err)
	}
	// Output:
	// TEST true
	// TEST{=d} true
	// /TESTZ26 true
	// AAPL false
}
