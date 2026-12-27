// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package ipf_test

import (
	"errors"
	"fmt"
	"log"

	"github.com/dxfeed/dxfeed-graal-go-api/pkg/common"
	"github.com/dxfeed/dxfeed-graal-go-api/pkg/ipf"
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
