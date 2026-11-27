package main

import (
	"fmt"
	"testing"
)

func TestEdits(t *testing.T) {
	fmt.Printf("%q\n", editPayloadsIni("[AutoRun]\n/data/payloads/onefamily.bin = 1\n", true))
	fmt.Printf("%q\n", editPayloadsIni("", true))
	fmt.Printf("%q\n", editPayloadsIni("[AutoRun]\n/data/payloads/wagnerpad.bin = 0\n/data/payloads/x.bin = 1\n", true))
	fmt.Printf("%q\n", editPayloadsIni("[AutoRun]\n/data/payloads/wagnerpad.bin = 1\n/data/payloads/x.bin = 1\n", false))
	fmt.Printf("%q\n", editPluginsIni("\xef\xbb\xbf[default]\n/data/GoldHEN/plugins/fliprate_remover.prx\n\n[CUSA11379]\n/data/GoldHEN/plugins/wagnerpad.prx\n", true))
	fmt.Printf("%q\n", editPluginsIni("", true))
	fmt.Printf("%q\n", editPluginsIni("\xef\xbb\xbf[default]\n/data/GoldHEN/plugins/wagnerpad.prx\n/data/GoldHEN/plugins/a.prx\n", false))
}
