package plugin

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/naoyafurudono/plug-nvim/internal/config"
)

func NameFromURL(url string) string {
	name := filepath.Base(url)
	name = strings.TrimSuffix(name, ".git")
	return name
}

func GetCommitHash(repoPath string) (string, error) {
	cmd := exec.Command("git", "-C", repoPath, "rev-parse", "HEAD")
	output, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(output)), nil
}

func CheckoutCommit(repoPath, commit string) error {
	cmd := exec.Command("git", "-C", repoPath, "fetch", "--depth", "1", "origin", commit)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("git", "-C", repoPath, "checkout", commit)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func install(url string, lockedCommit string) error {
	pluginDir, err := config.PluginDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(pluginDir, 0755); err != nil {
		return err
	}

	name := NameFromURL(url)
	destPath := filepath.Join(pluginDir, name)

	if _, err := os.Stat(destPath); err == nil {
		return fmt.Errorf("plugin %s already exists", name)
	}

	if lockedCommit != "" {
		cmd := exec.Command("git", "clone", url, destPath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return err
		}
		return CheckoutCommit(destPath, lockedCommit)
	}

	cmd := exec.Command("git", "clone", "--depth", "1", url, destPath)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func getDefaultBranch(repoPath string) (string, error) {
	cmd := exec.Command("git", "-C", repoPath, "symbolic-ref", "refs/remotes/origin/HEAD")
	output, err := cmd.Output()
	if err != nil {
		return "main", nil
	}
	ref := strings.TrimSpace(string(output))
	return strings.TrimPrefix(ref, "refs/remotes/origin/"), nil
}

func update(url string) error {
	pluginDir, err := config.PluginDir()
	if err != nil {
		return err
	}

	name := NameFromURL(url)
	destPath := filepath.Join(pluginDir, name)

	if _, err := os.Stat(destPath); os.IsNotExist(err) {
		return install(url, "")
	}

	cmd := exec.Command("git", "-C", destPath, "fetch", "origin")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}

	branch, _ := getDefaultBranch(destPath)
	cmd = exec.Command("git", "-C", destPath, "checkout", branch)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("git", "-C", destPath, "pull", "--ff-only")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func List() ([]string, error) {
	pluginDir, err := config.PluginDir()
	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(pluginDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}

	var plugins []string
	for _, entry := range entries {
		if entry.IsDir() {
			plugins = append(plugins, entry.Name())
		}
	}
	return plugins, nil
}

func Clear() error {
	pluginDir, err := config.PluginDir()
	if err != nil {
		return err
	}

	entries, err := os.ReadDir(pluginDir)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Println("No plugins installed")
			return nil
		}
		return err
	}

	if len(entries) == 0 {
		fmt.Println("No plugins installed")
		return nil
	}

	for _, entry := range entries {
		if entry.IsDir() {
			path := filepath.Join(pluginDir, entry.Name())
			fmt.Printf("Removing %s...\n", entry.Name())
			if err := os.RemoveAll(path); err != nil {
				fmt.Printf("  Error: %s\n", err)
			} else {
				fmt.Println("  Done")
			}
		}
	}

	return nil
}

func UpdateLockFile(plugins []string) error {
	pluginDir, err := config.PluginDir()
	if err != nil {
		return err
	}

	entries := make(map[string]config.LockEntry)
	for _, url := range plugins {
		name := NameFromURL(url)
		destPath := filepath.Join(pluginDir, name)

		commit, err := GetCommitHash(destPath)
		if err != nil {
			continue
		}

		entries[name] = config.LockEntry{
			URL:    url,
			Commit: commit,
		}
	}

	return config.SaveLockFile(entries)
}

func InstallAll() error {
	plugins, err := config.LoadPlugins()
	if err != nil {
		return err
	}

	lockEntries, err := config.LoadLockFile()
	if err != nil {
		return err
	}

	var newlyInstalled []string

	for _, url := range plugins {
		name := NameFromURL(url)
		fmt.Printf("Installing %s...\n", name)

		lockedCommit := ""
		if entry, ok := lockEntries[name]; ok && entry.Commit != "" {
			lockedCommit = entry.Commit
			fmt.Printf("  Using locked commit: %s\n", lockedCommit[:min(7, len(lockedCommit))])
		}

		if err := install(url, lockedCommit); err != nil {
			if strings.Contains(err.Error(), "already exists") {
				fmt.Printf("  Skipped: %s\n", err)
			} else {
				fmt.Printf("  Error: %s\n", err)
			}
		} else {
			fmt.Println("  Done")
			if lockedCommit == "" {
				newlyInstalled = append(newlyInstalled, url)
			}
		}
	}

	if len(newlyInstalled) > 0 {
		fmt.Println("\nUpdating lock file for new plugins...")
		currentLock, _ := config.LoadLockFile()
		pluginDir, _ := config.PluginDir()

		for _, url := range newlyInstalled {
			name := NameFromURL(url)
			destPath := filepath.Join(pluginDir, name)
			if commit, err := GetCommitHash(destPath); err == nil {
				currentLock[name] = config.LockEntry{
					URL:    url,
					Commit: commit,
				}
			}
		}
		if err := config.SaveLockFile(currentLock); err != nil {
			fmt.Printf("Warning: failed to update lock file: %s\n", err)
		}
	}

	return nil
}

func UpdateAll() error {
	plugins, err := config.LoadPlugins()
	if err != nil {
		return err
	}

	for _, url := range plugins {
		name := NameFromURL(url)
		fmt.Printf("Updating %s...\n", name)
		if err := update(url); err != nil {
			fmt.Printf("  Error: %s\n", err)
		} else {
			fmt.Println("  Done")
		}
	}

	fmt.Println("\nUpdating lock file...")
	if err := UpdateLockFile(plugins); err != nil {
		fmt.Printf("Warning: failed to update lock file: %s\n", err)
	}

	return nil
}
