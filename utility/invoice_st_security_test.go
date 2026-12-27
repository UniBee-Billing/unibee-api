package utility

import (
	"strings"
	"testing"
	"time"
)

func TestSecurityBatchThreeInvoiceCredentialFormat(t *testing.T) {
	before := time.Now().Format("20060102")
	value := CreateInvoiceSt()
	after := time.Now().Format("20060102")
	if len(value) != 40 || !strings.HasPrefix(value, "iv") {
		t.Fatal("invoice credential format changed")
	}
	if value[2:10] != before && value[2:10] != after {
		t.Fatal("date prefix changed")
	}
	for _, c := range value[10:] {
		if !strings.ContainsRune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789", c) {
			t.Fatal("alphabet changed")
		}
	}
}
