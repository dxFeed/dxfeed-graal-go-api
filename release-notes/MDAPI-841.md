* **\[MDAPI-841]\[GO]** `ipf.IPFSymbolFilter`: a filter that accepts the symbols of an instrument profile file or URL,
  also with attributes such as `AAPL{=d}`. Create it with `ipf.NewIPFSymbolFilter("ipf[<address>,update=1h]")` and
  close it when it is no longer needed.
  * `Update` reads the source again if it has changed, `ForceUpdate` always. If it cannot be read, the filter keeps its
    symbols and the call returns an error, except `Update` with the option `schedule`: compare `LastChecked`.
  * A filter that no feed or address uses does not update on its own.
  * `NumberOfSymbols`, `LastModified`, `LastLoaded`, `LastChecked`, `UpdatePeriod` and `IsDynamic` return its state.
