// A namespace-scoped controller for opted-in demo deployments.
package main

import (
	"encoding/json"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"time"
)

type Deployment struct {
	Metadata struct {
		Name              string
		ResourceVersion   string
		Annotations       map[string]string
		DeletionTimestamp *string
	}
	Spec struct{ Replicas int }
}

func patch(d Deployment) []byte {
	target, err := strconv.Atoi(d.Metadata.Annotations["platformcontrolroom.com/min-replicas"])
	if err != nil || target < 1 || target > 5 || d.Spec.Replicas >= target || d.Metadata.DeletionTimestamp != nil {
		return nil
	}
	body, _ := json.Marshal([]map[string]any{
		{"op": "test", "path": "/metadata/resourceVersion", "value": d.Metadata.ResourceVersion},
		{"op": "replace", "path": "/spec/replicas", "value": target},
	})
	return body
}

func reconcile(ns string) {
	args := []string{"-n", ns, "--request-timeout=5s"}
	out, err := exec.Command("kubectl", append(args, "get", "deployments", "-o", "json")...).Output()
	if err != nil {
		log.Print(err)
		return
	}
	var list struct{ Items []Deployment }
	if err = json.Unmarshal(out, &list); err != nil {
		log.Print(err)
		return
	}
	for _, d := range list.Items {
		if payload := patch(d); payload != nil {
			start := time.Now()
			err := exec.Command("kubectl", append(args, "patch", "deployment", d.Metadata.Name, "--type=json", "-p", string(payload))...).Run()
			log.Printf("deployment=%s patch_duration=%s error=%v", d.Metadata.Name, time.Since(start), err)
		}
	}
}
func main() {
	ns := os.Getenv("WATCH_NAMESPACE")
	if len(ns) > 63 || !regexp.MustCompile("^[a-z0-9]([-a-z0-9]*[a-z0-9])?$").MatchString(ns) {
		log.Fatal("set WATCH_NAMESPACE")
	}
	for {
		reconcile(ns)
		time.Sleep(2 * time.Second)
	}
}
