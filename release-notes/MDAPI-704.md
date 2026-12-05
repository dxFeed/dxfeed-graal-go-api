* **\[MDAPI-704]\[GO]** `model.OrderBookModel` is the order book of a symbol as the Java `OrderBookModel` builds it:
  the composite, regional, aggregate and individual orders chosen by a filter (`GetFilter`, `SetFilter`), the lot
  size (`GetLotSize`, `SetLotSize`), the snapshots of the buy and sell orders (`GetBuyOrders`, `GetSellOrders`), a
  listener of changes, `Attach`, `Detach`, `Clear` and `Close`. Its methods may be called from any goroutine.
  * The new `order-book-model` sample prints the book with a filter; it runs offline.
