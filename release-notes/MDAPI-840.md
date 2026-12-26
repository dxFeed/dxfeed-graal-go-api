* **\[MDAPI-840]\[GO]** The login handler is no longer experimental: `api.LoginHandler`, `api.LoginRequest`,
  `api.NewLoginHandler`, `api.ErrLoginHandlerClosed` and `api.ErrLoginRequestAnswered` keep their names and signatures
  in the minor releases, as the rest of the API does. Their behavior has not changed.
  * The documentation tells when a dxLink server asks for a token again and why the token of a live connection should
    not be cleared.
