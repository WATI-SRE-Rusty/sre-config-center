package adapter

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

var ErrInvalidReference = errors.New("invalid adapter reference")
var ErrRevisionConflict = errors.New("native revision conflict")

func stringField(values map[string]any, key string) (string, error) {
	value, ok := values[key].(string)
	if !ok || strings.TrimSpace(value) == "" {
		return "", fmt.Errorf("%w: missing %s", ErrInvalidReference, key)
	}
	return strings.TrimSpace(value), nil
}

func optionalStringField(values map[string]any, key string) string {
	value, _ := values[key].(string)
	return strings.TrimSpace(value)
}

func stringSliceField(values map[string]any, key string) []string {
	raw, ok := values[key].([]any)
	if !ok {
		if single := optionalStringField(values, key); single != "" {
			return []string{single}
		}
		return nil
	}
	out := make([]string, 0, len(raw))
	for _, item := range raw {
		if value, ok := item.(string); ok && strings.TrimSpace(value) != "" {
			out = append(out, strings.TrimSpace(value))
		}
	}
	return out
}

func masked(value string) string {
	if value == "" {
		return ""
	}
	return "******"
}

func hashString(prefix string, content string) string {
	sum := sha256.Sum256([]byte(content))
	return prefix + ":" + hex.EncodeToString(sum[:])
}

func stableJSON(values map[string]string) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	ordered := make(map[string]string, len(values))
	for _, key := range keys {
		ordered[key] = values[key]
	}
	raw, _ := json.Marshal(ordered)
	return string(raw)
}

func parseStringMap(content string) (map[string]string, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return map[string]string{}, nil
	}
	var values map[string]string
	if err := json.Unmarshal([]byte(content), &values); err == nil {
		return values, nil
	}
	out := map[string]string{}
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			parts = strings.SplitN(line, "=", 2)
		}
		if len(parts) != 2 {
			return nil, ErrInvalidReference
		}
		out[strings.TrimSpace(parts[0])] = strings.Trim(strings.TrimSpace(parts[1]), `"`)
	}
	return out, nil
}

func renderStringMap(values map[string]string) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	lines := make([]string, 0, len(keys))
	for _, key := range keys {
		lines = append(lines, key+": "+values[key])
	}
	return strings.Join(lines, "\n")
}

func safePath(root string, rel string) (string, error) {
	if strings.TrimSpace(root) == "" || strings.TrimSpace(rel) == "" {
		return "", ErrInvalidReference
	}
	cleanRoot, err := filepath.Abs(root)
	if err != nil {
		return "", err
	}
	full, err := filepath.Abs(filepath.Join(cleanRoot, rel))
	if err != nil {
		return "", err
	}
	if full != cleanRoot && !strings.HasPrefix(full, cleanRoot+string(os.PathSeparator)) {
		return "", ErrInvalidReference
	}
	return full, nil
}

func fileRevision(prefix string, content []byte, info os.FileInfo) string {
	sum := sha256.Sum256(content)
	mtime := int64(0)
	if info != nil {
		mtime = info.ModTime().UTC().Unix()
	}
	return fmt.Sprintf("%s:%s:%d", prefix, hex.EncodeToString(sum[:]), mtime)
}

func snapshotID(source SourceRef) string {
	return "snapshot:" + source.Type + ":" + source.ID + ":" + time.Now().UTC().Format("20060102150405")
}
