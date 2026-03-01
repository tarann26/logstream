package unit

import (
	"os"
	"strings"
	"testing"
)

func TestDockerfileExists(t *testing.T) {
	_, err := os.Stat("../../Dockerfile")
	if err != nil {
		t.Fatalf("Dockerfile does not exist: %v", err)
	}
}

func TestDockerfileHasTwoStages(t *testing.T) {
	data, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatalf("failed to read Dockerfile: %v", err)
	}
	content := string(data)
	if !strings.Contains(content, "FROM golang:1.22") {
		t.Error("Dockerfile does not contain 'FROM golang:1.22'")
	}
	if !strings.Contains(content, "FROM alpine") {
		t.Error("Dockerfile does not contain 'FROM alpine'")
	}
}

func TestDockerfileCGODisabled(t *testing.T) {
	data, err := os.ReadFile("../../Dockerfile")
	if err != nil {
		t.Fatalf("failed to read Dockerfile: %v", err)
	}
	if !strings.Contains(string(data), "CGO_ENABLED=0") {
		t.Error("Dockerfile does not set CGO_ENABLED=0")
	}
}

func TestCIYMLExists(t *testing.T) {
	_, err := os.Stat("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatalf(".github/workflows/ci.yml does not exist: %v", err)
	}
}

func TestCIYMLRunsTests(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatalf("failed to read ci.yml: %v", err)
	}
	if !strings.Contains(string(data), "go test") {
		t.Error("ci.yml does not contain 'go test'")
	}
}

func TestCIYMLRunsVet(t *testing.T) {
	data, err := os.ReadFile("../../.github/workflows/ci.yml")
	if err != nil {
		t.Fatalf("failed to read ci.yml: %v", err)
	}
	if !strings.Contains(string(data), "go vet") {
		t.Error("ci.yml does not contain 'go vet'")
	}
}

func TestADRFilesExist(t *testing.T) {
	adrs := []string{
		"../../docs/decisions/adr-001-kafka.md",
		"../../docs/decisions/adr-002-elasticsearch.md",
		"../../docs/decisions/adr-003-grpc.md",
	}
	for _, path := range adrs {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("ADR file %s does not exist: %v", path, err)
		}
	}
}

func TestReadmeExists(t *testing.T) {
	_, err := os.Stat("../../README.md")
	if err != nil {
		t.Fatalf("README.md does not exist: %v", err)
	}
}

func TestReadmeHasUsage(t *testing.T) {
	data, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatalf("failed to read README.md: %v", err)
	}
	if !strings.Contains(string(data), "logstream tail") {
		t.Error("README.md does not contain 'logstream tail'")
	}
}
