package main

import (
	"bytes"
	"testing"
)

func TestLimits(t *testing.T) {
	var d Deployment
	d.Metadata.ResourceVersion = "741"
	for _, v := range []string{"", "-1", "0", "6", "bogus", "2"} {
		d.Metadata.Annotations = map[string]string{"platformcontrolroom.com/min-replicas": v}
		p := patch(d)
		if (p != nil) != (v == "2") {
			t.Fatal(v)
		}
	}
	if !bytes.Contains(patch(d), []byte("741")) {
		t.Fatal("missing version guard")
	}
	d.Spec.Replicas = 3
	if patch(d) != nil {
		t.Fatal("scaled down")
	}
	d.Spec.Replicas = 0
	s := "now"
	d.Metadata.DeletionTimestamp = &s
	if patch(d) != nil {
		t.Fatal("deleting")
	}
}
