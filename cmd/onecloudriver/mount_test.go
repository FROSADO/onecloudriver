package main

import (
	"math"
	"testing"
	"time"

	"github.com/frosado/onecloudriver/internal/auth"
	"github.com/frosado/onecloudriver/internal/fs"
	"github.com/spf13/cobra"
)

// buildPersistedMountConfig must NOT write CacheDir back to the account
// config when --cache-dir was given: it is a session-only override, and a
// temporary path (e.g. /tmp/...) must not poison future mounts (issue #85).
func TestBuildPersistedMountConfig_CacheDirFlagNotPersisted(t *testing.T) {
	persisted := auth.AccountPersistedConfig{
		DefaultMountpoint: "/home/me/OneDrive",
		CacheDir:          "/home/me/.cache/onecloudriver/me@example.com",
		CacheTTL:          60 * time.Second,
	}
	config := fs.MountConfig{
		CacheDir:           "/tmp/session-cache",
		CacheTTL:           5 * time.Minute,
		CacheMaxEntries:    500,
		CacheMaxSize:       1 << 30,
		DeltaInterval:      2 * time.Minute,
		MaxUploadsInFlight: 3,
		MaxUploadRetries:   7,
		GraphRetries:       4,
		HTTPTimeout:        20 * time.Second,
	}

	got := buildPersistedMountConfig(persisted, "/new/mountpoint", config, "/tmp/session-cache")

	// The flag value must not be persisted: the previous configured value stays.
	if got.CacheDir != persisted.CacheDir {
		t.Errorf("CacheDir persisted despite --cache-dir flag: got %q, want %q (unchanged)",
			got.CacheDir, persisted.CacheDir)
	}
	// All other fields are safe scalars and must be saved.
	if got.DefaultMountpoint != "/new/mountpoint" {
		t.Errorf("DefaultMountpoint: got %q, want %q", got.DefaultMountpoint, "/new/mountpoint")
	}
	if got.CacheTTL != config.CacheTTL {
		t.Errorf("CacheTTL: got %v, want %v", got.CacheTTL, config.CacheTTL)
	}
	if got.CacheMaxEntries != config.CacheMaxEntries {
		t.Errorf("CacheMaxEntries: got %d, want %d", got.CacheMaxEntries, config.CacheMaxEntries)
	}
	if got.CacheMaxSize != config.CacheMaxSize {
		t.Errorf("CacheMaxSize: got %d, want %d", got.CacheMaxSize, config.CacheMaxSize)
	}
	if got.DeltaInterval != config.DeltaInterval {
		t.Errorf("DeltaInterval: got %v, want %v", got.DeltaInterval, config.DeltaInterval)
	}
	if got.MaxUploadsInFlight != config.MaxUploadsInFlight {
		t.Errorf("MaxUploadsInFlight: got %d, want %d", got.MaxUploadsInFlight, config.MaxUploadsInFlight)
	}
	if got.MaxUploadRetries != config.MaxUploadRetries {
		t.Errorf("MaxUploadRetries: got %d, want %d", got.MaxUploadRetries, config.MaxUploadRetries)
	}
	if got.GraphRetries != config.GraphRetries {
		t.Errorf("GraphRetries: got %d, want %d", got.GraphRetries, config.GraphRetries)
	}
	if got.HTTPTimeout != config.HTTPTimeout {
		t.Errorf("HTTPTimeout: got %v, want %v", got.HTTPTimeout, config.HTTPTimeout)
	}
}

// Without --cache-dir the (possibly flag-overridden) CacheDir is persisted
// as before, keeping the existing persistence semantics for the default path.
func TestBuildPersistedMountConfig_NoFlagPersistsCacheDir(t *testing.T) {
	persisted := auth.AccountPersistedConfig{CacheDir: "/old/cache"}
	config := fs.MountConfig{CacheDir: "/home/me/.cache/onecloudriver/me@example.com"}

	got := buildPersistedMountConfig(persisted, "/mp", config, "")

	if got.CacheDir != config.CacheDir {
		t.Errorf("CacheDir: got %q, want %q (persisted when no flag is given)",
			got.CacheDir, config.CacheDir)
	}
}

// An empty persisted CacheDir stays empty when --cache-dir is given (it must
// not be populated with the session-only path).
func TestBuildPersistedMountConfig_CacheDirFlagWithEmptyPersisted(t *testing.T) {
	persisted := auth.AccountPersistedConfig{}
	config := fs.MountConfig{CacheDir: "/tmp/session-cache"}

	got := buildPersistedMountConfig(persisted, "/mp", config, "/tmp/session-cache")

	if got.CacheDir != "" {
		t.Errorf("CacheDir: got %q, want \"\" (never populated from a session-only flag)", got.CacheDir)
	}
}

// TestBuildPersistedMountConfig_PreWarmDepth verifies that PreWarmDepth is persisted.
func TestBuildPersistedMountConfig_PreWarmDepth(t *testing.T) {
	persisted := auth.AccountPersistedConfig{}
	config := fs.MountConfig{
		PreWarmDepth: 5, // New setting from flag
	}

	got := buildPersistedMountConfig(persisted, "/mp", config, "")

	if got.PreWarmDepth == nil || *got.PreWarmDepth != config.PreWarmDepth {
		t.Errorf("PreWarmDepth: got %v, want %d (persisted from config)", got.PreWarmDepth, config.PreWarmDepth)
	}
}

// TestBuildPersistedMountConfig_PreWarmDepthDisable verifies that an explicit
// 0 is persisted as a pointer to 0 (disable), not dropped as a zero value.
func TestBuildPersistedMountConfig_PreWarmDepthDisable(t *testing.T) {
	persisted := auth.AccountPersistedConfig{}
	config := fs.MountConfig{
		PreWarmDepth: 0, // Explicitly disabled
	}

	got := buildPersistedMountConfig(persisted, "/mp", config, "")

	if got.PreWarmDepth == nil || *got.PreWarmDepth != 0 {
		t.Errorf("PreWarmDepth: got %v, want pointer to 0 (disable persisted)", got.PreWarmDepth)
	}
}

// TestApplyPreWarmDepthFlag verifies that --pre-warm-depth only overrides the
// config when explicitly set, so an explicit 0 disables pre-warming.
func TestApplyPreWarmDepthFlag(t *testing.T) {
	newCmd := func() *cobra.Command {
		cmd := &cobra.Command{}
		cmd.Flags().Int("pre-warm-depth", 0, "")
		return cmd
	}

	t.Run("not set uses default", func(t *testing.T) {
		cmd := newCmd()
		cfg := fs.MountConfig{PreWarmDepth: 2}
		if err := applyPreWarmDepthFlag(cmd, &cfg); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.PreWarmDepth != 2 {
			t.Errorf("PreWarmDepth: got %d, want 2 (unchanged when flag not set)", cfg.PreWarmDepth)
		}
	})

	t.Run("explicit 0 disables", func(t *testing.T) {
		cmd := newCmd()
		if err := cmd.Flags().Set("pre-warm-depth", "0"); err != nil {
			t.Fatalf("Set: %v", err)
		}
		cfg := fs.MountConfig{PreWarmDepth: 2}
		if err := applyPreWarmDepthFlag(cmd, &cfg); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.PreWarmDepth != 0 {
			t.Errorf("PreWarmDepth: got %d, want 0 (disabled)", cfg.PreWarmDepth)
		}
	})

	t.Run("explicit value", func(t *testing.T) {
		cmd := newCmd()
		if err := cmd.Flags().Set("pre-warm-depth", "3"); err != nil {
			t.Fatalf("Set: %v", err)
		}
		cfg := fs.MountConfig{PreWarmDepth: 2}
		if err := applyPreWarmDepthFlag(cmd, &cfg); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.PreWarmDepth != 3 {
			t.Errorf("PreWarmDepth: got %d, want 3", cfg.PreWarmDepth)
		}
	})

	t.Run("out of range", func(t *testing.T) {
		for _, v := range []string{"-1", "11"} {
			cmd := newCmd()
			if err := cmd.Flags().Set("pre-warm-depth", v); err != nil {
				t.Fatalf("Set %s: %v", v, err)
			}
			cfg := fs.MountConfig{PreWarmDepth: 2}
			if err := applyPreWarmDepthFlag(cmd, &cfg); err == nil {
				t.Errorf("expected error for --pre-warm-depth %s, got nil", v)
			}
		}
	})
}

// TestParseCacheMaxSize covers the --cache-max-size parsing and the overflow
// guard (gosec G115, issue #169): values above math.MaxInt64 must be rejected
// instead of wrapping around to a negative "unlimited" size.
func TestParseCacheMaxSize(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		{name: "plain bytes", input: "1024", want: 1024},
		{name: "SI megabytes", input: "500MB", want: 500_000_000},
		{name: "binary gibibytes", input: "1GiB", want: 1 << 30},
		{name: "max int64", input: "9223372036854775807", want: math.MaxInt64},
		{name: "max int64 exceeded by one", input: "9223372036854775808", wantErr: true},
		{name: "far above int64", input: "100EiB", wantErr: true},
		{name: "negative", input: "-1GB", wantErr: true},
		{name: "not a size", input: "lots", wantErr: true},
		{name: "empty", input: "", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseCacheMaxSize(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseCacheMaxSize(%q) = %d, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseCacheMaxSize(%q) unexpected error: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("parseCacheMaxSize(%q) = %d, want %d", tt.input, got, tt.want)
			}
		})
	}
}
