// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package native

/*
#include "dxfg_api.h"
#include <stdlib.h>
extern void OnLoginRequest(graal_isolatethread_t *thread, dxfg_v4_login_request_t *request, char *reason, void *user_data);
*/
import "C"
import (
	"errors"
	"unsafe"
)

// LoginDispatcher receives the login requests of a login handler. OnLoginRequest runs on the thread of the
// connection, which receives nothing until it returns: it must not block. It owns the request.
type LoginDispatcher interface {
	OnLoginRequest(request *LoginRequestHandle, reason string)
}

// LoginHandlerHandle is a login handler of the SDK (dxfg_v4_LoginHandler_new).
type LoginHandlerHandle struct {
	nativeListener
}

// LoginRequestHandle is a login request of a server; release it with Free.
type LoginRequestHandle struct {
	handle Handler
}

//export OnLoginRequest
func OnLoginRequest(thread *C.graal_isolatethread_t, request *C.dxfg_v4_login_request_t, reason *C.char,
	userData unsafe.Pointer) {
	defer recoverCallback("login handler")
	dispatcher, ok := Restore(userData).(LoginDispatcher)
	if !ok {
		// The SDK fails the requests of a released handler; the handle only needs to be released.
		releaseJavaObject(&isolateThread{ptr: thread}, unsafe.Pointer(request))
		return
	}
	dispatcher.OnLoginRequest(&LoginRequestHandle{handle: NewJavaHandle(unsafe.Pointer(request))}, C.GoString(reason))
}

// withToken calls fn with a Java token parsed from the value of an HTTP Authorization header, or with nil for a nil
// authorization, and releases the token after the call.
func withToken(thread *isolateThread, authorization *string, fn func(token *C.dxfg_v4_auth_token_t) C.int32_t) error {
	if authorization == nil {
		return checkStatus(thread, fn(nil))
	}
	ptr, free := cString(*authorization)
	defer free()
	var token *C.dxfg_v4_auth_token_t
	if err := checkStatus(thread, C.dxfg_v4_AuthToken_valueOf(thread.ptr, ptr, &token)); err != nil {
		return err
	}
	defer releaseJavaObject(thread, unsafe.Pointer(token))
	return checkStatus(thread, fn(token))
}

// NewLoginHandler creates a login handler of the name with the initial token (the value of an HTTP Authorization
// header, nil for none); the dispatcher gets its login requests.
func NewLoginHandler(name string, authorization *string, dispatcher LoginDispatcher) (*LoginHandlerHandle, error) {
	if err := checkNotShutdown(); err != nil {
		return nil, err
	}
	if err := checkNoNul(name); err != nil {
		return nil, err
	}
	if authorization != nil {
		if err := checkNoNul(*authorization); err != nil {
			return nil, err
		}
	}
	userData := Save(dispatcher)
	var h *C.dxfg_v4_login_handler_t
	err := executeInIsolateThread(func(thread *isolateThread) error {
		namePtr, freeName := cString(name)
		defer freeName()
		return withToken(thread, authorization, func(token *C.dxfg_v4_auth_token_t) C.int32_t {
			return C.dxfg_v4_LoginHandler_new(thread.ptr, namePtr, token, (*[0]byte)(C.OnLoginRequest), userData, &h)
		})
	})
	if h == nil {
		Unref(userData)
		if err == nil {
			err = errors.New("native: the SDK returned no login handler")
		}
		return nil, err
	}
	handler := &LoginHandlerHandle{nativeListener{handle: NewJavaHandle(unsafe.Pointer(h)), userData: userData}}
	if err != nil {
		return nil, errors.Join(err, handler.Release())
	}
	return handler, nil
}

// SetToken replaces the current token of the handler (the value of an HTTP Authorization header); nil clears it.
func (h *LoginHandlerHandle) SetToken(authorization *string) error {
	if authorization != nil {
		if err := checkNoNul(*authorization); err != nil {
			return err
		}
	}
	return executeInIsolateThread(func(thread *isolateThread) error {
		ptr := h.handle.Ptr()
		if ptr == nil {
			return errors.New("native: the login handler is released")
		}
		return withToken(thread, authorization, func(token *C.dxfg_v4_auth_token_t) C.int32_t {
			return C.dxfg_v4_LoginHandler_setToken(thread.ptr, (*C.dxfg_v4_login_handler_t)(ptr), token)
		})
	})
}

// Complete answers the request with a token (the value of an HTTP Authorization header).
func (r *LoginRequestHandle) Complete(authorization string) error {
	if err := checkNoNul(authorization); err != nil {
		return err
	}
	return executeInIsolateThread(func(thread *isolateThread) error {
		ptr := r.handle.Ptr()
		if ptr == nil {
			return errors.New("native: the login request is released")
		}
		return withToken(thread, &authorization, func(token *C.dxfg_v4_auth_token_t) C.int32_t {
			return C.dxfg_v4_LoginRequest_complete(thread.ptr, (*C.dxfg_v4_login_request_t)(ptr), token)
		})
	})
}

// Fail fails the request; the SDK logs the message.
func (r *LoginRequestHandle) Fail(message string) error {
	if err := checkNoNul(message); err != nil {
		return err
	}
	return executeInIsolateThread(func(thread *isolateThread) error {
		ptr := r.handle.Ptr()
		if ptr == nil {
			return errors.New("native: the login request is released")
		}
		messagePtr, free := cString(message)
		defer free()
		return checkStatus(thread, C.dxfg_v4_LoginRequest_fail(thread.ptr, (*C.dxfg_v4_login_request_t)(ptr),
			messagePtr))
	})
}

// Free releases the handle of the request; it does not answer the request. Later calls do nothing.
func (r *LoginRequestHandle) Free() error {
	return r.handle.Free()
}
