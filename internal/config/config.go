package config

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

const (
	configFileName = "plugins.txt"
	lockFileName   = "plugins.lock"
	configDirName  = "plug-nvim"
	pluginDirName  = "plug-nvim"
)

func ConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", configDirName), nil
}

func ConfigFilePath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, configFileName), nil
}

func LockFilePath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, lockFileName), nil
}

type LockEntry struct {
	URL    string
	Commit string
}

func LoadLockFile() (map[string]LockEntry, error) {
	path, err := LockFilePath()
	if err != nil {
		return nil, err
	}

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return make(map[string]LockEntry), nil
		}
		return nil, err
	}
	defer file.Close()

	entries := make(map[string]LockEntry)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, "\t")
		if len(parts) >= 2 {
			name := parts[0]
			entries[name] = LockEntry{
				URL:    parts[1],
				Commit: "",
			}
			if len(parts) >= 3 {
				entries[name] = LockEntry{
					URL:    parts[1],
					Commit: parts[2],
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return entries, nil
}

func SaveLockFile(entries map[string]LockEntry) error {
	path, err := LockFilePath()
	if err != nil {
		return err
	}

	dir, err := ConfigDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	for name, entry := range entries {
		_, err := file.WriteString(name + "\t" + entry.URL + "\t" + entry.Commit + "\n")
		if err != nil {
			return err
		}
	}

	return nil
}

func PluginDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share", "nvim", "site", "pack", pluginDirName, "start"), nil
}

func LoadPlugins() ([]string, error) {
	path, err := ConfigFilePath()
	if err != nil {
		return nil, err
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var plugins []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			plugins = append(plugins, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return plugins, nil
}
