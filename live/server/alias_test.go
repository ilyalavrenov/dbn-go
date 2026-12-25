// Copyright (c) 2026 Neomantra Corp

package dbn_live_server

import (
	"time"

	"github.com/NimbleMarkets/dbn-go"
	dbn_live "github.com/NimbleMarkets/dbn-go/live"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("Server symbol aliases", func() {
	It("replays an aliased symbol from its start, mapped to the raw symbol", func() {
		later := syntheticT0 + uint64(time.Second)
		path := writeSyntheticTrades(GinkgoT(), GinkgoT().TempDir(), []uint64{syntheticT0, later})
		addr, stop := startTestServer(ServerConfig{
			Files:   []string{path},
			Aliases: []SymbolAlias{{StypeIn: dbn.SType_Continuous, Symbol: "ES.c.0", RawSymbol: "ESH1"}},
			Clock:   ClockSession,
			AtEnd:   AtEndClose,
		})
		DeferCleanup(stop)

		_, scanner := connectClient(addr, nil, dbn_live.SubscriptionRequestMsg{
			Schema:  "trades",
			StypeIn: dbn.SType_Continuous,
			Symbols: []string{"ES.c.0"},
			Start:   time.Unix(0, int64(later)),
		})
		recs := readUntil(scanner, 2*time.Second, isEndOfReplay)

		Expect(recs[0].rtype).To(Equal(dbn.RType_SymbolMapping))
		var m dbn.SymbolMappingMsg
		Expect(m.Fill_Raw(recs[0].raw)).To(Succeed())
		Expect(m.StypeIn).To(Equal(dbn.SType_Continuous))
		Expect(m.StypeInSymbol).To(Equal("ES.c.0"))
		Expect(m.StypeOutSymbol).To(Equal("ESH1"))

		data := dataRecords(recs)
		Expect(data).To(HaveLen(1))
		Expect(recordTsRecv(data[0].raw)).To(Equal(later))
	})

	DescribeTable("rejects an invalid alias", func(message string, aliases ...SymbolAlias) {
		_, err := NewServer(ServerConfig{Files: []string{testServerFile}, Aliases: aliases})
		Expect(err).To(MatchError(ContainSubstring(message)))
	},
		Entry("of a raw symbol", "stype_in must not be raw_symbol",
			SymbolAlias{StypeIn: dbn.SType_RawSymbol, Symbol: "ESH1", RawSymbol: "ESH1"}),
		Entry("to every symbol", "ALL_SYMBOLS cannot be aliased",
			SymbolAlias{StypeIn: dbn.SType_Continuous, Symbol: "ES.c.0", RawSymbol: allSymbols}),
		Entry("to a raw symbol not in the files", "no file maps the raw symbol",
			SymbolAlias{StypeIn: dbn.SType_Continuous, Symbol: "NQ.c.0", RawSymbol: "NQH1"}),
		Entry("given twice", "symbol is already aliased",
			SymbolAlias{StypeIn: dbn.SType_Continuous, Symbol: "ES.c.0", RawSymbol: "ESH1"},
			SymbolAlias{StypeIn: dbn.SType_Continuous, Symbol: "ES.c.0", RawSymbol: "ESH1"}),
	)
})
