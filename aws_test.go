package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

func TestParseProfileNamesCredentials(t *testing.T) {
	data := "[default]\r\naws_access_key_id = X\r\n\r\n[work]\nkey=1\n# [commento]\n[ spazi ]\n"
	got := parseProfileNames(data, false)
	want := []string{"default", "work", "spazi"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestParseProfileNamesConfig(t *testing.T) {
	data := `[default]
region = eu-west-1
[profile sso-dev]
sso_session = corp
[sso-session corp]
sso_region = eu-west-1
[services local]
[profile  prod ]
`
	got := parseProfileNames(data, true)
	want := []string{"default", "sso-dev", "prod"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestNormalizeProfiles(t *testing.T) {
	cases := []struct {
		in, want []string
	}{
		{nil, []string{"default"}},
		{[]string{"b", "default", "a", "b"}, []string{"default", "a", "b"}},
		{[]string{"z", "a"}, []string{"a", "z"}},
	}
	for _, c := range cases {
		if got := normalizeProfiles(c.in); !reflect.DeepEqual(got, c.want) {
			t.Errorf("normalizeProfiles(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestMergeRegions(t *testing.T) {
	base := []string{"eu-west-1", "us-east-1"}
	got := mergeRegions(base, "", "us-east-1", "xx-test-1", "xx-test-1")
	want := []string{"eu-west-1", "us-east-1", "xx-test-1"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if len(base) != 2 {
		t.Fatalf("mergeRegions ha modificato la slice di partenza: %v", base)
	}
	if regionIndex(awsRegions, fallbackRegion) < 0 {
		t.Fatalf("%s manca in awsRegions", fallbackRegion)
	}
}

func TestInstanceFromEC2(t *testing.T) {
	launch := time.Date(2026, 1, 2, 3, 4, 0, 0, time.Local)
	in := types.Instance{
		InstanceId:       aws.String("i-123"),
		InstanceType:     types.InstanceTypeT3Micro,
		State:            &types.InstanceState{Name: types.InstanceStateNameRunning},
		PublicIpAddress:  aws.String("1.2.3.4"),
		PrivateIpAddress: aws.String("10.0.0.1"),
		LaunchTime:       &launch,
		Tags: []types.Tag{
			{Key: aws.String("env"), Value: aws.String("prod")},
			{Key: aws.String("Name"), Value: aws.String("web")},
		},
	}
	got := instanceFromEC2(in)
	want := Instance{
		ID: "i-123", Name: "web", InstanceType: "t3.micro", State: "running",
		PublicIP: "1.2.3.4", PrivateIP: "10.0.0.1", LaunchTime: "2026-01-02 03:04",
	}
	if got != want {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

func TestInstanceFromEC2Minimal(t *testing.T) {
	got := instanceFromEC2(types.Instance{InstanceId: aws.String("i-9")})
	if got.Name != "i-9" || got.PublicIP != "-" || got.State != "" {
		t.Fatalf("valori di default errati: %+v", got)
	}
}

func TestSortAndFind(t *testing.T) {
	list := []Instance{
		{ID: "i-3", Name: "beta"},
		{ID: "i-2", Name: "Alpha"},
		{ID: "i-1", Name: "alpha"},
	}
	sortInstances(list)
	var ids []string
	for _, i := range list {
		ids = append(ids, i.ID)
	}
	if want := []string{"i-1", "i-2", "i-3"}; !reflect.DeepEqual(ids, want) {
		t.Fatalf("ordine %v, want %v", ids, want)
	}
	if findInstance(list, "i-3") != 2 || findInstance(list, "nope") != -1 || findInstance(list, "") != -1 {
		t.Fatal("findInstance errato")
	}
}

func TestStates(t *testing.T) {
	for _, s := range []string{"running", "stopped", "terminated"} {
		if !isStableState(s) {
			t.Errorf("%s dovrebbe essere stabile", s)
		}
	}
	for _, s := range []string{"pending", "stopping", "shutting-down", ""} {
		if isStableState(s) {
			t.Errorf("%s non dovrebbe essere stabile", s)
		}
	}
	i := Instance{State: "shutting-down"}
	if i.StateLabel() != "◌ Shutting down" {
		t.Errorf("label errata: %s", i.StateLabel())
	}
}

func TestHasSharedConfig(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("AWS_SHARED_CREDENTIALS_FILE", filepath.Join(dir, "credentials"))
	t.Setenv("AWS_CONFIG_FILE", filepath.Join(dir, "config"))
	if hasSharedConfig() {
		t.Fatal("nessun file presente, atteso false")
	}
	if err := os.WriteFile(filepath.Join(dir, "config"), []byte("[default]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !hasSharedConfig() {
		t.Fatal("config presente, atteso true")
	}
}
