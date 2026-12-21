package devices

import (
	"bytes"
	"strings"
	"testing"
)

func TestPrintDisks(t *testing.T) {
	data := []byte(`[
 {"Index":0,"Manufacturer":" Example ","Model":"Sample SSD","Size":107374182400,
 "Volumes":[{"Size":1000,"FreeSpace":500},{"Size":3000,"FreeSpace":500}]},
 {"Index":2,"Manufacturer":null,"Model":"External","Size":null,"Volumes":[]}
 ]`)
	var out bytes.Buffer
	if err := printDisks(&out, data); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Name:             Disk 0", "Vendor:           Example", "Model:            Sample SSD", "100 GB", "25%", "Remaining bytes:  1000", "Name:             Disk 2", "Vendor:           N/A", "Remaining:        N/A"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %q in %s", want, out.String())
		}
	}
}

func TestInvalidDiskOutput(t *testing.T) {
	for _, s := range []string{"[]", "null", "not JSON"} {
		var out bytes.Buffer
		if err := printDisks(&out, []byte(s)); err == nil || out.Len() != 0 {
			t.Errorf("unexpected result for %q", s)
		}
	}
}
