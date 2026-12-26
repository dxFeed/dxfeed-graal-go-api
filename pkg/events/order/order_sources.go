// Copyright (c) 2026 Devexperts LLC.
// SPDX-License-Identifier: MPL-2.0

package order

var (
	defaultSource = newOrderSourceWithIDNameFlags(0, "DEFAULT",
		pubOrder|pubAnalyticOrder|pubOtcMarketsOrder|pubSpreadOrder|fullOrderBook)

	/// Bid side of a composite ``Quote``
	///
	/// It is a synthetic source.
	/// The subscription on composite ``Quote`` event is observed when this source is subscribed to.
	compsoiteBid = newOrderSourceWithIDNameFlags(1, "COMPOSITE_BID", 0)
	/// Ask side of a composite ``Quote``.
	/// It is a synthetic source.
	/// The subscription on composite ``Quote`` event is observed when this source is subscribed to.
	compsoiteAsk = newOrderSourceWithIDNameFlags(2, "COMPOSITE_ASK", 0)
	/// Bid side of a regional ``Quote``.
	/// It is a synthetic source.
	/// The subscription on regional ``Quote`` event is observed when this source is subscribed to.

	regionalBid = newOrderSourceWithIDNameFlags(3, "REGIONAL_BID", 0)
	/// Ask side of a regional ``Quote``.
	/// It is a synthetic source.
	/// The subscription on regional ``Quote`` event is observed when this source is subscribed to.

	regionalAsk = newOrderSourceWithIDNameFlags(4, "REGIONAL_ASK", 0)
	/// Bid side of an aggregate order book (futures depth and NASDAQ Level II).
	/// This source cannot be directly published via dxFeed API, but otherwise it is fully operational.
	agregateBid = newOrderSourceWithIDNameFlags(5, "AGGREGATE_BID", 0)

	/// Ask side of an aggregate order book (futures depth and NASDAQ Level II).
	/// This source cannot be directly published via dxFeed API, but otherwise it is fully operational.
	agregateAsk = newOrderSourceWithIDNameFlags(6, "AGGREGATE_ASK", 0)

	// The composite quote: a synthetic unitary source of both sides. It cannot be published to; subscribing to it
	// observes the subscription on the composite Quote.
	composite = newOrderSourceWithIDNameFlags(7, "COMPOSITE", 0)

	// The regional quotes: a synthetic unitary source of both sides. It cannot be published to; subscribing to it
	// observes the subscription on the regional Quote.
	regional = newOrderSourceWithIDNameFlags(8, "REGIONAL", 0)

	// The aggregate order book (futures depth and NASDAQ Level II): a unitary source of both sides. It cannot be
	// published to, but otherwise it is fully operational.
	aggregate = newOrderSourceWithIDNameFlags(9, "AGGREGATE", 0)

	/// NASDAQ Total View.
	ntvL3 = newOrderSourceName("NTV", pubOrder|fullOrderBook)

	/// NASDAQ Total View. Record for price level book.
	ntvL2 = newOrderSourceName("ntv", pubOrder)

	/// NASDAQ Futures Exchange.
	nfxL3 = newOrderSourceName("NFX", pubOrder)

	/// NASDAQ eSpeed.
	espdL3 = newOrderSourceName("ESPD", pubOrder)

	/// NASDAQ Fixed Income.
	xnfiL3 = newOrderSourceName("XNFI", pubOrder)

	/// Intercontinental Exchange.
	iceL3 = newOrderSourceName("ICE", pubOrder)

	/// International Securities Exchange.
	iseL3 = newOrderSourceName("ISE", pubOrder|pubSpreadOrder)

	/// Direct-Edge EDGA Exchange.
	deaL3 = newOrderSourceName("DEA", pubOrder)

	/// Direct-Edge EDGX Exchange.
	dexL3 = newOrderSourceName("DEX", pubOrder)

	/// Bats BYX Exchange.
	byxL3 = newOrderSourceName("BYX", pubOrder)

	/// Bats BZX Exchange.
	bzxL3 = newOrderSourceName("BZX", pubOrder)

	/// Bats Europe BXE Exchange.
	bateL3 = newOrderSourceName("BATE", pubOrder)

	/// Bats Europe CXE Exchange.
	chixL3 = newOrderSourceName("CHIX", pubOrder)

	/// Bats Europe DXE Exchange.
	ceuxL3 = newOrderSourceName("CEUX", pubOrder)

	/// Bats Europe TRF.
	bxtrL3 = newOrderSourceName("BXTR", pubOrder)

	/// Borsa Istanbul Exchange.
	istL3 = newOrderSourceName("IST", pubOrder)

	/// Borsa Istanbul Exchange. Record for particular top 20 order book.
	bi20L3 = newOrderSourceName("BI20", pubOrder)

	/// ABE (abe.io) exchange.
	abeL3 = newOrderSourceName("ABE", pubOrder)

	/// FAIR (FairX) exchange.
	fairL3 = newOrderSourceName("FAIR", pubOrder)

	/// CME Globex.
	glbxL3 = newOrderSourceName("GLBX", pubOrder|pubAnalyticOrder)

	/// CME Globex. Record for price level book.
	glbxL2 = newOrderSourceName("glbx", pubOrder)

	/// Eris Exchange group of companies.
	erisL3 = newOrderSourceName("ERIS", pubOrder)

	/// Eurex Exchange.
	xeurL3 = newOrderSourceName("XEUR", pubOrder)

	/// Eurex Exchange. Record for price level book.
	xeurL2 = newOrderSourceName("xeur", pubOrder)

	/// CBOE Futures Exchange.
	cfeL3 = newOrderSourceName("CFE", pubOrder)

	/// CBOE Options C2 Exchange.
	c20xL3 = newOrderSourceName("C2OX", pubOrder)

	/// Small Exchange.
	smfeL3 = newOrderSourceName("SMFE", pubOrder)

	/// Small Exchange. Record for price level book.
	smfeL2 = newOrderSourceName("smfe", pubOrder)

	/// Investors exchange. Record for price level book.
	iexL2 = newOrderSourceName("iex", pubOrder)

	/// Members Exchange.
	memxL3 = newOrderSourceName("MEMX", pubOrder)

	/// Members Exchange. Record for price level book.
	memxL2 = newOrderSourceName("memx", pubOrder)

	// Direct-Edge EDGX Exchange. Record for price level book.
	dexL2 = newOrderSourceName("dex", pubOrder)

	// Bats BZX Exchange. Record for price level book.
	bzxL2 = newOrderSourceName("bzx", pubOrder)

	// Blue Ocean Technologies Alternative Trading System.
	oceaL3 = newOrderSourceName("OCEA", pubOrder)

	// Blue Ocean Technologies Alternative Trading System. Record for price level book.
	oceaL2 = newOrderSourceName("ocea", pubOrder)

	// Pink Sheets (stocks traded over the counter). Record for price level book; Order and OtcMarketsOrder events
	// are publishable.
	pinkL2 = newOrderSourceName("pink", pubOrder|pubOtcMarketsOrder)

	// NYSE Arca traded securities.
	arcaL3 = newOrderSourceName("ARCA", pubOrder)

	// NYSE Arca traded securities. Record for price level book.
	arcaL2 = newOrderSourceName("arca", pubOrder)

	// Cboe European Derivatives.
	cedxL3 = newOrderSourceName("CEDX", pubOrder)

	// Cboe European Derivatives. Record for price level book.
	cedxL2 = newOrderSourceName("cedx", pubOrder)

	// IG CFDs Gate.
	igcL3 = newOrderSourceName("IGC", pubOrder)

	// IG CFDs Gate. Record for price level book.
	igcL2 = newOrderSourceName("igc", pubOrder)

	// EDX Exchange.
	edxL3 = newOrderSourceName("EDX", pubOrder)

	// EDX Exchange. Record for price level book.
	edxL2 = newOrderSourceName("edx", pubOrder)

	// Nuam Exchange Gate.
	nuamL3 = newOrderSourceName("NUAM", pubOrder|fullOrderBook)

	// Nuam Exchange Gate. Record for price level book.
	nuamL2 = newOrderSourceName("nuam", pubOrder)

	// MOON ATS.
	moonL3 = newOrderSourceName("MOON", pubOrder)

	// MOON ATS. Record for price level book.
	moonL2 = newOrderSourceName("moon", pubOrder)

	// OTC Overnight.
	otcmL3 = newOrderSourceName("OTCM", pubOrder)

	// OTC Overnight. Record for price level book.
	otcmL2 = newOrderSourceName("otcm", pubOrder)

	// Bruce book.
	bossL3 = newOrderSourceName("BOSS", pubOrder)

	// Bruce book. Record for price level book.
	bossL2 = newOrderSourceName("boss", pubOrder)

	// Cboe NEO book.
	neoL3 = newOrderSourceName("NEO", pubOrder)

	// Cboe NEO book. Record for price level book.
	neoL2 = newOrderSourceName("neo", pubOrder)

	// Toronto Stock Exchange.
	tsxL3 = newOrderSourceName("TSX", pubOrder|fullOrderBook)

	// Toronto Stock Exchange. Record for price level book.
	tsxL2 = newOrderSourceName("tsx", pubOrder)

	// TSX Venture Exchange.
	tsxvL3 = newOrderSourceName("TSXV", pubOrder|fullOrderBook)

	// TSX Venture Exchange. Record for price level book.
	tsxvL2 = newOrderSourceName("tsxv", pubOrder)
)

// Default returns the default order source.
func Default() *Source {
	return defaultSource
}

// CompsoiteBid returns the order source for the bid side of a composite quote.
func CompsoiteBid() *Source {
	return compsoiteBid
}

// CompsoiteAsk returns the order source for the ask side of a composite quote.
func CompsoiteAsk() *Source {
	return compsoiteAsk
}

// RegionalBid returns the order source for the bid side of a regional quote.
func RegionalBid() *Source {
	return regionalBid
}

// RegionalAsk returns the order source for the ask side of a regional quote.
func RegionalAsk() *Source {
	return regionalAsk
}

// AgregateBid returns the order source for the aggregate bid side.
func AgregateBid() *Source {
	return agregateBid
}

// AgregateAsk returns the order source for the aggregate ask side.
func AgregateAsk() *Source {
	return agregateAsk
}

// Composite returns the unitary order source of both sides of the composite quote.
func Composite() *Source {
	return composite
}

// Regional returns the unitary order source of both sides of the regional quotes.
func Regional() *Source {
	return regional
}

// Aggregate returns the unitary order source of both sides of the aggregate order book.
func Aggregate() *Source {
	return aggregate
}

// NtvL2 returns the NTV order source (price level book).
func NtvL2() *Source {
	return ntvL2
}

// NtvL3 returns the NTV order source (individual orders).
func NtvL3() *Source {
	return ntvL3
}

// NfxL3 returns the NFX order source (individual orders).
func NfxL3() *Source {
	return nfxL3
}

// EspdL3 returns the ESPD order source (individual orders).
func EspdL3() *Source {
	return espdL3
}

// XnfiL3 returns the XNFI order source (individual orders).
func XnfiL3() *Source {
	return xnfiL3
}

// IceL3 returns the ICE order source (individual orders).
func IceL3() *Source {
	return iceL3
}

// IseL3 returns the ISE order source (individual orders).
func IseL3() *Source {
	return iseL3
}

// DeaL3 returns the DEA order source (individual orders).
func DeaL3() *Source {
	return deaL3
}

// DexL3 returns the DEX order source (individual orders).
func DexL3() *Source {
	return dexL3
}

// ByxL3 returns the BYX order source (individual orders).
func ByxL3() *Source {
	return byxL3
}

// BzxL3 returns the BZX order source (individual orders).
func BzxL3() *Source {
	return bzxL3
}

// BateL3 returns the BATE order source (individual orders).
func BateL3() *Source {
	return bateL3
}

// ChixL3 returns the CHIX order source (individual orders).
func ChixL3() *Source {
	return chixL3
}

// CeuxL3 returns the CEUX order source (individual orders).
func CeuxL3() *Source {
	return ceuxL3
}

// BxtrL3 returns the BXTR order source (individual orders).
func BxtrL3() *Source {
	return bxtrL3
}

// IstL3 returns the IST order source (individual orders).
func IstL3() *Source {
	return istL3
}

// Bi20L3 returns the BI20 order source (individual orders).
func Bi20L3() *Source {
	return bi20L3
}

// AbeL3 returns the ABE order source (individual orders).
func AbeL3() *Source {
	return abeL3
}

// FairL3 returns the FAIR order source (individual orders).
func FairL3() *Source {
	return fairL3
}

// GlbxL3 returns the GLBX order source (individual orders).
func GlbxL3() *Source {
	return glbxL3
}

// GlbxL2 returns the GLBX order source (price level book).
func GlbxL2() *Source {
	return glbxL2
}

// ErisL3 returns the ERIS order source (individual orders).
func ErisL3() *Source {
	return erisL3
}

// XeurL2 returns the XEUR order source (price level book).
func XeurL2() *Source {
	return xeurL2
}

// XeurL3 returns the XEUR order source (individual orders).
func XeurL3() *Source {
	return xeurL3
}

// CfeL3 returns the CFE order source (individual orders).
func CfeL3() *Source {
	return cfeL3
}

// C20xL3 returns the C2OX order source (individual orders).
func C20xL3() *Source {
	return c20xL3
}

// SmfeL2 returns the SMFE order source (price level book).
func SmfeL2() *Source {
	return smfeL2
}

// SmfeL3 returns the SMFE order source (individual orders).
func SmfeL3() *Source {
	return smfeL3
}

// IexL2 returns the IEX order source (price level book).
func IexL2() *Source {
	return iexL2
}

// MemxL2 returns the MEMX order source (price level book).
func MemxL2() *Source {
	return memxL2
}

// MemxL3 returns the MEMX order source (individual orders).
func MemxL3() *Source {
	return memxL3
}

// DexL2 returns the DEX order source (price level book).
func DexL2() *Source {
	return dexL2
}

// BzxL2 returns the BZX order source (price level book).
func BzxL2() *Source {
	return bzxL2
}

// OceaL3 returns the OCEA order source (individual orders).
func OceaL3() *Source {
	return oceaL3
}

// OceaL2 returns the OCEA order source (price level book).
func OceaL2() *Source {
	return oceaL2
}

// PinkL2 returns the PINK order source (price level book).
func PinkL2() *Source {
	return pinkL2
}

// ArcaL3 returns the ARCA order source (individual orders).
func ArcaL3() *Source {
	return arcaL3
}

// ArcaL2 returns the ARCA order source (price level book).
func ArcaL2() *Source {
	return arcaL2
}

// CedxL3 returns the CEDX order source (individual orders).
func CedxL3() *Source {
	return cedxL3
}

// CedxL2 returns the CEDX order source (price level book).
func CedxL2() *Source {
	return cedxL2
}

// IgcL3 returns the IGC order source (individual orders).
func IgcL3() *Source {
	return igcL3
}

// IgcL2 returns the IGC order source (price level book).
func IgcL2() *Source {
	return igcL2
}

// EdxL3 returns the EDX order source (individual orders).
func EdxL3() *Source {
	return edxL3
}

// EdxL2 returns the EDX order source (price level book).
func EdxL2() *Source {
	return edxL2
}

// NuamL3 returns the NUAM order source (individual orders).
func NuamL3() *Source {
	return nuamL3
}

// NuamL2 returns the NUAM order source (price level book).
func NuamL2() *Source {
	return nuamL2
}

// MoonL3 returns the MOON order source (individual orders).
func MoonL3() *Source {
	return moonL3
}

// MoonL2 returns the MOON order source (price level book).
func MoonL2() *Source {
	return moonL2
}

// OtcmL3 returns the OTCM order source (individual orders).
func OtcmL3() *Source {
	return otcmL3
}

// OtcmL2 returns the OTCM order source (price level book).
func OtcmL2() *Source {
	return otcmL2
}

// BossL3 returns the BOSS order source (individual orders).
func BossL3() *Source {
	return bossL3
}

// BossL2 returns the BOSS order source (price level book).
func BossL2() *Source {
	return bossL2
}

// NeoL3 returns the NEO order source (individual orders).
func NeoL3() *Source {
	return neoL3
}

// NeoL2 returns the NEO order source (price level book).
func NeoL2() *Source {
	return neoL2
}

// TsxL3 returns the TSX order source (individual orders).
func TsxL3() *Source {
	return tsxL3
}

// TsxL2 returns the TSX order source (price level book).
func TsxL2() *Source {
	return tsxL2
}

// TsxvL3 returns the TSXV order source (individual orders).
func TsxvL3() *Source {
	return tsxvL3
}

// TsxvL2 returns the TSXV order source (price level book).
func TsxvL2() *Source {
	return tsxvL2
}
