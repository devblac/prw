package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig()
	if cfg.PollIntervalSeconds != 20 {
		t.Errorf("expected default poll interval 20, got %d", cfg.PollIntervalSeconds)
	}
	if cfg.NotificationFilter != NotificationFilterChange {
		t.Errorf("expected default notification filter %q, got %q", NotificationFilterChange, cfg.NotificationFilter)
	}
	if cfg.WatchedPRs == nil {
		t.Error("expected WatchedPRs to be initialized")
	}
	if len(cfg.WatchedPRs) != 0 {
		t.Errorf("expected empty WatchedPRs, got %d items", len(cfg.WatchedPRs))
	}
}

func TestConfigSaveAndLoad(t *testing.T) {
	// Use a temporary directory for testing
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".prw", "config.json")

	// Override ConfigPath for testing
	oldConfigPath := ConfigPath
	defer func() { ConfigPath = oldConfigPath }()
	ConfigPath = func() (string, error) {
		return configPath, nil
	}

	// Create a config
	cfg := &Config{
		PollIntervalSeconds: 30,
		WebhookURL:          "https://example.com/webhook",
		GitHubToken:         "test-token",
		NotificationFilter:  NotificationFilterFail,
		WatchedPRs: []WatchedPR{
			{
				Owner:          "owner",
				Repo:           "repo",
				Number:         123,
				LastKnownSHA:   "abc123",
				LastKnownState: "success",
				Title:          "Test PR",
			},
		},
	}

	// Save it
	if err := cfg.Save(); err != nil {
		t.Fatalf("failed to save config: %v", err)
	}

	// Load it back
	loaded, err := Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	// Verify fields
	if loaded.PollIntervalSeconds != 30 {
		t.Errorf("expected PollIntervalSeconds 30, got %d", loaded.PollIntervalSeconds)
	}
	if loaded.WebhookURL != "https://example.com/webhook" {
		t.Errorf("expected WebhookURL to match, got %s", loaded.WebhookURL)
	}
	if loaded.GitHubToken != "test-token" {
		t.Errorf("expected GitHubToken to match, got %s", loaded.GitHubToken)
	}
	if loaded.NotificationFilter != NotificationFilterFail {
		t.Errorf("expected NotificationFilter to match, got %s", loaded.NotificationFilter)
	}
	if len(loaded.WatchedPRs) != 1 {
		t.Fatalf("expected 1 watched PR, got %d", len(loaded.WatchedPRs))
	}

	pr := loaded.WatchedPRs[0]
	if pr.Owner != "owner" || pr.Repo != "repo" || pr.Number != 123 {
		t.Errorf("PR details don't match: %+v", pr)
	}
}

func TestLoadNonExistentConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".prw", "config.json")

	oldConfigPath := ConfigPath
	defer func() { ConfigPath = oldConfigPath }()
	ConfigPath = func() (string, error) {
		return configPath, nil
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("expected Load to succeed with default config, got error: %v", err)
	}

	if cfg.PollIntervalSeconds != 20 {
		t.Errorf("expected default poll interval, got %d", cfg.PollIntervalSeconds)
	}
	if cfg.NotificationFilter != NotificationFilterChange {
		t.Errorf("expected default notification filter, got %s", cfg.NotificationFilter)
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".prw", "config.json")

	oldConfigPath := ConfigPath
	defer func() { ConfigPath = oldConfigPath }()
	ConfigPath = func() (string, error) {
		return configPath, nil
	}

	// Write invalid JSON
	os.MkdirAll(filepath.Dir(configPath), 0755)
	os.WriteFile(configPath, []byte("{invalid json}"), 0600)

	_, err := Load()
	if err == nil {
		t.Error("expected Load to fail with invalid JSON")
	}
}

func TestAddPR(t *testing.T) {
	cfg := DefaultConfig()

	pr1 := WatchedPR{Owner: "owner", Repo: "repo", Number: 1}
	pr2 := WatchedPR{Owner: "owner", Repo: "repo", Number: 2}
	pr1Duplicate := WatchedPR{Owner: "owner", Repo: "repo", Number: 1}

	if !cfg.AddPR(pr1) {
		t.Error("expected AddPR to return true for new PR")
	}
	if len(cfg.WatchedPRs) != 1 {
		t.Errorf("expected 1 PR, got %d", len(cfg.WatchedPRs))
	}

	if !cfg.AddPR(pr2) {
		t.Error("expected AddPR to return true for second PR")
	}
	if len(cfg.WatchedPRs) != 2 {
		t.Errorf("expected 2 PRs, got %d", len(cfg.WatchedPRs))
	}

	if cfg.AddPR(pr1Duplicate) {
		t.Error("expected AddPR to return false for duplicate PR")
	}
	if len(cfg.WatchedPRs) != 2 {
		t.Errorf("expected 2 PRs after duplicate, got %d", len(cfg.WatchedPRs))
	}
}

func TestRemovePR(t *testing.T) {
	cfg := &Config{
		WatchedPRs: []WatchedPR{
			{Owner: "owner", Repo: "repo", Number: 1},
			{Owner: "owner", Repo: "repo", Number: 2},
		},
	}

	if !cfg.RemovePR("", "owner", "repo", 1) {
		t.Error("expected RemovePR to return true")
	}
	if len(cfg.WatchedPRs) != 1 {
		t.Errorf("expected 1 PR after removal, got %d", len(cfg.WatchedPRs))
	}
	if cfg.WatchedPRs[0].Number != 2 {
		t.Errorf("wrong PR remaining: %+v", cfg.WatchedPRs[0])
	}

	if cfg.RemovePR("", "owner", "repo", 99) {
		t.Error("expected RemovePR to return false for non-existent PR")
	}
}

func TestUpdatePR(t *testing.T) {
	cfg := &Config{
		WatchedPRs: []WatchedPR{
			{Owner: "owner", Repo: "repo", Number: 1, LastKnownState: "pending"},
		},
	}

	cfg.UpdatePR("owner", "repo", 1, "newsha", "success")

	pr := cfg.WatchedPRs[0]
	if pr.LastKnownSHA != "newsha" {
		t.Errorf("expected SHA to be updated, got %s", pr.LastKnownSHA)
	}
	if pr.LastKnownState != "success" {
		t.Errorf("expected state to be updated, got %s", pr.LastKnownState)
	}
	if pr.LastChecked.IsZero() {
		t.Error("expected LastChecked to be set")
	}
}

func TestGetToken(t *testing.T) {
	// Clear environment variable
	oldToken := os.Getenv("GITHUB_TOKEN")
	os.Unsetenv("GITHUB_TOKEN")
	defer func() {
		if oldToken != "" {
			os.Setenv("GITHUB_TOKEN", oldToken)
		}
	}()

	tests := []struct {
		name        string
		configToken string
		envToken    string
		expected    string
	}{
		{
			name:        "config token takes precedence",
			configToken: "config-token",
			envToken:    "env-token",
			expected:    "config-token",
		},
		{
			name:        "env token when config is empty",
			configToken: "",
			envToken:    "env-token",
			expected:    "env-token",
		},
		{
			name:        "empty when both empty",
			configToken: "",
			envToken:    "",
			expected:    "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envToken != "" {
				os.Setenv("GITHUB_TOKEN", tt.envToken)
			} else {
				os.Unsetenv("GITHUB_TOKEN")
			}

			cfg := &Config{GitHubToken: tt.configToken}
			token := cfg.GetToken()
			if token != tt.expected {
				t.Errorf("expected token %q, got %q", tt.expected, token)
			}
		})
	}
}

func TestConfigJSONMarshaling(t *testing.T) {
	now := time.Now().Truncate(time.Second)
	cfg := &Config{
		PollIntervalSeconds: 30,
		WebhookURL:          "https://example.com",
		GitHubToken:         "token",
		WatchedPRs: []WatchedPR{
			{
				Owner:          "owner",
				Repo:           "repo",
				Number:         1,
				LastKnownSHA:   "sha",
				LastKnownState: "success",
				LastChecked:    now,
				Title:          "Test",
			},
		},
	}

	data, err := json.Marshal(cfg)
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	var decoded Config
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if decoded.PollIntervalSeconds != cfg.PollIntervalSeconds {
		t.Error("PollIntervalSeconds not preserved")
	}
	if decoded.WebhookURL != cfg.WebhookURL {
		t.Error("WebhookURL not preserved")
	}
	if len(decoded.WatchedPRs) != 1 {
		t.Fatalf("expected 1 PR, got %d", len(decoded.WatchedPRs))
	}
}

func TestLoadWithMissingPollInterval(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".prw", "config.json")

	oldConfigPath := ConfigPath
	defer func() { ConfigPath = oldConfigPath }()
	ConfigPath = func() (string, error) {
		return configPath, nil
	}

	// Write config without poll_interval_seconds
	os.MkdirAll(filepath.Dir(configPath), 0755)
	os.WriteFile(configPath, []byte(`{"webhook_url":"test","watched_prs":[]}`), 0600)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	// Should apply default
	if cfg.PollIntervalSeconds != 20 {
		t.Errorf("expected default poll interval 20, got %d", cfg.PollIntervalSeconds)
	}
	if cfg.NotificationFilter != NotificationFilterChange {
		t.Errorf("expected default notification filter, got %s", cfg.NotificationFilter)
	}
}

func TestSaveCreatesDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "nonexistent", ".prw", "config.json")

	oldConfigPath := ConfigPath
	defer func() { ConfigPath = oldConfigPath }()
	ConfigPath = func() (string, error) {
		return configPath, nil
	}

	cfg := DefaultConfig()
	err := cfg.Save()
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify file was created
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		t.Error("config file was not created")
	}
}

func TestConfigPathError(t *testing.T) {
	// Temporarily break ConfigPath
	oldConfigPath := ConfigPath
	defer func() { ConfigPath = oldConfigPath }()
	ConfigPath = func() (string, error) {
		return "", fmt.Errorf("test error")
	}

	_, err := Load()
	if err == nil {
		t.Error("expected Load to fail when ConfigPath fails")
	}

	cfg := DefaultConfig()
	err = cfg.Save()
	if err == nil {
		t.Error("expected Save to fail when ConfigPath fails")
	}
}

func TestNormalizeNotificationFilter(t *testing.T) {
	tests := []struct {
		value    string
		expected string
	}{
		{"fail", NotificationFilterFail},
		{"success", NotificationFilterSuccess},
		{"change", NotificationFilterChange},
		{"", NotificationFilterChange},
		{"  SUCCESS ", NotificationFilterSuccess},
		{"unknown", NotificationFilterChange},
	}

	for _, tt := range tests {
		result := normalizeNotificationFilter(tt.value)
		if result != tt.expected {
			t.Errorf("normalizeNotificationFilter(%q) = %q, expected %q", tt.value, result, tt.expected)
		}
	}
}

func TestNormalizeNotificationFilterExported(t *testing.T) {
	if got := NormalizeNotificationFilter("FAIL"); got != NotificationFilterFail {
		t.Errorf("expected FAIL to normalize to %s, got %s", NotificationFilterFail, got)
	}
	if got := NormalizeNotificationFilter("unknown"); got != NotificationFilterChange {
		t.Errorf("expected unknown to normalize to %s, got %s", NotificationFilterChange, got)
	}
}

func TestSaveWriteError(t *testing.T) {
	tmpDir := t.TempDir()
	// Point ConfigPath to a directory path; writing to a directory should fail.
	configPath := filepath.Join(tmpDir, "config_as_dir")
	os.MkdirAll(configPath, 0755)

	oldConfigPath := ConfigPath
	defer func() { ConfigPath = oldConfigPath }()
	ConfigPath = func() (string, error) {
		return configPath, nil
	}

	cfg := DefaultConfig()
	err := cfg.Save()
	if err == nil {
		t.Fatal("expected Save to fail when target path is a directory, got nil")
	}
}

func TestLoadReadError(t *testing.T) {
	tmpDir := t.TempDir()
	// Use a directory path so os.ReadFile returns an error that is not IsNotExist.
	configPath := filepath.Join(tmpDir, "config_dir")
	os.MkdirAll(configPath, 0755)

	oldConfigPath := ConfigPath
	defer func() { ConfigPath = oldConfigPath }()
	ConfigPath = func() (string, error) {
		return configPath, nil
	}

	_, err := Load()
	if err == nil {
		t.Fatal("expected Load to fail when config path is a directory, got nil")
	}
}

func TestIsValidNotificationFilter(t *testing.T) {
	tests := []struct {
		value    string
		expected bool
	}{
		{"fail", true},
		{"success", true},
		{"change", true},
		{"FAIL", true},     // case insensitive
		{"SUCCESS", true},  // case insensitive
		{"CHANGE", true},   // case insensitive
		{"  fail  ", true}, // whitespace trimmed
		{"", false},
		{"unknown", false},
		{"invalid", false},
		{"fail ", true},    // trailing space
		{" success", true}, // leading space
	}

	for _, tt := range tests {
		result := IsValidNotificationFilter(tt.value)
		if result != tt.expected {
			t.Errorf("IsValidNotificationFilter(%q) = %v, expected %v", tt.value, result, tt.expected)
		}
	}
}

func TestLoadWithNilWatchedPRs(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, ".prw", "config.json")

	oldConfigPath := ConfigPath
	defer func() { ConfigPath = oldConfigPath }()
	ConfigPath = func() (string, error) {
		return configPath, nil
	}

	// Write config with null watched_prs
	os.MkdirAll(filepath.Dir(configPath), 0755)
	os.WriteFile(configPath, []byte(`{"poll_interval_seconds":20,"watched_prs":null}`), 0600)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	// Should initialize to empty slice
	if cfg.WatchedPRs == nil {
		t.Error("expected WatchedPRs to be initialized to empty slice, got nil")
	}
	if len(cfg.WatchedPRs) != 0 {
		t.Errorf("expected empty WatchedPRs, got %d items", len(cfg.WatchedPRs))
	}
}

func TestUpdatePR_NonExistent(t *testing.T) {
	cfg := &Config{
		WatchedPRs: []WatchedPR{
			{Owner: "owner1", Repo: "repo1", Number: 1},
		},
	}

	// Update a PR that doesn't exist - should not panic or error
	cfg.UpdatePR("owner2", "repo2", 2, "sha123", "success")

	// Original PR should be unchanged
	if len(cfg.WatchedPRs) != 1 {
		t.Errorf("expected 1 PR, got %d", len(cfg.WatchedPRs))
	}
	if cfg.WatchedPRs[0].LastKnownState != "" {
		t.Errorf("expected unchanged state, got %s", cfg.WatchedPRs[0].LastKnownState)
	}
}

func TestRemovePR_LastItem(t *testing.T) {
	cfg := &Config{
		WatchedPRs: []WatchedPR{
			{Owner: "owner", Repo: "repo", Number: 1},
		},
	}

	if !cfg.RemovePR("", "owner", "repo", 1) {
		t.Error("expected RemovePR to return true")
	}
	if len(cfg.WatchedPRs) != 0 {
		t.Errorf("expected 0 PRs after removal, got %d", len(cfg.WatchedPRs))
	}
}

func TestAddPR_EmptyList(t *testing.T) {
	cfg := &Config{
		WatchedPRs: []WatchedPR{},
	}

	pr := WatchedPR{Owner: "owner", Repo: "repo", Number: 1}
	if !cfg.AddPR(pr) {
		t.Error("expected AddPR to return true for empty list")
	}
	if len(cfg.WatchedPRs) != 1 {
		t.Errorf("expected 1 PR, got %d", len(cfg.WatchedPRs))
	}
}
