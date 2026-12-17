package main

// Logica AWS indipendente dalla GUI: compila su qualsiasi OS, così i test
// girano anche senza walk.

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

// ------------------------------------------------------------------ types

type Instance struct {
	ID           string
	Name         string
	InstanceType string
	State        string
	PublicIP     string
	PrivateIP    string
	LaunchTime   string
}

// StateLabel restituisce lo stato con un indicatore grafico.
func (i *Instance) StateLabel() string {
	switch types.InstanceStateName(i.State) {
	case types.InstanceStateNameRunning:
		return "● Running"
	case types.InstanceStateNameStopped:
		return "○ Stopped"
	case types.InstanceStateNamePending:
		return "◌ Pending"
	case types.InstanceStateNameStopping:
		return "◌ Stopping"
	case types.InstanceStateNameShuttingDown:
		return "◌ Shutting down"
	case types.InstanceStateNameTerminated:
		return "✕ Terminated"
	default:
		return i.State
	}
}

// isStableState indica se lo stato non è transitorio.
func isStableState(state string) bool {
	switch types.InstanceStateName(state) {
	case types.InstanceStateNameRunning,
		types.InstanceStateNameStopped,
		types.InstanceStateNameTerminated:
		return true
	}
	return false
}

// ------------------------------------------------------------------ regioni

const fallbackRegion = "eu-central-1"

// Regioni commerciali AWS. Alcune sono opt-in e vanno abilitate sull'account.
// Le regioni configurate nei profili vengono aggiunte da mergeRegions.
var awsRegions = []string{
	"eu-central-1", "eu-central-2", "eu-west-1", "eu-west-2", "eu-west-3",
	"eu-south-1", "eu-south-2", "eu-north-1",
	"us-east-1", "us-east-2", "us-west-1", "us-west-2",
	"ca-central-1", "ca-west-1", "mx-central-1", "sa-east-1",
	"ap-south-1", "ap-south-2", "ap-east-1", "ap-east-2",
	"ap-southeast-1", "ap-southeast-2", "ap-southeast-3", "ap-southeast-4",
	"ap-southeast-5", "ap-southeast-6", "ap-southeast-7",
	"ap-northeast-1", "ap-northeast-2", "ap-northeast-3",
	"me-south-1", "me-central-1", "il-central-1", "af-south-1",
}

// mergeRegions aggiunge a base le regioni extra non ancora presenti.
func mergeRegions(base []string, extra ...string) []string {
	out := append([]string(nil), base...)
	for _, r := range extra {
		if r != "" && regionIndex(out, r) < 0 {
			out = append(out, r)
		}
	}
	return out
}

// regionIndex restituisce la posizione di region in regions, o -1.
func regionIndex(regions []string, region string) int {
	for i, r := range regions {
		if r == region {
			return i
		}
	}
	return -1
}

// ------------------------------------------------------------------ profili

// sharedFile restituisce il percorso di un file di configurazione AWS,
// rispettando la variabile d'ambiente che lo sovrascrive.
func sharedFile(envVar, name string) string {
	if p := os.Getenv(envVar); p != "" {
		return p
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".aws", name)
}

// hasSharedConfig indica se esiste almeno uno dei file di configurazione AWS.
func hasSharedConfig() bool {
	for _, f := range []string{
		sharedFile("AWS_SHARED_CREDENTIALS_FILE", "credentials"),
		sharedFile("AWS_CONFIG_FILE", "config"),
	} {
		if f == "" {
			continue
		}
		if _, err := os.Stat(f); err == nil {
			return true
		}
	}
	return false
}

// loadProfiles legge i profili da ~/.aws/credentials e ~/.aws/config.
// "default" è sempre il primo, se presente; il risultato non è mai vuoto.
func loadProfiles() []string {
	var all []string
	if data, err := os.ReadFile(sharedFile("AWS_SHARED_CREDENTIALS_FILE", "credentials")); err == nil {
		all = append(all, parseProfileNames(string(data), false)...)
	}
	if data, err := os.ReadFile(sharedFile("AWS_CONFIG_FILE", "config")); err == nil {
		all = append(all, parseProfileNames(string(data), true)...)
	}
	return normalizeProfiles(all)
}

// parseProfileNames estrae i nomi dei profili da un file INI di AWS.
// Nel file config le sezioni sono "[default]" e "[profile nome]"; le altre
// (sso-session, services, ...) non sono profili e vengono ignorate.
func parseProfileNames(data string, isConfig bool) []string {
	var names []string
	for _, line := range strings.Split(data, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "[") || !strings.HasSuffix(line, "]") {
			continue
		}
		section := strings.TrimSpace(line[1 : len(line)-1])
		if isConfig && section != "default" {
			rest, ok := strings.CutPrefix(section, "profile ")
			if !ok {
				continue
			}
			section = strings.TrimSpace(rest)
		}
		if section != "" {
			names = append(names, section)
		}
	}
	return names
}

// normalizeProfiles rimuove i duplicati, ordina e mette "default" in testa.
func normalizeProfiles(names []string) []string {
	seen := map[string]bool{}
	var out []string
	hasDefault := false
	for _, n := range names {
		if seen[n] {
			continue
		}
		seen[n] = true
		if n == "default" {
			hasDefault = true
			continue
		}
		out = append(out, n)
	}
	sort.Strings(out)
	if hasDefault || len(out) == 0 {
		out = append([]string{"default"}, out...)
	}
	return out
}

// profileRegion restituisce la regione configurata per il profilo, o "".
func profileRegion(profile string) string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	sc, err := config.LoadSharedConfigProfile(ctx, profile)
	if err != nil {
		return ""
	}
	return sc.Region
}

// ------------------------------------------------------------------ EC2

func newEC2Client(ctx context.Context, profile, region string) (*ec2.Client, error) {
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithSharedConfigProfile(profile),
		config.WithRegion(region),
	)
	if err != nil {
		return nil, err
	}
	return ec2.NewFromConfig(cfg), nil
}

// fetchInstances scarica tutte le istanze della regione, gestendo la paginazione.
func fetchInstances(ctx context.Context, api ec2.DescribeInstancesAPIClient) ([]Instance, error) {
	var list []Instance
	p := ec2.NewDescribeInstancesPaginator(api, &ec2.DescribeInstancesInput{})
	for p.HasMorePages() {
		page, err := p.NextPage(ctx)
		if err != nil {
			return nil, err
		}
		for _, r := range page.Reservations {
			for _, in := range r.Instances {
				list = append(list, instanceFromEC2(in))
			}
		}
	}
	sortInstances(list)
	return list, nil
}

func instanceFromEC2(in types.Instance) Instance {
	inst := Instance{
		ID:           aws.ToString(in.InstanceId),
		InstanceType: string(in.InstanceType),
		PublicIP:     "-",
		PrivateIP:    aws.ToString(in.PrivateIpAddress),
	}
	if in.State != nil {
		inst.State = string(in.State.Name)
	}
	if in.PublicIpAddress != nil {
		inst.PublicIP = aws.ToString(in.PublicIpAddress)
	}
	if in.LaunchTime != nil {
		inst.LaunchTime = in.LaunchTime.Local().Format("2006-01-02 15:04")
	}
	for _, tag := range in.Tags {
		if aws.ToString(tag.Key) == "Name" {
			inst.Name = aws.ToString(tag.Value)
			break
		}
	}
	if inst.Name == "" {
		inst.Name = inst.ID
	}
	return inst
}

// sortInstances ordina per nome (senza distinguere maiuscole) e poi per ID.
func sortInstances(list []Instance) {
	sort.SliceStable(list, func(a, b int) bool {
		na, nb := strings.ToLower(list[a].Name), strings.ToLower(list[b].Name)
		if na != nb {
			return na < nb
		}
		return list[a].ID < list[b].ID
	})
}

// findInstance restituisce l'indice dell'istanza con quell'ID, o -1.
func findInstance(list []Instance, id string) int {
	if id == "" {
		return -1
	}
	for i := range list {
		if list[i].ID == id {
			return i
		}
	}
	return -1
}
