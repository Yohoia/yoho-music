package plugin

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"yoho-music/internal/local"
)

const (
	OfficialRegistry = "Yohoia/yoho-music-plugin"
	registryCDN      = "https://cdn.jsdelivr.net/gh/" + OfficialRegistry + "@main/index.json"
	registryRaw      = "https://raw.githubusercontent.com/" + OfficialRegistry + "/main/index.json"
	maxRegistrySize  = 2 << 20
)

type Category string

const (
	Domestic Category = "domestic"
	Global   Category = "global"
	Podcast  Category = "podcast"
)

type Registry struct {
	SchemaVersion int             `json:"schemaVersion"`
	ReleaseTag    string          `json:"releaseTag"`
	UpdatedAt     time.Time       `json:"updatedAt"`
	Plugins       []RegistryEntry `json:"plugins"`
}

type RegistryEntry struct {
	ID              string      `json:"id"`
	Name            string      `json:"name"`
	Version         string      `json:"version"`
	Description     string      `json:"description"`
	Category        Category    `json:"category"`
	MinAppVersion   string      `json:"minAppVersion"`
	License         string      `json:"license"`
	DownloadURL     string      `json:"downloadUrl"`
	SHA256          string      `json:"sha256"`
	Size            int64       `json:"size"`
	Permissions     Permissions `json:"permissions"`
	NavigationCount int         `json:"navigationCount"`
}

func (e RegistryEntry) Matches(query string, category Category) bool {
	if category != "" && e.Category != category {
		return false
	}
	query = strings.ToLower(strings.TrimSpace(query))
	return query == "" || strings.Contains(strings.ToLower(strings.Join(
		[]string{e.Name, e.ID, e.Description, string(e.Category)}, " ")), query)
}

var registryClient = &http.Client{Timeout: 12 * time.Second}

// FetchRegistry asks the CDN first, falling back to GitHub Raw if it fails or is empty.
func FetchRegistry() (*Registry, error) {
	return fetchRegistry(registryCDN, registryRaw)
}

func fetchRegistry(primary, fallback string) (*Registry, error) {
	first, err := readRegistry(primary)
	if err == nil && len(first.Plugins) > 0 {
		return first, nil
	}
	second, fallbackErr := readRegistry(fallback)
	if fallbackErr == nil {
		return second, nil
	}
	if err == nil {
		return first, nil
	}
	return nil, errors.Join(err, fallbackErr)
}

func readRegistry(address string) (*Registry, error) {
	res, err := registryClient.Get(address)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("plugin registry at %s returned %s", address, res.Status)
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, maxRegistrySize+1))
	if err != nil {
		return nil, err
	}
	if len(b) > maxRegistrySize {
		return nil, errors.New("plugin registry is too large")
	}
	return parseRegistry(b)
}

func parseRegistry(b []byte) (*Registry, error) {
	var index Registry
	if err := json.Unmarshal(b, &index); err != nil {
		return nil, err
	}
	if index.SchemaVersion != 1 || index.Plugins == nil {
		return nil, errors.New("invalid or unsupported plugin registry")
	}
	seen := make(map[string]bool, len(index.Plugins))
	for _, e := range index.Plugins {
		id := strings.ToLower(e.ID)
		if !pluginName.MatchString(e.ID) || id == local.ID || seen[id] || e.Name == "" || e.Version == "" {
			return nil, fmt.Errorf("invalid or duplicate plugin registry entry %q", e.ID)
		}
		if _, err := e.archiveDigest(); err != nil {
			return nil, err
		}
		seen[id] = true
	}
	return &index, nil
}

func (e RegistryEntry) archiveDigest() ([sha256.Size]byte, error) {
	var digest [sha256.Size]byte
	address, err := url.Parse(e.DownloadURL)
	if err != nil || address.Scheme != "https" || address.Hostname() == "" || address.User != nil {
		return digest, fmt.Errorf("invalid download URL for plugin %q", e.ID)
	}
	if len(e.SHA256) != hex.EncodedLen(len(digest)) {
		return digest, fmt.Errorf("invalid SHA-256 for plugin %q", e.ID)
	}
	if _, err := hex.Decode(digest[:], []byte(e.SHA256)); err != nil {
		return digest, fmt.Errorf("invalid SHA-256 for plugin %q", e.ID)
	}
	return digest, nil
}

var ErrRegistryChecksum = errors.New("plugin archive SHA-256 does not match the registry")

// FetchRegistryPlugin stages an official connector. The archive is verified before unpacking.
func FetchRegistryPlugin(e RegistryEntry, dir string) (*Pending, error) {
	if _, ok := versionNumbers(appVersion); ok && e.MinAppVersion != "" && IsNewer(e.MinAppVersion, appVersion) {
		return nil, &NeedsNewerApp{Plugin: e.Name, Version: e.MinAppVersion}
	}
	want, err := e.archiveDigest()
	if err != nil {
		return nil, err
	}
	return pending(dir, func(tmp string) (*Pending, error) {
		archive := filepath.Join(tmp, "archive.zip")
		if err := download(e.DownloadURL, archive); err != nil {
			return nil, err
		}
		if err := verifyRegistryArchive(archive, want); err != nil {
			return nil, err
		}
		unpacked := filepath.Join(tmp, "unpacked")
		if err := unzip(archive, unpacked); err != nil {
			return nil, fmt.Errorf("unpacking %s: %w", e.ID, err)
		}
		p, err := checked(unpacked, tmp, e.ID, &Pending{
			Release:  Release{Version: e.Version},
			registry: OfficialRegistry,
		})
		if err != nil {
			return nil, err
		}
		if p.Manifest.ID != e.ID || p.Manifest.Version != e.Version {
			return nil, fmt.Errorf("plugin manifest %s %s does not match the registry entry %s %s",
				p.Manifest.ID, p.Manifest.Version, e.ID, e.Version)
		}
		return p, nil
	})
}

func verifyRegistryArchive(path string, want [sha256.Size]byte) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, f); err != nil {
		return err
	}
	if [sha256.Size]byte(hash.Sum(nil)) != want {
		return ErrRegistryChecksum
	}
	return nil
}
