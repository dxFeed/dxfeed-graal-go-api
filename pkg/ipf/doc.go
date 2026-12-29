// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

// Package ipf reads and writes instrument profiles, the descriptions of instruments, in the Instrument Profile Format
// (IPF).
//
// An [InstrumentProfileReader] reads profiles from a file or a URL, with a user and a password or an authorization
// token; [WriteToFile] writes them. An [InstrumentProfileRequest] reads them with timeouts and with a context that
// cancels the read. The profiles are [events.InstrumentProfile] values. Their standard fields have
// getters and setters; [GetField], [SetField] and the numeric and date variants read and write any field by name in
// the IPF text form, the custom fields included, and [InstrumentProfileField] lists the standard fields.
//
// An [IPFSymbolFilter] tells whether a symbol belongs to a file or a URL with profiles.
package ipf
