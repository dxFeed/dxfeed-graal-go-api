// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

/*
#include "dxfg_api.h"
#include <stdlib.h>

// PROFILE_STRINGS and PROFILE_NUMBERS list the getters of a profile handle with the fields of the profile structure.
#define PROFILE_STRINGS(X) \
	X(getType, type) X(getSymbol, symbol) X(getDescription, description) X(getLocalSymbol, local_symbol) \
	X(getLocalDescription, local_description) X(getCountry, country) X(getOPOL, opol) \
	X(getExchangeData, exchange_data) X(getExchanges, exchanges) X(getCurrency, currency) \
	X(getBaseCurrency, base_currency) X(getCFI, cfi) X(getISIN, isin) X(getSEDOL, sedol) X(getCUSIP, cusip) \
	X(getProduct, product) X(getUnderlying, underlying) X(getAdditionalUnderlyings, additional_underlyings) \
	X(getMMY, mmy) X(getOptionType, option_type) X(getExpirationStyle, expiration_style) \
	X(getSettlementStyle, settlement_style) X(getPriceIncrements, price_increments) X(getTradingHours, trading_hours)
#define PROFILE_NUMBERS(X) \
	X(getICB, icb) X(getSIC, sic) X(getMultiplier, multiplier) X(getSPC, spc) X(getExpiration, expiration) \
	X(getLastTrade, last_trade) X(getStrike, strike)

// readProfileFields copies the standard fields of the profile to the zeroed structure, up to the first failure. One
// call from Go instead of one per field. The strings are released with releaseProfileFields, after a failure too.
static int32_t readProfileFields(graal_isolatethread_t *thread, dxfg_v4_instrument_profile_t *profile,
                                 dxfg_v4_instrument_profile_data_t *data) {
	int32_t status = DXFG_EXECUTE_SUCCESSFULLY;
#define READ_STRING(getter, field) \
	if (status == DXFG_EXECUTE_SUCCESSFULLY) { \
		const char *value = NULL; \
		status = dxfg_v4_InstrumentProfile_##getter(thread, profile, &value); \
		data->field = (char *)value; \
	}
#define READ_NUMBER(getter, field) \
	if (status == DXFG_EXECUTE_SUCCESSFULLY) { \
		status = dxfg_v4_InstrumentProfile_##getter(thread, profile, &data->field); \
	}
	PROFILE_STRINGS(READ_STRING)
	PROFILE_NUMBERS(READ_NUMBER)
	return status;
}

static void releaseProfileFields(graal_isolatethread_t *thread, dxfg_v4_instrument_profile_data_t *data) {
#define RELEASE_STRING(getter, field) \
	if (data->field != NULL) { \
		dxfg_v4_String_release(thread, data->field); \
	}
	PROFILE_STRINGS(RELEASE_STRING)
}
*/
import "C"
import (
	"context"
	"log"
	"unsafe"

	"github.com/dxfeed/dxfeed-graal-go-api/v2/pkg/events"
)

// ProfileRequest is a read of the instrument profiles from an address with timeouts.
type ProfileRequest struct {
	Address string
	// Credentials are nil, *ProfilePassword or *ProfileToken.
	Credentials interface{}
	// ConnectTimeout and ReadTimeout are in milliseconds, 0 for no limit; nil is the timeout of QD.
	ConnectTimeout, ReadTimeout *int32
}

// ProfilePassword is the user and the password of a ProfileRequest.
type ProfilePassword struct{ User, Password string }

// ProfileToken is the authorization token of a ProfileRequest.
type ProfileToken struct{ Scheme, Value string }

// profilePromises are the profile requests that run. No endpoint owns them, so the set is never closed.
var profilePromises promiseSet

// Read reads the profiles. When the context is done first, it cancels the request, so that the SDK closes the
// connection, and returns the error of the context. After the shutdown of the SDK it returns ErrShutdown.
func (r *ProfileRequest) Read(ctx context.Context) ([]*events.InstrumentProfile, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := checkNotShutdown(); err != nil {
		return nil, err
	}
	promise, err := r.start()
	if err != nil {
		return nil, err
	}
	result, err := promise.await(ctx)
	if err != nil {
		// The result may have come at the last moment: nobody else releases it.
		go func() {
			<-promise.Done()
			if list, ok := promise.result.(*C.dxfg_v4_instrument_profile_list); ok {
				releaseProfiles(list)
			}
		}()
		return nil, err
	}
	list := result.(*C.dxfg_v4_instrument_profile_list)
	defer releaseProfiles(list)
	return readProfiles(ctx, list)
}

// start makes the request. The promise function of the credentials copies its arguments.
func (r *ProfileRequest) start() (*PromiseHandle, error) {
	connectTimeout, err := timeoutOrDefault(r.ConnectTimeout, "connectTimeout", 30_000)
	if err != nil {
		return nil, err
	}
	readTimeout, err := timeoutOrDefault(r.ReadTimeout, "readTimeout", 60_000)
	if err != nil {
		return nil, err
	}
	var promise *PromiseHandle
	err = executeInIsolateThread(func(thread *isolateThread) error {
		connect, read := C.int32_t(connectTimeout), C.int32_t(readTimeout)
		var strings []string
		switch c := r.Credentials.(type) {
		case *ProfilePassword:
			strings = []string{r.Address, c.User, c.Password}
		case *ProfileToken:
			strings = []string{r.Address, c.Scheme, c.Value}
		default:
			strings = []string{r.Address}
		}
		if err := checkNoNul(strings...); err != nil {
			return err
		}
		args := make([]*C.char, len(strings))
		for i, s := range strings {
			arg, free := cString(s)
			defer free()
			args[i] = arg
		}
		var ptr *C.dxfg_v4_promise_instrument_profiles_t
		var status C.int32_t
		switch r.Credentials.(type) {
		case *ProfilePassword:
			status = C.dxfg_v4_InstrumentProfileReader_readFromFileWithUserAndPasswordPromise(thread.ptr, args[0],
				args[1], args[2], connect, read, &ptr)
		case *ProfileToken:
			var token *C.dxfg_v4_auth_token_t
			if err := checkStatus(thread, C.dxfg_v4_AuthToken_createCustomToken(thread.ptr, args[1], args[2],
				&token)); err != nil {
				return err
			}
			defer releaseJavaObject(thread, unsafe.Pointer(token))
			status = C.dxfg_v4_InstrumentProfileReader_readFromFileWithTokenPromise(thread.ptr, args[0], token,
				connect, read, &ptr)
		default:
			status = C.dxfg_v4_InstrumentProfileReader_readFromFilePromise(thread.ptr, args[0], connect, read, &ptr)
		}
		if err := checkStatus(thread, status); err != nil {
			return err
		}
		var err error
		promise, err = newPromise(thread, &profilePromises, &ptr.base, promiseOfProfiles)
		return err
	})
	return promise, err
}

func timeoutOrDefault(timeout *int32, name string, def int32) (int32, error) {
	if timeout != nil {
		return *timeout, nil
	}
	return urlTimeout(name, def)
}

func releaseProfiles(list *C.dxfg_v4_instrument_profile_list) {
	if list == nil {
		return
	}
	if err := executeInIsolateThread(func(thread *isolateThread) error {
		return checkStatus(thread, C.dxfg_v4_instrument_profile_list_release(thread.ptr, list))
	}); err != nil {
		log.Printf("dxfeed: release instrument profiles: %v", err)
	}
}

// readProfiles copies the profiles of the list to Go, nil for an empty list. It runs on the goroutine of the caller and
// not in the handler of the promise, so that a long list does not hold a thread of the SDK, and the end of the context
// stops it.
func readProfiles(ctx context.Context, list *C.dxfg_v4_instrument_profile_list) ([]*events.InstrumentProfile, error) {
	const batch = 256
	if list == nil || list.size == 0 {
		return nil, nil
	}
	profiles := unsafe.Slice(list.elements, int(list.size))
	result := make([]*events.InstrumentProfile, 0, len(profiles))
	for len(profiles) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		n := len(profiles)
		if n > batch {
			n = batch
		}
		if err := executeInIsolateThread(func(thread *isolateThread) error {
			for _, ptr := range profiles[:n] {
				profile, err := readProfile(thread, (*C.dxfg_v4_instrument_profile_t)(unsafe.Pointer(ptr)))
				if err != nil {
					return err
				}
				result = append(result, profile)
			}
			return nil
		}); err != nil {
			return nil, err
		}
		profiles = profiles[n:]
	}
	return result, nil
}

// readProfile copies the profile of the handle to a Go profile, the same one as goProfile makes of the structure.
func readProfile(thread *isolateThread, ptr *C.dxfg_v4_instrument_profile_t) (*events.InstrumentProfile, error) {
	var data C.dxfg_v4_instrument_profile_data_t
	defer C.releaseProfileFields(thread.ptr, &data)
	if err := checkStatus(thread, C.readProfileFields(thread.ptr, ptr, &data)); err != nil {
		return nil, err
	}
	profile, err := goProfile(thread, &data)
	if err != nil {
		return nil, err
	}
	var names *C.dxfg_v4_string_list
	err = checkStatus(thread, C.dxfg_v4_InstrumentProfile_getNonEmptyCustomFieldNames(thread.ptr, ptr, &names))
	defer releaseStringList(thread, names)
	if err != nil || names == nil || names.size == 0 {
		return profile, err
	}
	fields := make(map[string]string, int(names.size))
	for _, name := range unsafe.Slice(names.elements, int(names.size)) {
		var value *C.char
		if err := checkStatus(thread, C.dxfg_v4_InstrumentProfile_getField(thread.ptr, ptr, name, &value)); err != nil {
			return nil, err
		}
		if value != nil {
			fields[C.GoString(name)] = C.GoString(value)
			C.dxfg_v4_String_release(thread.ptr, value)
		}
	}
	profile.SetCustomFields(fields)
	return profile, nil
}
