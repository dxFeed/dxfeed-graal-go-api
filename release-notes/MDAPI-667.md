* **\[MDAPI-667]\[GO]** A login handler renews the token of the connections and answers the login requests of a server
  from Go code (experimental)
  * `api.NewLoginHandler` creates a handler with an initial token and a function that gets each login request of a
    server on a goroutine of its own; the request is answered with `Complete` (a token) or `Fail`, from any goroutine.
    `SetToken` renews the current token, `Address` makes the address for `DXEndpoint.Connect`, and `Close` fails the
    pending requests.
  * The handler, its request and its errors (`api.ErrLoginHandlerClosed`, `api.ErrLoginRequestAnswered`) are
    experimental, as in the Graal Native SDK: they may change or be removed in a minor release. `HOW_TO_DEVELOP.md`
    describes the convention.
  * The `login-handler` sample answers the login requests of a local publisher that requires a login; README.md has
    a section on login handlers.
